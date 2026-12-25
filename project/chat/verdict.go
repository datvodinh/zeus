package chat

import (
	"time"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// ending is how a turn on a wake ended.
type ending struct {
	// outcome is ok, timed_out, limit, error or no_login.
	outcome string
	took    time.Duration
	reads   int32
	// resets is when a limit is over, in Unix milliseconds, if the host said so.
	resets int64
	// last: another try with the same host is of no use.
	last bool
}

// verdict is what becomes of a wake after a turn.
type verdict struct {
	// state is done, failed, or queued for one more turn.
	state string
	// host is the project's from then on, if it is another one.
	host *store.UpsertCoordinatorStateParams
	// shown is what the chat gets of it.
	shown []*pb.StreamEvent
}

// judge: a turn that failed is tried once more, and after that, as at a limit and without a sign-in, the wake goes to the
// next host in the order, until there is none.
func judge(w *store.Wake, cs *store.CoordinatorState, hosts []*pb.CoordinatorHost, e *ending, now time.Time) verdict {
	line := func(text string) []*pb.StreamEvent {
		return []*pb.StreamEvent{{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}}}
	}
	switch e.outcome {
	case "ok":
		return verdict{state: "done", shown: []*pb.StreamEvent{{Id: "turn:" + w.ID, Turn: w.ID, Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{
			Reason: "completed", DurationMs: e.took.Milliseconds(), Reads: e.reads,
		}}}}}
	case "timed_out":
		v := verdict{state: "failed"}
		if w.Kind == "chat.message" {
			v.shown = line("The coordinator ran out of time on this one. Ask again, or ask it to start a thread")
		}
		return v
	}
	if e.outcome == "error" && !e.last && w.Attempts < 2 {
		return verdict{state: "queued"}
	}
	next := int(cs.HostIndex) + 1
	if next >= len(hosts) {
		return verdict{state: "failed", shown: line(noHostLeft(e.outcome))}
	}
	until := now.Add(time.Hour)
	if e.resets > 0 {
		until = time.UnixMilli(e.resets)
	}
	hc := &pb.HostChanged{Harness: hosts[next].Harness, Model: hosts[next].Model, UntilMs: until.UnixMilli(), Reason: e.outcome}
	if e.outcome == "no_login" {
		hc.SkippedModel = hosts[cs.HostIndex].Model
	}
	return verdict{
		state: "queued",
		host:  &store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: int32(next), SwitchedUntil: pgval.Tsz(until)},
		shown: []*pb.StreamEvent{{Body: &pb.StreamEvent_HostChanged{HostChanged: hc}}},
	}
}

// noHostLeft is the chat's line when the last host in the order could not take a wake either.
func noHostLeft(outcome string) string {
	if outcome == "no_login" {
		return "The coordinator can't answer right now: no machine is signed in for its model"
	}
	if outcome == "error" {
		return "The coordinator can't answer right now: its turn failed on every host. Ask again in a moment"
	}
	return "The coordinator can't answer right now: every host is at its limit"
}
