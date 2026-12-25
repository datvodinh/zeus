// Package chat is the conversation side of the broker: messages and what is done to them.
package chat

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/project/forge"
	"example.com/app/project/threads"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Messages are the chat's and a thread's messages after they are sent: reactions, edits, deletes, replies, forwards
// and the thread tags in the coordinator's prose.
type Messages struct {
	q   *store.Queries
	log *eventlog.Log
	hub *threads.Hub
	// forge checks and follows the pull requests messages name.
	forge *forge.Service
	host  Host
}

// Host is what messages need from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	// ShowAndWake is the coordinator's; Envelope is the text that a wake reads.
	ShowAndWake(ctx context.Context, project string, ev *pb.StreamEvent, kind, env string) error
	Envelope(kind, id, from, trust, name, text string) string
}

func NewMessages(q *store.Queries, log *eventlog.Log, hub *threads.Hub, fg *forge.Service, host Host) *Messages {
	return &Messages{q: q, log: log, hub: hub, forge: fg, host: host}
}

var jsonIn = protojson.UnmarshalOptions{DiscardUnknown: true}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// Message actions (contract 19): reactions, edits, deletes, replies and forwards. A change to a message re-sends it
// on its stream with the same event id and its whole body, so every fold replaces it in place.

// Reactions are these five, fixed.
var reactions = []string{"👍", "❤️", "⚠️", "🎉", "👀"}

// PostLimit is the longest post a thread may put in the chat; longer goes to a file with one line about it.
const PostLimit = 280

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
func (s *Messages) message(ctx context.Context, stream, id string) (*pb.StreamEvent, error) {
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
func (s *Messages) remark(ctx context.Context, stream string, ev *pb.StreamEvent) {
	s.host.Emit(ctx, stream, remarked(ev))
}

func remarked(ev *pb.StreamEvent) *pb.StreamEvent {
	return &pb.StreamEvent{Id: ev.Id, TsMs: ev.TsMs, Turn: ev.Turn, Visibility: ev.Visibility, Body: ev.Body}
}

// streamOwner checks a chat or thread stream exists and names its project (and thread).
func (s *Messages) streamOwner(ctx context.Context, stream string) (project string, thread *store.Thread, err error) {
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

// React adds or takes back one reaction. by is human, coordinator or thread (with the thread's id and title).
func (s *Messages) React(ctx context.Context, stream, msg, emoji string, on bool, by, thread, title string) error {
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

// ReplyRef quotes the message a new one replies to: its author and first line, at most 120 characters.
func (s *Messages) ReplyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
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

// LatestFrom is the id of the newest message in a stream written by one of these authors, or "".
func (s *Messages) LatestFrom(ctx context.Context, stream string, authors ...string) string {
	evs, err := s.log.Last(ctx, stream, []string{"chat.message", "user.message"}, 200)
	if err != nil {
		return ""
	}
	evs = eventlog.Fold(evs)
	for _, ev := range slices.Backward(evs) {
		if eventlog.Deleted(ev) || marksOf(ev) == nil {
			continue
		}
		if slices.Contains(authors, saidOf(ev).author) {
			return ev.Id
		}
	}
	return ""
}

// MarksLine is how a message's reactions, edit and forward read for an agent, e.g. " (reactions: 👍 by you; edited)".
func MarksLine(ev *pb.StreamEvent) string {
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

// fromMessage copies one of the person's chat messages for the thread started for it; nil for anyone else's message
// and for a deleted one.
func fromMessage(ev *pb.StreamEvent) []*pb.StartedFrom {
	m := ev.GetChatMessage()
	if m.GetAuthor() != "human" || m.GetMarks().GetDeleted() {
		return nil
	}
	return []*pb.StartedFrom{{Id: ev.Id, TsMs: ev.TsMs, AuthorName: m.AuthorName, Text: m.Text, Files: m.Files}}
}

// startedFrom is the person's chat messages a thread the coordinator starts is for, oldest first: the ones it names,
// or else the one its wake is answering (the wake's envelope carries that message's id).
func (s *Coordinator) startedFrom(ctx context.Context, project, wake string, ids []string) []*pb.StartedFrom {
	if len(ids) == 0 {
		var env struct{ Kind, ID string }
		if w, err := s.q.GetWake(ctx, wake); err == nil && json.Unmarshal([]byte(w.Envelope), &env) == nil && env.Kind == "chat.message" {
			ids = []string{env.ID}
		}
	}
	var out []*pb.StartedFrom
	for _, id := range ids {
		ev, err := s.Messages.message(ctx, eventlog.ChatStream(project), id)
		if err != nil || slices.ContainsFunc(out, func(m *pb.StartedFrom) bool { return m.Id == id }) {
			continue
		}
		out = append(out, fromMessage(ev)...)
	}
	slices.SortStableFunc(out, func(a, b *pb.StartedFrom) int { return cmp.Compare(a.TsMs, b.TsMs) })
	return out
}
