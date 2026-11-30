package chat

import (
	"context"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/threads"
	"example.com/app/services/internal/common/wire"
)

// Edit rewrites your own message. Agents that got it get the new text as a correction.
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
	s.remark(ctx, req.Stream, ev)
	note := "Correction: the person edited their message " + ev.Id + ". It now reads:\n" + text
	if thread != nil {
		s.hub.Deliver(ctx, thread.ID, note, "human", false)
	} else {
		s.host.Wake(ctx, project, "message.edited", s.host.Envelope("message.edited", ev.Id, "human", "principal", who, note))
	}
	if f := mk.ForwardedTo; f != nil && f.Message != "" {
		s.copyChanged(ctx, f, func(c *pb.StreamEvent) { setText(c, text); marksOf(c).EditedMs = mk.EditedMs })
		if thread == nil {
			s.hub.Deliver(ctx, f.Thread, note, "human", false)
		}
	}
	return nil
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
	setText(ev, "")
	mk.Deleted, mk.Reactions = true, nil
	s.remark(ctx, req.Stream, ev)
	note := "The person deleted message " + ev.Id + ". Disregard it from now on; work already done stays done."
	if thread != nil {
		if author == "human" || author == "coordinator" {
			s.hub.Deliver(ctx, thread.ID, note, "human", false)
		}
	} else {
		s.host.Wake(ctx, project, "message.deleted", s.host.Envelope("message.deleted", ev.Id, "human", "principal", who, note))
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
func (s *Messages) copyChanged(ctx context.Context, f *pb.ForwardRef, change func(*pb.StreamEvent)) {
	stream := eventlog.ThreadStream(f.Thread)
	c, err := s.message(ctx, stream, f.Message)
	if err != nil {
		return
	}
	change(c)
	s.remark(ctx, stream, c)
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
	where := "project chat"
	if from != nil {
		where = from.Title
	}
	var target store.Thread
	if req.New {
		t, err := s.hub.Start(ctx, threads.StartArgs{Project: project, Goal: text})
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
		c := s.host.Emit(ctx, eventlog.ThreadStream(target.ID), &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{
			Text: text, AuthorName: name, Author: "human", Marks: &pb.MessageMarks{ForwardedFrom: ev.Id, ForwardedFromTitle: where},
		}}})
		copyID = c.Id
		s.hub.Deliver(ctx, target.ID, text, "human", false)
	}
	mk.ForwardedTo = &pb.ForwardRef{Thread: target.ID, ThreadTitle: target.Title, Message: copyID}
	s.remark(ctx, req.Stream, ev)
	return target.ID, nil
}
