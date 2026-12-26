package chat

import (
	"context"
	"slices"
	"strings"
	"time"

	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Edit rewrites your own message. Every agent that got it gets the new text as a correction: the coordinator, the
// thread it was written in, and each thread it was forwarded to or started for.
func (s *Messages) Edit(ctx context.Context, who string, req *pb.MessageEdit) error {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return bad("empty message")
	}
	project, thread, err := s.streamOwner(ctx, req.Stream)
	if err != nil {
		return err
	}
	ev, err := s.message(ctx, req.Stream, req.Message)
	if err != nil {
		return err
	}
	if saidOf(ev).author != "human" {
		return wire.Errf("forbidden", "only your own messages can be edited")
	}
	mk := marksOf(ev)
	if mk.Deleted {
		return wire.Errf("not_found", "that message was deleted")
	}
	if saidOf(ev).text == text {
		return nil
	}
	setText(ev, text)
	mk.EditedMs = time.Now().UnixMilli()
	note := "Correction: the person edited their message " + ev.Id + ". It now reads:\n" + text
	var told, left []store.Thread
	for _, h := range s.holders(ctx, project, thread, ev) {
		var c *pb.StreamEvent
		switch {
		case h.copy != "":
			c = s.copyChanged(ctx, h, func(c *pb.StreamEvent) { setText(c, text); marksOf(c).EditedMs = mk.EditedMs })
		case threads.Listening(h.thread):
			// It was started for the message and holds no copy: the new words go on its page as one.
			c = copied(ev, saidOf(ev).name, text, placeOf(thread))
			marksOf(c).EditedMs = mk.EditedMs
		}
		heard, err := s.correct(ctx, h.thread, c, note)
		if err != nil {
			return err
		}
		if heard {
			told = append(told, h.thread)
		} else {
			left = append(left, h.thread)
		}
	}
	return s.changed(ctx, who, project, thread, ev, "message.edited", note, reached(told, left))
}

// Delete hides a message: agents no longer read it, and those that had it are told to disregard it.
func (s *Messages) Delete(ctx context.Context, who string, req *pb.MessageDelete) error {
	project, thread, err := s.streamOwner(ctx, req.Stream)
	if err != nil {
		return err
	}
	ev, err := s.message(ctx, req.Stream, req.Message)
	if err != nil {
		return err
	}
	mk := marksOf(ev)
	if mk.Deleted {
		return nil
	}
	author := saidOf(ev).author
	held := s.holders(ctx, project, thread, ev)
	setText(ev, "")
	mk.Deleted, mk.Reactions = true, nil
	note := "The person deleted message " + ev.Id + ". Disregard it from now on; work already done stays done."
	var told, left []store.Thread
	for _, h := range held {
		var c *pb.StreamEvent
		if h.copy != "" {
			c = s.copyChanged(ctx, h, func(c *pb.StreamEvent) { setText(c, ""); m := marksOf(c); m.Deleted, m.Reactions = true, nil })
		}
		if h.started {
			s.hub.ForgetStartedFrom(ctx, h.thread.ID, ev.Id)
		}
		heard, err := s.correct(ctx, h.thread, c, note)
		if err != nil {
			return err
		}
		if heard {
			told = append(told, h.thread)
		} else {
			left = append(left, h.thread)
		}
	}
	if thread != nil && author != "human" && author != "coordinator" {
		s.remark(ctx, req.Stream, ev)
		return nil
	}
	return s.changed(ctx, who, project, thread, ev, "message.deleted", note, reached(told, left))
}

// changed shows a message as it is now, and whoever it was said to hears of it: the thread that it stands in, or the
// coordinator. It comes last: a change that is shown is heard everywhere.
func (s *Messages) changed(ctx context.Context, who, project string, thread *store.Thread, ev *pb.StreamEvent, kind, note, others string) error {
	if thread != nil {
		_, err := s.correct(ctx, *thread, remarked(ev), note)
		return err
	}
	return s.host.ShowAndWake(ctx, project, remarked(ev), kind, s.host.Envelope(kind, ev.Id, "human", "principal", who, note+others))
}

// copyChanged is a message's copy in a thread with a change, or nil when it is not there.
func (s *Messages) copyChanged(ctx context.Context, h holder, change func(*pb.StreamEvent)) *pb.StreamEvent {
	c, err := s.message(ctx, eventlog.ThreadStream(h.thread.ID), h.copy)
	if err != nil {
		return nil
	}
	change(c)
	return remarked(c)
}

// Forward passes a message to a thread word for word (a post by an agent arrives as a quote) or starts a
// thread with it. It answers the thread's id.
func (s *Messages) Forward(ctx context.Context, name string, req *pb.MessageForward) (string, error) {
	project, from, err := s.streamOwner(ctx, req.Stream)
	if err != nil {
		return "", err
	}
	ev, err := s.message(ctx, req.Stream, req.Message)
	if err != nil {
		return "", err
	}
	mk := marksOf(ev)
	if mk.Deleted {
		return "", wire.Errf("not_found", "that message was deleted")
	}
	m := saidOf(ev)
	text := m.text
	if m.author != "human" {
		who := m.name
		if who == "" {
			who = "the agent"
		}
		text = "Forwarded from " + who + ":\n> " + strings.ReplaceAll(strings.TrimSpace(m.text), "\n", "\n> ")
	}
	if req.New {
		t, err := s.hub.Start(ctx, threads.StartArgs{Project: project, Title: threads.TitleOf(strings.TrimSpace(m.text)), Goal: text, By: "you", From: fromMessage(ev)})
		if err != nil {
			return "", err
		}
		mk.ForwardedTo = &pb.ForwardRef{Thread: t.Id, ThreadTitle: t.Title}
		s.remark(ctx, req.Stream, ev)
		return t.Id, nil
	}
	target, err := s.q.GetThread(ctx, req.Thread)
	if err != nil || target.ProjectID != project {
		return "", wire.Errf("not_found", "no such thread in this project")
	}
	had, err := s.pass(ctx, &target, ev, copied(ev, name, text, placeOf(from)))
	if err != nil {
		return "", err
	}
	if had {
		s.hub.Deliver(ctx, target.ID, text, "human", false)
	}
	s.remark(ctx, req.Stream, ev)
	return target.ID, nil
}

// pass has a thread get a copy of a message: its page shows it and its agent hears it, both or neither, and the message
// says where it went. had says that the thread has one already.
func (s *Messages) pass(ctx context.Context, t *store.Thread, ev, c *pb.StreamEvent) (had bool, err error) {
	if was, err := s.message(ctx, eventlog.ThreadStream(t.ID), c.Id); err == nil && !marksOf(was).Deleted {
		had = true
	} else if err := s.hub.DeliverWith(ctx, t.ID, c.GetUserMessage().Text, c, nil); err != nil {
		return false, err
	}
	marksOf(ev).ForwardedTo = &pb.ForwardRef{Thread: t.ID, ThreadTitle: t.Title, Message: c.Id}
	return had, nil
}

// replied gives a thread your reply to its post in the chat, once, and says whether it has it.
func (s *Messages) replied(ctx context.Context, project, thread, name string, ev *pb.StreamEvent) bool {
	t, err := s.q.GetThread(ctx, thread)
	if err != nil || t.ProjectID != project {
		return false
	}
	_, err = s.pass(ctx, &t, ev, copied(ev, name, saidOf(ev).text, placeOf(nil)))
	return err == nil
}

// holder is a thread that got a message: it holds a copy of it (copy is the copy's id), was started for it, or
// both.
type holder struct {
	thread  store.Thread
	copy    string
	started bool
}

// copyOf is the id a message's copy has in the stream of a thread it went to. A thread has one, so a later edit or delete
// finds every copy by it.
func copyOf(message string) string { return "fwd:" + message }

// copied is a message's copy for a thread's page: text, by name, from where it was written.
func copied(ev *pb.StreamEvent, name, text, where string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: copyOf(ev.Id), Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{
		Text: text, AuthorName: name, Author: "human", Marks: &pb.MessageMarks{ForwardedFrom: ev.Id, ForwardedFromTitle: where},
	}}}
}

// placeOf names where a message was written, as its copy says it: the project chat, or the thread's title.
func placeOf(thread *store.Thread) string {
	if thread == nil {
		return "project chat"
	}
	return thread.Title
}

// holders are the threads that got a message, apart from the one it was written in (own), each once and the
// oldest first: those it was forwarded to and those started for it.
func (s *Messages) holders(ctx context.Context, project string, own *store.Thread, ev *pb.StreamEvent) []holder {
	var found []holder
	copies, _ := s.q.ThreadsWithEvent(ctx, store.ThreadsWithEventParams{Project: project, Event: copyOf(ev.Id), Part: []byte("{}")})
	for _, t := range copies {
		found = append(found, holder{thread: t, copy: copyOf(ev.Id)})
	}
	// The latest forward names its thread itself: one that started the thread left no copy, and an older broker
	// gave a copy an id of its own.
	if f := marksOf(ev).ForwardedTo; f != nil {
		if t, err := s.q.GetThread(ctx, f.Thread); err == nil && t.ProjectID == project {
			found = append(found, holder{thread: t, copy: f.Message, started: f.Message == ""})
		}
	}
	for _, t := range s.hub.StartedFor(ctx, project, ev.Id) {
		found = append(found, holder{thread: t, started: true})
	}
	return oncePerThread(found, own)
}

// oncePerThread joins what was found about each thread into one holder, leaves own out and puts the oldest first.
func oncePerThread(found []holder, own *store.Thread) []holder {
	var out []holder
	for _, h := range found {
		if own != nil && h.thread.ID == own.ID {
			continue
		}
		i := slices.IndexFunc(out, func(o holder) bool { return o.thread.ID == h.thread.ID })
		if i < 0 {
			out = append(out, h)
			continue
		}
		if out[i].copy == "" {
			out[i].copy = h.copy
		}
		out[i].started = out[i].started || h.started
	}
	slices.SortStableFunc(out, func(a, b holder) int { return a.thread.CreatedAt.Time.Compare(b.thread.CreatedAt.Time) })
	return out
}

// correct puts a changed message on a thread's page, if it has it there, and gives its agent a note about it: both, or
// neither. It says whether it gave one: a finished or paused thread is left as it is, since the note would start it again.
func (s *Messages) correct(ctx context.Context, t store.Thread, ev *pb.StreamEvent, note string) (heard bool, err error) {
	if threads.Listening(t) {
		return true, s.hub.DeliverWith(ctx, t.ID, note, ev, nil)
	}
	if ev != nil {
		s.host.Emit(ctx, eventlog.ThreadStream(t.ID), ev)
	}
	return false, nil
}

// reached is what the coordinator reads after a change to a message: the threads the change already went to and
// the ones left alone, so it neither repeats the change nor loses it.
func reached(told, left []store.Thread) string {
	if len(told)+len(left) == 0 {
		return "\n\nNo thread had this message from the server."
	}
	var b strings.Builder
	if len(told) > 0 {
		b.WriteString("\n\nThe server already told the threads that had it: " + named(told, false) + ".")
	}
	if len(left) > 0 {
		b.WriteString("\n\nNot told, because they are finished or paused: " + named(left, true) + ".")
	}
	return b.String()
}

// named lists threads as the links the coordinator writes, each with its state when asked.
func named(ts []store.Thread, state bool) string {
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = "[" + t.Title + "](thread:" + t.ID + ")"
		if state {
			names[i] += " (" + t.State + ")"
		}
	}
	return strings.Join(names, ", ")
}
