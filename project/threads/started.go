package threads

import (
	"context"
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

// startedFor is what a thread's first prompt gets after the coordinator's brief: the person's own messages the
// thread was started for, word for word, so the agent reads what they asked and not only a retelling. A thread the
// person started has their words as its goal already.
func (s *Hub) startedFor(ctx context.Context, thread string) string {
	rows, err := s.q.EventsByID(ctx, store.EventsByIDParams{Stream: eventlog.ThreadStream(thread), ID: originID})
	if err != nil || len(rows) == 0 {
		return ""
	}
	ev := &pb.StreamEvent{}
	if jsonIn.Unmarshal(rows[0].Body, ev) != nil || ev.GetThreadOrigin().GetBy() != "coordinator" {
		return ""
	}
	return PersonSaid(ev.GetThreadOrigin().GetFrom())
}

// PersonSaid is the paragraph that quotes the person's messages for an agent, empty when there are none.
func PersonSaid(from []*pb.StartedFrom) string {
	if len(from) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nThe person's own words in the project chat, which this brief is for:")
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
