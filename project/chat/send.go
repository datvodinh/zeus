package chat

import (
	"context"
	"strings"

	"example.com/app/project/files"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Send posts your message in the project chat, and the coordinator hears it. An id that the app picked for it is posted
// once: a repeat waits for the first and answers the same message, also when the project's side was started again meanwhile.
func (s *Coordinator) Send(ctx context.Context, who who.Identity, cs *pb.ChatSend) (string, error) {
	if cs.ClientId == "" {
		return s.post(ctx, who, ids.New("ev"), cs)
	}
	ctx = context.WithoutCancel(ctx) // whoever repeats it waits for this one
	id := ids.Of("ev", who.UserID, cs.Project, cs.ClientId)
	_, err, _ := s.sends.Do(id, func() (any, error) {
		was, err := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: eventlog.ChatStream(cs.Project), ID: id})
		if err != nil || len(was) > 0 {
			return nil, err
		}
		return s.post(ctx, who, id, cs)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *Coordinator) post(ctx context.Context, who who.Identity, id string, cs *pb.ChatSend) (string, error) {
	text := strings.TrimSpace(cs.Text)
	if text == "" && len(cs.Attachments) == 0 {
		return "", bad("empty message")
	}
	pr, err := s.q.GetProject(ctx, cs.Project)
	if err != nil {
		return "", wire.Errf("not_found", "no such project")
	}
	refs, err := s.Files.Refs(ctx, pr.ID, cs.Attachments)
	if err != nil {
		return "", err
	}
	msg := &pb.ChatMessage{Author: "human", AuthorName: who.Name, Text: text, Files: refs}
	ev := &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ChatMessage{ChatMessage: msg}}
	hears, thread := text, ""
	if cs.ReplyTo != "" {
		reply, to, err := s.Messages.ReplyRef(ctx, eventlog.ChatStream(pr.ID), cs.ReplyTo)
		if err != nil {
			return "", err
		}
		msg.Marks = &pb.MessageMarks{Reply: reply}
		hears = "(Replying to " + reply.AuthorName + ": \"" + reply.Excerpt + "\") " + text
		if saidOf(to).author == "thread" {
			thread = saidOf(to).thread
		}
	}
	if len(refs) > 0 {
		// Agents read them in the project's files ($PROJECT_FILES) from their next turn.
		hears = strings.TrimSpace(hears + "\n\nAttached, in the project's files: " + files.RefPaths(refs))
	}
	// A reply to a thread's post goes to that thread, word for word, before the chat shows it: what the chat shows needs
	// nothing more.
	if thread != "" && s.Messages.replied(ctx, pr.ID, thread, who.Name, ev) {
		hears += "\n\n(Delivered to that thread as a reply to its post: nothing to do unless it needs you.)"
	}
	return id, s.ShowAndWake(ctx, pr.ID, ev, "chat.message", s.host.Envelope("chat.message", id, "human", "principal", who.Name, hears))
}

// AnswerDecision records your choice on a decision in a stream and, in the project chat, tells the coordinator.
func (s *Coordinator) AnswerDecision(ctx context.Context, who who.Identity, ans *pb.DecisionAnswer) error {
	evs, err := s.log.Since(ctx, ans.Stream, 0, 100000)
	if err != nil {
		return err
	}
	var d *pb.Decision
	for _, ev := range evs {
		if ev.Id == ans.Id && ev.GetDecision() != nil {
			d = ev.GetDecision()
		}
	}
	if d == nil {
		return wire.Errf("not_found", "no such decision")
	}
	if d.Chosen >= 0 {
		return wire.Errf("conflict", "already answered")
	}
	if ans.Chosen < 0 || int(ans.Chosen) >= len(d.Options) {
		return bad("no such option")
	}
	d.Chosen = ans.Chosen
	ev := &pb.StreamEvent{Id: ans.Id, Body: &pb.StreamEvent_Decision{Decision: d}}
	project, ok := strings.CutPrefix(ans.Stream, "chat:")
	if !ok {
		s.host.Emit(ctx, ans.Stream, ev)
		return nil
	}
	return s.ShowAndWake(ctx, project, ev, "decision.answered", s.host.Envelope("decision.answered", ans.Id, "human", "principal", who.Name,
		"Answered \""+d.Question+"\": "+d.Options[ans.Chosen]))
}
