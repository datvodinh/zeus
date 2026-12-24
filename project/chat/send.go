package chat

import (
	"context"
	"strings"
	"sync"
	"time"

	"example.com/app/project/files"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// UserChat posts your message in project chat and wakes the coordinator.
func (s *Coordinator) UserChat(ctx context.Context, who who.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" && len(atts) == 0 {
		return "", bad("empty message")
	}
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return "", wire.Errf("not_found", "no such project")
	}
	refs, err := s.Files.Refs(ctx, pr.ID, atts)
	if err != nil {
		return "", err
	}
	stream := eventlog.ChatStream(pr.ID)
	var reply *pb.ReplyRef
	var post *pb.StreamEvent
	if replyTo != "" {
		if reply, post, err = s.Messages.ReplyRef(ctx, stream, replyTo); err != nil {
			return "", err
		}
	}
	msg := &pb.ChatMessage{Author: "human", AuthorName: who.Name, Text: text, Files: refs}
	if reply != nil {
		msg.Marks = &pb.MessageMarks{Reply: reply}
	}
	ev := s.host.Emit(ctx, stream, &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: msg}})
	wakeText := text
	if reply != nil {
		wakeText = "(Replying to " + reply.AuthorName + ": \"" + reply.Excerpt + "\") " + text
	}
	if len(refs) > 0 {
		// Agents read them in the project's files ($PROJECT_FILES) from their next turn.
		wakeText = strings.TrimSpace(wakeText + "\n\nAttached, in the project's files: " + files.RefPaths(refs))
	}
	// A reply to a thread's post goes to that thread, word for word, and is marked as forwarded.
	if th := post.GetChatMessage().GetThread(); th != "" && post.GetChatMessage().GetAuthor() == "thread" {
		if _, err := s.Messages.Forward(ctx, who.Name, &pb.MessageForward{Stream: stream, Message: ev.Id, Thread: th}); err == nil {
			wakeText += "\n\n(Delivered to that thread as a reply to its post: nothing to do unless it needs you.)"
		}
	}
	s.Wake(ctx, pr.ID, "chat.message", s.host.Envelope("chat.message", ev.Id, "human", "principal", who.Name, wakeText))
	return ev.Id, nil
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
	s.host.Emit(ctx, ans.Stream, &pb.StreamEvent{Id: ans.Id, Body: &pb.StreamEvent_Decision{Decision: d}})
	if after, ok := strings.CutPrefix(ans.Stream, "chat:"); ok {
		project := after
		s.Wake(ctx, project, "decision.answered", s.host.Envelope("decision.answered", ans.Id, "human", "principal", who.Name,
			"Answered \""+d.Question+"\": "+d.Options[ans.Chosen]))
	}
	return nil
}

// sendKept is how long a chat remembers an app's id for a message it took.
const sendKept = 10 * time.Minute

// Send posts a chat.send once per app id: a repeat waits for the first and answers its message's id.
func (s *Coordinator) Send(ctx context.Context, who who.Identity, cs *pb.ChatSend) (string, error) {
	post := func() (string, error) {
		return s.UserChat(ctx, who, cs.Project, cs.Text, cs.ReplyTo, cs.Attachments...)
	}
	if cs.ClientId == "" {
		return post()
	}
	return s.sent.do(ctx, who.UserID+"\x00"+cs.Project+"\x00"+cs.ClientId, post)
}

type sentOnce struct {
	mu sync.Mutex
	m  map[string]*sentMessage
}

type sentMessage struct {
	done chan struct{}
	id   string
	err  error
	at   time.Time
}

func (o *sentOnce) do(ctx context.Context, key string, post func() (string, error)) (string, error) {
	for {
		o.mu.Lock()
		if o.m == nil {
			o.m = map[string]*sentMessage{}
		}
		now := time.Now()
		for k, e := range o.m {
			if !e.at.IsZero() && now.Sub(e.at) > sendKept {
				delete(o.m, k)
			}
		}
		e, ok := o.m[key]
		if !ok {
			e = &sentMessage{done: make(chan struct{})}
			o.m[key] = e
			o.mu.Unlock()
			e.id, e.err = post()
			o.mu.Lock()
			e.at = time.Now()
			if e.err != nil {
				delete(o.m, key)
			}
			o.mu.Unlock()
			close(e.done)
			return e.id, e.err
		}
		o.mu.Unlock()
		select {
		case <-e.done:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		if e.err == nil {
			return e.id, nil
		}
	}
}
