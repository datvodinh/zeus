package threads

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// originID is the id of the one event that says how a thread started.
const originID = "origin"

// startedBy is who started a thread: a schedule's run says so itself, the others name themselves.
func startedBy(a StartArgs) string {
	if a.ScheduleRun != "" {
		return "schedule"
	}
	return a.By
}

// origin is the event that says how a thread started, as it stands now; nil when its stream has none.
func (s *Hub) origin(ctx context.Context, thread string) *pb.StreamEvent {
	rows, err := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: eventlog.ThreadStream(thread), ID: originID})
	if err != nil || len(rows) == 0 {
		return nil
	}
	ev := &pb.StreamEvent{}
	if jsonIn.Unmarshal(rows[len(rows)-1].Body, ev) != nil || ev.GetThreadOrigin() == nil {
		return nil
	}
	return ev
}

// startedFor is what a thread's first prompt gets after its brief: the person's own messages the thread was
// started for, word for word as they read now, so the agent reads what they asked and not only a retelling. A
// thread the person started has their words as its goal already, and gets them again only if they changed since.
func (s *Hub) startedFor(ctx context.Context, t store.Thread) string {
	o := s.origin(ctx, t.ID).GetThreadOrigin()
	from, edited := s.asTheyRead(ctx, t.ProjectID, o.GetFrom())
	switch {
	case len(from) == 0:
		return ""
	case o.GetBy() == "coordinator" && edited:
		return PersonSaid(from) + "\nThey edited these words after sending them: where the brief says otherwise, their words win."
	case o.GetBy() == "coordinator":
		return PersonSaid(from)
	case slices.ContainsFunc(from, func(m *pb.StartedFrom) bool { return !strings.Contains(t.Goal, strings.TrimSpace(m.Text)) }):
		return "\n\nThe person edited that message after sending it. It now reads:" + inQuotes(from)
	}
	return ""
}

// asTheyRead are the messages a thread was started for as the project chat holds them now: an edited one with its
// new text, a deleted one left out. edited says whether any of them was edited.
func (s *Hub) asTheyRead(ctx context.Context, project string, from []*pb.StartedFrom) (now []*pb.StartedFrom, edited bool) {
	for _, m := range from {
		rows, _ := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: eventlog.ChatStream(project), ID: m.Id})
		var evs []*pb.StreamEvent
		for _, r := range rows {
			ev := &pb.StreamEvent{}
			if jsonIn.Unmarshal(r.Body, ev) == nil && ev.GetChatMessage() != nil {
				evs = append(evs, ev)
			}
		}
		if len(evs) == 0 {
			// The chat no longer holds it to read: the copy taken when the thread started stands.
			now = append(now, m)
			continue
		}
		cm := eventlog.Fold(evs)[0].GetChatMessage()
		if cm.GetMarks().GetDeleted() {
			continue
		}
		edited = edited || cm.GetMarks().GetEditedMs() > 0
		now = append(now, &pb.StartedFrom{Id: m.Id, TsMs: m.TsMs, AuthorName: m.AuthorName, Text: cm.GetText(), Files: m.Files})
	}
	return now, edited
}

// StartedFor are a project's threads that were started for one of the person's chat messages, the oldest first:
// the coordinator started them for it, or the person did by forwarding it.
func (s *Hub) StartedFor(ctx context.Context, project, message string) []store.Thread {
	part, err := json.Marshal(map[string]any{"threadOrigin": map[string]any{"from": []map[string]string{{"id": message}}}})
	if err != nil {
		return nil
	}
	ts, err := s.q.ThreadsWithEvent(ctx, store.ThreadsWithEventParams{Project: project, Event: originID, Part: part})
	if err != nil {
		return nil
	}
	// An older copy of an origin may still name a message that was taken out of it since.
	return slices.DeleteFunc(ts, func(t store.Thread) bool {
		return !slices.ContainsFunc(s.origin(ctx, t.ID).GetThreadOrigin().GetFrom(), func(m *pb.StartedFrom) bool { return m.Id == message })
	})
}

// ForgetStartedFrom takes a message the person deleted out of how a thread started: its page and its first prompt
// stop carrying the words.
func (s *Hub) ForgetStartedFrom(ctx context.Context, thread, message string) {
	ev := s.origin(ctx, thread)
	o := ev.GetThreadOrigin()
	kept := slices.DeleteFunc(slices.Clone(o.GetFrom()), func(m *pb.StartedFrom) bool { return m.Id == message })
	if len(kept) == len(o.GetFrom()) {
		return
	}
	s.host.Emit(ctx, eventlog.ThreadStream(thread), &pb.StreamEvent{Id: originID, TsMs: ev.TsMs, Body: &pb.StreamEvent_ThreadOrigin{ThreadOrigin: &pb.ThreadOrigin{By: o.By, From: kept}}})
}

// Listening says whether a thread takes a correction to a message it already has: a finished or paused thread is
// left as it is, since a message to it would start it again.
func Listening(t store.Thread) bool {
	return t.State != "done" && t.State != "failed" && t.State != "paused"
}

// PersonSaid is the paragraph that quotes the person's messages for an agent, empty when there are none.
func PersonSaid(from []*pb.StartedFrom) string {
	if len(from) == 0 {
		return ""
	}
	return "\n\nThe person's own words in the project chat, which this brief is for:" + inQuotes(from)
}

// inQuotes is each message as a quote on its own lines, with the files sent with it.
func inQuotes(from []*pb.StartedFrom) string {
	var b strings.Builder
	for _, m := range from {
		b.WriteString("\n> " + strings.ReplaceAll(strings.TrimSpace(m.Text), "\n", "\n> "))
		if len(m.Files) > 0 {
			var ps []string
			for _, f := range m.Files {
				ps = append(ps, f.Path)
			}
			b.WriteString("\nAttached, in the project's files: " + strings.Join(ps, ", "))
		}
	}
	return b.String()
}

// TitleOf names a thread the person started after its goal: the first sentence, at most 60 characters.
func TitleOf(goal string) string {
	t := goal
	if i := strings.IndexAny(t, ".\n"); i > 0 {
		t = t[:i]
	}
	if r := []rune(t); len(r) > 60 {
		t = string(r[:60])
	}
	return t
}
