package threads

import (
	"context"
	"testing"
)

func TestHarnessOfLoginIsTheLoginBeforeItsKind(t *testing.T) {
	t.Parallel()
	cases := []struct{ login, want string }{
		{"claude-code:subscription", "claude-code"},
		{"codex:api_key", "codex"},
		{"a:b:c", "a"},
		{"codex", "codex"},
		{":api_key", ":api_key"},
		{"", ""},
	}
	for _, c := range cases {
		if got := harnessOfLogin(c.login); got != c.want {
			t.Errorf("harnessOfLogin(%q) = %q, want %q", c.login, got, c.want)
		}
	}
}

func TestBadIsABadRequestWithItsMessage(t *testing.T) {
	t.Parallel()
	err := bad("the thread is not %s", "paused")
	if code := codeOf(t, err); code != "bad_request" {
		t.Fatalf("code = %q", code)
	}
	if got, want := err.Error(), "bad_request: the thread is not paused"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}

func TestStartRefusesAThreadWithoutATitleOrAGoal(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, title, goal string }{
		{"no title", "", "do it"},
		{"blank title", " \n\t", "do it"},
		{"no goal", "Fix", ""},
		{"blank goal", "Fix", "   "},
		{"neither", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			th, err := newTestHub(host, nil).Start(context.Background(), StartArgs{Project: "p_1", Title: c.title, Goal: c.goal})
			if err == nil || th != nil {
				t.Fatalf("Start = %v, %v, want a refusal", th, err)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if n := host.emitCount(); n != 0 {
				t.Fatalf("a refused start emitted %d events", n)
			}
		})
	}
}

func TestTurnOfIsOneStatePerRunAndStartsInATurn(t *testing.T) {
	t.Parallel()
	h := newTestHub(&fakeHost{}, nil)
	a := h.turnOf("r_1")
	if !a.inTurn || a.queued != 0 {
		t.Fatalf("a new run's turn state = inTurn %v, queued %d; a run starts in its first turn", a.inTurn, a.queued)
	}
	if h.turnOf("r_1") != a {
		t.Fatal("the same run got a second turn state")
	}
	if h.turnOf("r_2") == a {
		t.Fatal("two runs share a turn state")
	}
}
