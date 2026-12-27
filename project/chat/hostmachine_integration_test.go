//go:build integration

package chat_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// A host that cannot take your message has the next one stand in for it, and the chat says why. It is tried again when that
// may be over, and the chat says that it is back once it was done with a message, and nothing when it was not.
func TestAnotherHostStandsInUntilTheFirstWorksAgain(t *testing.T) {
	ctx := context.Background()
	w, o := atWork(t)
	var chat []string
	is := func(harness string, says ...string) {
		t.Helper()
		w.Side.Coordinator.Pass(ctx, 0)
		o.hearAll()
		chat = append(chat, says...)
		if got := told(w.Events(t, "chat:p1")); o.stay.Run.Harness != harness || !o.mind().some() || !slices.Equal(got, chat) {
			t.Fatalf("it is on %s, and the chat says %q", o.stay.Run.Harness, got)
		}
	}
	fails := func(noLogin bool) {
		o.leave("no program starts")
		o.noLogin = noLogin
		o.post(100, true)
	}
	done := func() {
		o.say("It is done.")
		o.end("completed")
		o.post(100, true)
	}

	fails(true)
	is("codex", "Coordinator on Codex for now: Claude is not signed in on m1")
	done()
	signedIn(t, w, "no")
	say(t, w, "And a hotel")
	is("codex")
	done()
	signedIn(t, w, "yes")
	say(t, w, "Or a tent")
	is("claude-code")
	fails(false)
	is("codex")
	done()
	say(t, w, "Or none")
	is("codex") // that was just now
	done()
	set(t, w, `UPDATE coordinator_state SET switched_until = now() - interval '1 second'`)
	say(t, w, "By train")
	is("claude-code")
	done()
	say(t, w, "Or by bus")
	is("claude-code", "claude-code: back")
}

// Somebody signed in at one coordinator: wherever the first host was passed over for that, it is tried again.
func TestASignInHasTheFirstHostTriedAgain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := sidetest.New(t)
	m, _ := w.Machine(t, "m1", "coordinator", "opencode")
	reset := time.Now().Add(time.Hour)
	for id, cs := range map[string]store.UpsertCoordinatorStateParams{"asks": {}, "waits": {HostIndex: 1}, "limit": {HostIndex: 1, SwitchedUntil: pgval.Tsz(reset)}} {
		w.Project(t, id, id)
		cs.ProjectID = id
		if err := w.Q.UpsertCoordinatorState(ctx, cs); err != nil {
			t.Fatal(err)
		}
	}
	set(t, w, `UPDATE projects SET coordinator_machine = 'm1'`)
	if _, err := w.Q.EnqueueWake(ctx, store.EnqueueWakeParams{ID: "wk_1", ProjectID: "asks", Kind: "chat.message", Envelope: "{}"}); err != nil {
		t.Fatal(err)
	}
	done := &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "wk_1", Harness: "opencode", Done: true, Ok: true}}}
	if _, _, err := w.Side.FromMachine(ctx, m, done); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]time.Time{"asks": {}, "waits": time.Now(), "limit": reset} {
		cs, err := w.Q.GetCoordinatorState(ctx, id)
		if err != nil || cs.SwitchedUntil.Valid == want.IsZero() || want.Sub(cs.SwitchedUntil.Time).Abs() > time.Minute && !want.IsZero() {
			t.Errorf("%s: the first host is tried again %v (%v)", id, cs.SwitchedUntil, err)
		}
	}
}
