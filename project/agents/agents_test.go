package agents

import (
	"context"
	"slices"
	"testing"

	"example.com/app/project/policy"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type noHost struct{}

func (noHost) Audit(context.Context, string, string, any) {}
func (noHost) ReplacePaused(context.Context)              {}

func TestRulesDecideForTheAgentsHarnessOnly(t *testing.T) {
	t.Parallel()
	ask := policy.Rule{Effect: policy.Ask, Note: "ask every step"}
	rules := append(Rules([]*pb.Agent{{Harness: "codex", AutoTests: true, AutoEdits: true, AutoPackages: true}}), ask)
	cases := []struct {
		name string
		req  policy.Request
		want policy.Effect
	}{
		{"tests run", policy.Request{Harness: "codex", Action: "shell", Detail: "go test ./..."}, policy.Allow},
		{"linters run", policy.Request{Harness: "codex", Action: "shell", Detail: "pnpm lint"}, policy.Allow},
		{"files are edited", policy.Request{Harness: "codex", Action: "file_write", Detail: "a.go"}, policy.Allow},
		{"a commit is made", policy.Request{Harness: "codex", Action: "shell", Detail: "git commit -m x"}, policy.Allow},
		{"a branch is pushed", policy.Request{Harness: "codex", Action: "push", Detail: "git push origin feature"}, policy.Allow},
		{"packages install", policy.Request{Harness: "codex", Action: "shell", Detail: "npm install zod"}, policy.Allow},
		{"another command still asks", policy.Request{Harness: "codex", Action: "shell", Detail: "curl example.com"}, policy.Ask},
		{"another harness still asks", policy.Request{Harness: "claude-code", Action: "shell", Detail: "go test ./..."}, policy.Ask},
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
