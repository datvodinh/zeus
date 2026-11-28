package broker

import (
	"context"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// Message actions (contract 19): reactions, edits, deletes, replies and forwards. A change to a message re-sends it
// on its stream with the same event id and its whole body, so every fold replaces it in place.

// Reactions are these five, fixed.
var reactions = []string{"👍", "❤️", "⚠️", "🎉", "👀"}

// postLimit is the longest post a thread may put in the chat; longer goes to a file with one line about it.
const postLimit = 280

func marksOf(ev *pb.StreamEvent) *pb.MessageMarks {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		if b.ChatMessage.Marks == nil {
			b.ChatMessage.Marks = &pb.MessageMarks{}
		}
		return b.ChatMessage.Marks
	case *pb.StreamEvent_UserMessage:
		if b.UserMessage.Marks == nil {
			b.UserMessage.Marks = &pb.MessageMarks{}
		}
		return b.UserMessage.Marks
	case *pb.StreamEvent_AgentMessage:
		if b.AgentMessage.Marks == nil {
			b.AgentMessage.Marks = &pb.MessageMarks{}
		}
		return b.AgentMessage.Marks
	}
	return nil
}

// said is a message's text and who wrote it: human, coordinator, thread (a thread's post in the chat) or agent.
type said struct{ text, author, name, thread string }

func saidOf(ev *pb.StreamEvent) said {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		m := b.ChatMessage
		name := m.AuthorName
		switch m.Author {
		case "thread":
			name = m.ThreadTitle
		case "coordinator":
			name = "Coordinator"
		}
		return said{m.Text, m.Author, name, m.Thread}
	case *pb.StreamEvent_UserMessage:
		m := b.UserMessage
		a := m.Author
		if a == "" {
			a = "human"
		}
		return said{m.Text, a, m.AuthorName, ""}
	case *pb.StreamEvent_AgentMessage:
		return said{b.AgentMessage.Text, "agent", "", ""}
	}
	return said{}
}

func setText(ev *pb.StreamEvent, text string) {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		b.ChatMessage.Text, b.ChatMessage.Append = text, false
	case *pb.StreamEvent_UserMessage:
		b.UserMessage.Text = text
	case *pb.StreamEvent_AgentMessage:
		b.AgentMessage.Text, b.AgentMessage.Append = text, false
	}
}

// message is one message as it stands now: its events folded (streamed appends joined, later changes applied).
func (s *Server) message(ctx context.Context, stream, id string) (*pb.StreamEvent, error) {
	rows, err := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: stream, ID: id})
	if err != nil {
		return nil, err
	}
	var evs []*pb.StreamEvent
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if err := jsonIn.Unmarshal(r.Body, ev); err == nil {
			evs = append(evs, ev)
		}
	}
	folded := eventlog.Fold(evs)
	if len(folded) == 0 || marksOf(folded[0]) == nil {
		return nil, wire.Errf("not_found", "no such message")
	}
	return folded[0], nil
}

// remark re-sends a message with its new body under the same id.
func (s *Server) remark(ctx context.Context, stream string, ev *pb.StreamEvent) {
	s.emit(ctx, stream, &pb.StreamEvent{Id: ev.Id, TsMs: ev.TsMs, Turn: ev.Turn, Visibility: ev.Visibility, Body: ev.Body})
}

// streamOwner checks a chat or thread stream exists and names its project (and thread).
func (s *Server) streamOwner(ctx context.Context, stream string) (project string, thread *store.Thread, err error) {
	if p, ok := strings.CutPrefix(stream, "chat:"); ok {
		pr, err := s.q.GetProject(ctx, p)
		if err != nil {
			return "", nil, wire.Errf("not_found", "no such project")
		}
		return pr.ID, nil, nil
	}
	if id, ok := strings.CutPrefix(stream, "thread:"); ok {
		t, err := s.q.GetThread(ctx, id)
		if err != nil {
			return "", nil, wire.Errf("not_found", "no such thread")
		}
		return t.ProjectID, &t, nil
	}
	return "", nil, bad("messages live on chat:<project> or thread:<id>")
}

// react adds or takes back one reaction. by is human, coordinator or thread (with the thread's id and title).
func (s *Server) react(ctx context.Context, stream, msg, emoji string, on bool, by, thread, title string) error {
	if !slices.Contains(reactions, emoji) {
		return bad("a reaction is one of %s", strings.Join(reactions, " "))
	}
	if _, _, err := s.streamOwner(ctx, stream); err != nil {
		return err
	}
	ev, err := s.message(ctx, stream, msg)
	if err != nil {
		return err
	}
	mk := marksOf(ev)
	if mk.Deleted {
		return wire.Errf("not_found", "that message was deleted")
	}
	at := slices.IndexFunc(mk.Reactions, func(r *pb.Reaction) bool { return r.Emoji == emoji && r.By == by && r.Thread == thread })
	switch {
	case on && at < 0:
		mk.Reactions = append(mk.Reactions, &pb.Reaction{Emoji: emoji, By: by, Thread: thread, ThreadTitle: title})
	case !on && at >= 0:
		mk.Reactions = slices.Delete(mk.Reactions, at, at+1)
	default:
		return nil
	}
	s.remark(ctx, stream, ev)
	return nil
}

// editMessage rewrites your own message. Agents that got it get the new text as a correction.
func (s *Server) editMessage(ctx context.Context, who auth.Identity, req *pb.MessageEdit) error {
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
	s.remark(ctx, req.Stream, ev)
	note := "Correction: the person edited their message " + ev.Id + ". It now reads:\n" + text
	if thread != nil {
		s.hub.Deliver(ctx, thread.ID, note, "human", false)
	} else {
		s.wake(ctx, project, "message.edited", envelope("message.edited", ev.Id, "human", "principal", who.Name, note))
	}
	if f := mk.ForwardedTo; f != nil && f.Message != "" {
		s.copyChanged(ctx, f, func(c *pb.StreamEvent) { setText(c, text); marksOf(c).EditedMs = mk.EditedMs })
		if thread == nil {
			s.hub.Deliver(ctx, f.Thread, note, "human", false)
		}
	}
	return nil
}

// deleteMessage hides a message: agents no longer read it, and those that had it are told to disregard it.
func (s *Server) deleteMessage(ctx context.Context, who auth.Identity, req *pb.MessageDelete) error {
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
	setText(ev, "")
	mk.Deleted, mk.Reactions = true, nil
	s.remark(ctx, req.Stream, ev)
	note := "The person deleted message " + ev.Id + ". Disregard it from now on; work already done stays done."
	if thread != nil {
		if author == "human" || author == "coordinator" {
			s.hub.Deliver(ctx, thread.ID, note, "human", false)
		}
	} else {
		s.wake(ctx, project, "message.deleted", envelope("message.deleted", ev.Id, "human", "principal", who.Name, note))
	}
	if f := mk.ForwardedTo; f != nil && f.Message != "" {
		s.copyChanged(ctx, f, func(c *pb.StreamEvent) { setText(c, ""); m := marksOf(c); m.Deleted, m.Reactions = true, nil })
		if thread == nil {
			s.hub.Deliver(ctx, f.Thread, note, "human", false)
		}
	}
	return nil
}

// copyChanged applies a change to a message's forwarded copy in a thread.
func (s *Server) copyChanged(ctx context.Context, f *pb.ForwardRef, change func(*pb.StreamEvent)) {
	stream := eventlog.ThreadStream(f.Thread)
	c, err := s.message(ctx, stream, f.Message)
	if err != nil {
		return
	}
	change(c)
	s.remark(ctx, stream, c)
}

// forwardMessage passes a message to a thread word for word (a post by an agent arrives as a quote) or starts a
// thread with it. It answers the thread's id.
func (s *Server) forwardMessage(ctx context.Context, name string, req *pb.MessageForward) (string, error) {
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
	where := "project chat"
	if from != nil {
		where = from.Title
	}
	var target store.Thread
	if req.New {
		t, err := s.hub.Start(ctx, startThreadArgs{Project: project, Goal: text})
		if err != nil {
			return "", err
		}
		target, err = s.q.GetThread(ctx, t.Id)
		if err != nil {
			return "", err
		}
	} else {
		target, err = s.q.GetThread(ctx, req.Thread)
		if err != nil || target.ProjectID != project {
			return "", wire.Errf("not_found", "no such thread in this project")
		}
	}
	copyID := ""
	if !req.New {
		c := s.emit(ctx, eventlog.ThreadStream(target.ID), &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{
			Text: text, AuthorName: name, Author: "human", Marks: &pb.MessageMarks{ForwardedFrom: ev.Id, ForwardedFromTitle: where}}}})
		copyID = c.Id
		s.hub.Deliver(ctx, target.ID, text, "human", false)
	}
	mk.ForwardedTo = &pb.ForwardRef{Thread: target.ID, ThreadTitle: target.Title, Message: copyID}
	s.remark(ctx, req.Stream, ev)
	return target.ID, nil
}

// replyRef quotes the message a new one replies to: its author and first line, at most 120 characters.
func (s *Server) replyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	ev, err := s.message(ctx, stream, id)
	if err != nil {
		return nil, nil, err
	}
	if marksOf(ev).Deleted {
		return nil, nil, wire.Errf("not_found", "that message was deleted")
	}
	m := saidOf(ev)
	line, _, _ := strings.Cut(strings.TrimSpace(m.text), "\n")
	if r := []rune(line); len(r) > 120 {
		line = string(r[:119]) + "…"
	}
	return &pb.ReplyRef{Message: ev.Id, Author: m.author, AuthorName: m.name, Excerpt: line}, ev, nil
}

// latestFrom is the id of the newest message in a stream written by one of these authors, or "".
func (s *Server) latestFrom(ctx context.Context, stream string, authors ...string) string {
	evs, err := s.log.Last(ctx, stream, []string{"chat.message", "user.message"}, 200)
	if err != nil {
		return ""
	}
	evs = eventlog.Fold(evs)
	for i := len(evs) - 1; i >= 0; i-- {
		if eventlog.Deleted(evs[i]) || marksOf(evs[i]) == nil {
			continue
		}
		if slices.Contains(authors, saidOf(evs[i]).author) {
			return evs[i].Id
		}
	}
	return ""
}

// marksLine is how a message's reactions, edit and forward read for an agent, e.g. " (reactions: 👍 by you; edited)".
func marksLine(ev *pb.StreamEvent) string {
	mk := marksOf(ev)
	if mk == nil {
		return ""
	}
	var parts []string
	if len(mk.Reactions) > 0 {
		var rs []string
		for _, r := range mk.Reactions {
			by := "you"
			switch r.By {
			case "coordinator":
				by = "the coordinator"
			case "thread":
				by = r.ThreadTitle
			}
			if r.By == "human" {
				by = "the person"
			}
			rs = append(rs, r.Emoji+" by "+by)
		}
		parts = append(parts, "reactions: "+strings.Join(rs, ", "))
	}
	if mk.EditedMs > 0 {
		parts = append(parts, "edited")
	}
	if mk.ForwardedTo != nil {
		parts = append(parts, "forwarded to "+mk.ForwardedTo.ThreadTitle)
	}
	if mk.Reply != nil {
		parts = append(parts, "replying to "+mk.Reply.AuthorName+": \""+mk.Reply.Excerpt+"\"")
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}
