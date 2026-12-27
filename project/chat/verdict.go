package chat

import (
	"cmp"
	"time"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// ending is how a turn on a wake ended.
type ending struct {
	// outcome is ok, timed_out, limit, error or no_login, or spent: its host's key has cost the day's limit.
	outcome string
	took    time.Duration
	reads   int32
	// resets is when a limit is over, in Unix milliseconds, if the host said so.
	resets int64
	// last: another try with the same host is of no use.
	last bool
	// on is the computer that its host is not signed in on.
	on string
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

// judge: a turn that failed is tried once more. After that, as at a limit and without a sign-in, the wake goes to the next
// host in the order, until there is none. That one stands in for the first host, which a later wake tries again
// (triesFirst). The chat hears that it is back once a turn on it came to its end, and of no try that came to nothing.
func judge(w *store.Wake, r *store.CoordinatorAgent, cs *store.CoordinatorState, hosts []*pb.CoordinatorHost, e *ending, now time.Time) verdict {
	line := func(text string) []*pb.StreamEvent {
		return []*pb.StreamEvent{{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: text}}}}
	}
	changed := func(to *pb.CoordinatorHost, reason string, until int64) *pb.StreamEvent {
		return &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{Harness: to.Harness, Model: to.Model, Reason: reason, UntilMs: until}}}
	}
	had := func(h *pb.CoordinatorHost) bool { return h.Harness == r.Harness && h.Model == r.Model }
	// The turn was on the project's own host, or on another one: on the first, for a try, or on one that is not in your
	// order any more. The project's own has the wake after that.
	at := int(cs.HostIndex)
	own, next := had(hosts[at]), at
	if own {
		next++
	}
	for e.outcome == "spent" && next < len(hosts) && hosts[next].Harness == r.Harness {
		next++ // another model on the same key
	}
	switch {
	case e.outcome == "ok":
		v := verdict{state: "done", shown: []*pb.StreamEvent{{Id: "turn:" + w.ID, Turn: w.ID, Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{
			Reason: "completed", DurationMs: e.took.Milliseconds(), Reads: e.reads,
		}}}}}
		if at > 0 && !own && had(hosts[0]) {
			v.host = &store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostSession: cs.HostSession}
			v.shown = append(v.shown, changed(hosts[0], "back", 0))
		}
		return v
	case e.outcome == "timed_out":
		v := verdict{state: "failed"}
		if w.Kind == "chat.message" {
			v.shown = line("The coordinator ran out of time on this one. Ask again, or ask it to start a thread")
		}
		return v
	case e.outcome == "error" && own && !e.last && w.Attempts < 2:
		return verdict{state: "queued"}
	case next == len(hosts):
		return verdict{state: "failed", shown: line("The coordinator can't answer right now: " + noHostLeft(r, e))}
	}
	v := verdict{state: "queued", host: &store.UpsertCoordinatorStateParams{ProjectID: w.ProjectID, HostIndex: int32(next)}}
	switch e.outcome {
	case "limit":
		until := now.Add(time.Hour)
		if e.resets > 0 {
			until = time.UnixMilli(e.resets)
		}
		v.host.SwitchedUntil = pgval.Tsz(until)
		if next > 0 {
			v.shown = []*pb.StreamEvent{changed(hosts[next], "limit", until.UnixMilli())}
		}
		return v
	case "error":
		v.host.SwitchedUntil = pgval.Tsz(now.Add(passedOver))
	} // without a sign-in, or at its key's daily limit, it is until that is no more so (triesFirst)
	if own {
		v.shown = line("Coordinator on " + called(hosts[next].Harness) + " for now: " + why(r, e))
	}
	return v
}

// passedOver is for how long a host that failed is not tried again.
const passedOver = 5 * time.Minute

// why is what kept a host from a wake, in the chat's words.
func why(r *store.CoordinatorAgent, e *ending) string {
	switch e.outcome {
	case "no_login":
		return called(r.Harness) + " is not signed in on " + e.on
	case "spent":
		return called(r.Harness) + "'s API key has reached its daily limit"
	}
	return called(r.Harness) + " failed"
}

// noHostLeft is why the last host in the order could not take a wake either.
func noHostLeft(r *store.CoordinatorAgent, e *ending) string {
	switch e.outcome {
	case "no_login":
		return why(r, e)
	case "spent":
		return why(r, e) + ". Raise it in the settings under Advanced, or ask again tomorrow"
	case "error":
		return "its turn failed on every host. Ask again in a moment"
	}
	return "every host is at its limit"
}

// called is an agent's name in the chat.
func called(harness string) string {
	return cmp.Or(map[string]string{
		"claude-code": "Claude", "codex": "Codex", "opencode": "OpenCode", "gemini-cli": "Gemini", "grok-build": "Grok",
	}[harness], harness)
}
