package chat

import (
	"fmt"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A turn that failed is tried once more. After that, as at a limit and without a sign-in, the next host has the wake,
// until there is none. The first is tried again later, and the chat hears of that only when it worked.
func TestWhatBecomesOfAWake(t *testing.T) {
	t.Parallel()
	hosts := []*pb.CoordinatorHost{{Harness: "codex", Model: "a"}, {Harness: "claude-code", Model: "b"}, {Harness: "gemini-cli", Model: "c"}}
	now := time.UnixMilli(1_000_000)
	const hour, soon, signedIn = 1_000_000 + 3_600_000, 1_000_000 + 300_000, -1
	for _, c := range []struct {
		name  string
		kind  string
		tries int32
		at    int32 // the project's host
		ran   int   // the one that had the turn; 3 is none of them
		e     ending
		state string
		next  int32 // the project's host from then on
		until int64 // when the first is tried again: signedIn is once it is, or its key has room
		says  string
	}{
		{"done", "chat.message", 1, 0, 0, ending{outcome: "ok", took: time.Second, reads: 2}, "done", 0, 0, "completed in 1000 ms with 2 reads"},
		{"your message ran out of time", "chat.message", 1, 0, 0, ending{outcome: "timed_out"}, "failed", 0, 0, "The coordinator ran out of time on this one. Ask again, or ask it to start a thread"},
		{"news ran out of time", "thread.idle", 1, 0, 0, ending{outcome: "timed_out"}, "failed", 0, 0, ""},
		{"an error", "chat.message", 1, 0, 0, ending{outcome: "error"}, "queued", 0, 0, ""},
		{"an error again", "chat.message", 2, 0, 0, ending{outcome: "error"}, "queued", 1, soon, "Coordinator on Claude for now: Codex failed"},
		{"no program starts", "chat.message", 1, 0, 0, ending{outcome: "error", last: true}, "queued", 1, soon, "Coordinator on Claude for now: Codex failed"},
		{"an error of the next one", "chat.message", 3, 1, 1, ending{outcome: "error"}, "queued", 2, soon, "Coordinator on Gemini for now: Claude failed"},
		{"an error, with nobody left", "chat.message", 4, 2, 2, ending{outcome: "error"}, "failed", 2, 0, "The coordinator can't answer right now: its turn failed on every host. Ask again in a moment"},
		{"a limit", "chat.message", 1, 0, 0, ending{outcome: "limit", resets: 5_000_000}, "queued", 1, 5_000_000, "claude-code b: limit until 5000000"},
		{"a limit that does not say when it is over", "chat.message", 1, 0, 0, ending{outcome: "limit"}, "queued", 1, hour, "claude-code b: limit until 4600000"},
		{"a limit, with nobody left", "thread.idle", 1, 2, 2, ending{outcome: "limit"}, "failed", 2, 0, "The coordinator can't answer right now: every host is at its limit"},
		{"no sign-in", "chat.message", 1, 0, 0, ending{outcome: "no_login", on: "studio"}, "queued", 1, signedIn, "Coordinator on Claude for now: Codex is not signed in on studio"},
		{"no sign-in, with nobody left", "chat.message", 1, 2, 2, ending{outcome: "no_login", on: "studio"}, "failed", 2, 0, "The coordinator can't answer right now: Gemini is not signed in on studio"},
		{"its key has cost the day's limit", "chat.message", 0, 0, 0, ending{outcome: "spent"}, "queued", 1, signedIn, "Coordinator on Claude for now: Codex's API key has reached its daily limit"},
		{"a key at its limit, with nobody left", "chat.message", 0, 2, 2, ending{outcome: "spent"}, "failed", 2, 0, "The coordinator can't answer right now: Gemini's API key has reached its daily limit. Raise it in the settings under Advanced, or ask again tomorrow"},

		{"the first works again", "chat.message", 1, 2, 0, ending{outcome: "ok"}, "done", 0, 0, "codex a: back until 0"},
		{"the one that stands in is done", "chat.message", 1, 1, 1, ending{outcome: "ok"}, "done", 1, 0, "completed in 0 ms with 0 reads"},
		{"the first fails again", "chat.message", 1, 2, 0, ending{outcome: "error"}, "queued", 2, soon, ""},
		{"the first ran out of time", "chat.message", 1, 1, 0, ending{outcome: "timed_out"}, "failed", 1, 0, "The coordinator ran out of time on this one. Ask again, or ask it to start a thread"},
		{"the first is still not signed in", "chat.message", 1, 1, 0, ending{outcome: "no_login"}, "queued", 1, signedIn, ""},
		{"the first is at its next limit", "chat.message", 1, 1, 0, ending{outcome: "limit", resets: 5_000_000}, "queued", 1, 5_000_000, "claude-code b: limit until 5000000"},

		{"you put another one first meanwhile", "chat.message", 1, 0, 3, ending{outcome: "error"}, "queued", 0, soon, ""},
		{"and the one before was at its limit", "chat.message", 1, 0, 3, ending{outcome: "limit"}, "queued", 0, hour, ""},
		{"and the one before was done", "chat.message", 1, 1, 3, ending{outcome: "ok"}, "done", 1, 0, "completed in 0 ms with 0 reads"},
	} {
		w := &store.Wake{ID: "wk_1", ProjectID: "p1", Kind: c.kind, Attempts: c.tries}
		had := append(hosts, &pb.CoordinatorHost{Harness: "opencode"})[c.ran]
		cs := &store.CoordinatorState{HostIndex: c.at, HostSession: "s1"}
		v := judge(w, &store.CoordinatorAgent{Harness: had.Harness, Model: had.Model}, cs, hosts, &c.e, now)
		var says string
		for _, ev := range v.shown { // the last one, if there are more
			switch b := ev.Body.(type) {
			case *pb.StreamEvent_QuietLine:
				says = b.QuietLine.Text
			case *pb.StreamEvent_TurnEnd:
				says = fmt.Sprintf("%s in %d ms with %d reads", b.TurnEnd.Reason, b.TurnEnd.DurationMs, b.TurnEnd.Reads)
			case *pb.StreamEvent_HostChanged:
				says = fmt.Sprintf("%s %s: %s until %d", b.HostChanged.Harness, b.HostChanged.Model, b.HostChanged.Reason, b.HostChanged.UntilMs)
			}
		}
		if v.state != c.state || says != c.says {
			t.Errorf("%s: %s, the chat says %q", c.name, v.state, says)
		}
		next, until := c.at, int64(0)
		if h := v.host; h != nil {
			if next = h.HostIndex; h.SwitchedUntil.Valid {
				until = h.SwitchedUntil.Time.UnixMilli()
			} else if next > 0 {
				until = signedIn
			}
			if h.ProjectID != "p1" || (h.HostSession != "") != (c.e.outcome == "ok") {
				t.Errorf("%s: the project's host is %+v", c.name, h)
			}
		}
		if next != c.next || until != c.until {
			t.Errorf("%s: the project's host is %d until %d", c.name, next, until)
		}
	}
}

// Every model of an agent is on the same key.
func TestAKeyAtItsLimitIsSoForEveryModel(t *testing.T) {
	t.Parallel()
	hosts := []*pb.CoordinatorHost{{Harness: "claude-code", Model: "a"}, {Harness: "claude-code", Model: "b"}, {Harness: "codex"}, {Harness: "claude-code", Model: "a"}}
	for name, c := range map[string]struct {
		hosts []*pb.CoordinatorHost
		says  string
	}{
		"another agent is next":   {hosts, "Coordinator on Codex for now: Claude's API key has reached its daily limit"},
		"there is no other agent": {hosts[:2], "The coordinator can't answer right now: Claude's API key has reached its daily limit. Raise it in the settings under Advanced, or ask again tomorrow"},
	} {
		v := judge(&store.Wake{}, &store.CoordinatorAgent{Harness: "claude-code", Model: "a"}, &store.CoordinatorState{}, c.hosts, &ending{outcome: "spent"}, time.Now())
		if says := v.shown[0].GetQuietLine().GetText(); len(v.shown) != 1 || says != c.says {
			t.Errorf("%s: the chat says %q", name, says)
		}
	}
}
