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
