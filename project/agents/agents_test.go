package agents

import (
	"context"
	"errors"
	"slices"
	"testing"

	"example.com/app/project/policy"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type noHost struct{}

func (noHost) Audit(context.Context, string, string, any) {}
func (noHost) ReplacePaused(context.Context)              {}

func TestSetRefusesAnAgentWithoutAKnownHarness(t *testing.T) {
	t.Parallel()
	s := New(nil, noHost{})
	for _, a := range []*pb.Agent{nil, {}, {Harness: "vim"}, {Harness: "Claude-Code"}, {Harness: "script"}} {
		_, err := s.Set(context.Background(), who.Identity{UserID: "u1"}, a)
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != "bad_request" {
			t.Errorf("Set(%v) error = %v, want bad_request", a, err)
		}
	}
}

func TestForFindsTheAgentOfAHarness(t *testing.T) {
	t.Parallel()
	as := []*pb.Agent{{Id: "a1", Harness: "codex"}, {Id: "a2", Harness: "claude-code"}, {Id: "a3", Harness: "codex"}}
	if got := For(as, "codex"); got == nil || got.Id != "a1" {
		t.Errorf("For(codex) = %v, want the first one", got)
	}
	if got := For(as, "opencode"); got != nil {
		t.Errorf("For(opencode) = %v, want none", got)
	}
	if got := For(nil, "codex"); got != nil {
		t.Errorf("For on no agents = %v", got)
	}
}

func TestRulesComeOnlyFromTheTogglesThatAreOn(t *testing.T) {
	t.Parallel()
	if got := Rules([]*pb.Agent{{Harness: "codex"}}); len(got) != 0 {
		t.Fatalf("an agent with no toggles gave %d rules", len(got))
	}
	notes := func(a *pb.Agent) []string {
		var out []string
		for _, r := range Rules([]*pb.Agent{a}) {
			out = append(out, r.Note)
			if r.Effect != policy.Allow || !slices.Equal(r.Env, []string{"dev"}) || !slices.Equal(r.Harness, []string{a.Harness}) {
				t.Errorf("rule %+v is not an allow rule for dev and %s", r, a.Harness)
			}
		}
		return out
	}
	if got := notes(&pb.Agent{Harness: "codex", AutoTests: true}); !slices.Equal(got, []string{"agent: tests and linters"}) {
		t.Errorf("tests toggle: %v", got)
	}
	if got := notes(&pb.Agent{Harness: "codex", AutoEdits: true}); !slices.Equal(got, []string{"agent: edit files", "agent: open PRs"}) {
		t.Errorf("edits toggle: %v", got)
	}
	if got := notes(&pb.Agent{Harness: "codex", AutoPackages: true}); !slices.Equal(got, []string{"agent: install packages"}) {
		t.Errorf("packages toggle: %v", got)
	}
}

func TestRulesDecideForTheAgentsHarnessInDevOnly(t *testing.T) {
	t.Parallel()
	ask := policy.Rule{Effect: policy.Ask, Note: "ask every step"}
	rules := append(Rules([]*pb.Agent{{Harness: "codex", AutoTests: true, AutoEdits: true, AutoPackages: true}}), ask)
	cases := []struct {
		name string
		req  policy.Request
		want policy.Effect
	}{
		{"tests run", policy.Request{Env: "dev", Harness: "codex", Action: "shell", Detail: "go test ./..."}, policy.Allow},
		{"linters run", policy.Request{Env: "dev", Harness: "codex", Action: "shell", Detail: "pnpm lint"}, policy.Allow},
		{"files are edited", policy.Request{Env: "dev", Harness: "codex", Action: "file_write", Detail: "a.go"}, policy.Allow},
		{"a commit is made", policy.Request{Env: "dev", Harness: "codex", Action: "shell", Detail: "git commit -m x"}, policy.Allow},
		{"a branch is pushed", policy.Request{Env: "dev", Harness: "codex", Action: "push", Detail: "git push origin feature"}, policy.Allow},
		{"packages install", policy.Request{Env: "dev", Harness: "codex", Action: "shell", Detail: "npm install zod"}, policy.Allow},
		{"another command still asks", policy.Request{Env: "dev", Harness: "codex", Action: "shell", Detail: "curl example.com"}, policy.Ask},
		{"another harness still asks", policy.Request{Env: "dev", Harness: "claude-code", Action: "shell", Detail: "go test ./..."}, policy.Ask},
		{"production still asks", policy.Request{Env: "prod", Harness: "codex", Action: "shell", Detail: "go test ./..."}, policy.Ask},
	}
	for _, c := range cases {
		if got := policy.Decide(rules, c.req).Effect; got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestUsableNarrowsWhatAMachineHas(t *testing.T) {
	t.Parallel()
	has := []string{"claude-code", "codex", "script"}
	cases := []struct {
		name    string
		machine store.Machine
		agents  []*pb.Agent
		want    []string
	}{
		{"everything when nothing narrows", store.Machine{Name: "mac"}, nil, has},
		{"only what you allowed there, scripts always", store.Machine{Name: "mac", Allowed: []string{"codex"}}, nil, []string{"codex", "script"}},
		{"an agent that runs elsewhere is left out", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux"}}}, []string{"claude-code", "script"}},
		{"an agent that runs here stays", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux", "mac"}}}, has},
		{"an agent with no list runs anywhere", store.Machine{Name: "mac"}, []*pb.Agent{{Harness: "codex"}}, has},
		{"both narrow", store.Machine{Name: "mac", Allowed: []string{"codex"}}, []*pb.Agent{{Harness: "codex", Machines: []string{"linux"}}}, []string{"script"}},
	}
	for _, c := range cases {
		if got := Usable(c.machine, has, c.agents); !slices.Equal(got, c.want) {
			t.Errorf("%s: Usable = %v, want %v", c.name, got, c.want)
		}
	}
	if got := Usable(store.Machine{}, nil, nil); len(got) != 0 {
		t.Errorf("a machine with nothing can use %v", got)
	}
}
