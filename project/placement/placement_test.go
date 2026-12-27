package placement

import (
	"strings"
	"testing"
)

func worker(id string, edit ...func(*Machine)) Machine {
	m := Machine{ID: id, Name: id, Role: "code", OS: "linux", Harnesses: []string{"claude-code"}, Online: true, Approved: true, Capacity: 2}
	for _, e := range edit {
		e(&m)
	}
	return m
}

func TestPlaceFiltersEachUnfitMachineAndSaysWhy(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		req        Request
		edit       func(*Machine)
		reason, fx string
	}{
		{"offline", Request{}, func(m *Machine) { m.Online = false }, "No machine is online", "Turn on a paired machine"},
		{"offline Mac", Request{Needs: Needs{OS: "macos"}}, func(m *Machine) { m.Online = false; m.OS = "macOS" }, "No Mac is online", "Turn on a paired Mac"},
		{"busy", Request{}, func(m *Machine) { m.Running = 2 }, "Every machine that fits is busy", "frees up"},
		{"an older version", Request{}, func(m *Machine) { m.Old = true }, "Every machine that fits has an older version of the app", "updated itself"},
		{"wrong role for computer work", Request{Needs: Needs{Kind: "computer"}}, nil, "No machine fits", "Pair a machine"},
		{"wrong os", Request{Needs: Needs{OS: "windows"}}, nil, "No Windows PC fits", "Pair a Windows PC"},
		{"other os name", Request{Needs: Needs{OS: "plan9"}}, nil, "No plan9 machine fits", "Pair a plan9 machine"},
		{"missing app", Request{Needs: Needs{Apps: []string{"Xcode", "Figma"}}}, func(m *Machine) { m.Apps = []string{"xcode"} }, "No machine has Xcode, Figma", "Pair a machine with Xcode, Figma"},
		{"missing secret", Request{Needs: Needs{Secrets: []string{"stripe"}}}, nil, "No machine holds the credentials it needs", "Add stripe in Connections"},
		{"no harness", Request{}, func(m *Machine) { m.Harnesses = nil }, "No agent login has room right now", "limit resets"},
		{"fixed harness missing", Request{Harness: "codex"}, nil, "No agent login has room right now", "limit resets"},
		{"fixed harness has no room", Request{Harness: "claude-code", Available: []string{"codex"}}, nil, "No agent login has room right now", "limit resets"},
		{"none of the available harnesses", Request{Available: []string{"codex"}}, nil, "No agent login has room right now", "limit resets"},
		{"harness without its key", Request{Harness: "gemini-cli"}, func(m *Machine) { m.NoKey = []string{"gemini-cli"} }, "No machine has a Gemini key", "Set GEMINI_API_KEY"},
		{"unknown harness without its key", Request{Harness: "other"}, func(m *Machine) { m.NoKey = []string{"other"} }, "No machine has a key for other", "Set its provider's key"},
		{"a key at its daily limit", Request{Harness: "claude-code"}, func(m *Machine) { m.Harnesses, m.Spent = nil, []string{"claude-code"} }, "The API key has reached its daily limit", "raise the limit"},
		{"another agent's key", Request{Harness: "codex"}, func(m *Machine) { m.Harnesses, m.Spent = nil, []string{"claude-code"} }, "No agent login has room right now", "limit resets"},
		{"script needs a sandbox", Request{Needs: Needs{Script: true, Runtime: "sandbox"}}, func(m *Machine) { m.HostScripts = true }, "No machine can run this script in a sandbox", "bubblewrap"},
		{"script needs the host", Request{Needs: Needs{Script: true, Runtime: "host"}}, func(m *Machine) { m.Sandbox = true }, "No machine allows scripts outside a sandbox", "Allow host scripts"},
		{"script with neither", Request{Needs: Needs{Script: true}}, nil, "No machine can run this script in a sandbox", "bubblewrap"},
		{"avoided", Request{Avoid: []string{"a"}}, nil, "No machine fits", "Pair a machine"},
		{"no capability node", Request{Needs: Needs{Kind: "capability"}}, nil, "No capability node fits", "Pair a capability node"},
		{"unknown kind", Request{Needs: Needs{Kind: "quantum"}}, nil, "No machine fits", "Pair a machine"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := worker("a")
			if c.edit != nil {
				c.edit(&m)
			}
			d := Place(c.req, []Machine{m})
			if !d.Paused || d.Machine != "" {
				t.Fatalf("decision = %+v, want paused with no machine", d)
			}
			if d.Reason != c.reason {
				t.Errorf("Reason = %q, want %q", d.Reason, c.reason)
			}
			if !strings.Contains(d.Fix, c.fx) {
				t.Errorf("Fix = %q, want it to contain %q", d.Fix, c.fx)
			}
		})
	}
}

func TestPlaceRanking(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		needs    Needs
		machines []Machine
		want     string
		reason   string
	}{
		{
			"a preferred machine beats an idle one",
			Needs{Prefer: []string{"b"}},
			[]Machine{worker("a"), worker("b", func(m *Machine) { m.Running = 1 })},
			"b", "your preferred machine",
		},
		{
			"the earlier preference wins",
			Needs{Prefer: []string{"c", "b"}},
			[]Machine{worker("a"), worker("b"), worker("c")},
			"c", "your preferred machine",
		},
		{
			"the one with the repo beats an idle one",
			Needs{Repo: "acme/web"},
			[]Machine{worker("a"), worker("b", func(m *Machine) { m.Running = 1; m.Repos = []string{"acme/web"} })},
			"b", "has the repo and is least busy",
		},
		{
			"idle beats busy",
			Needs{},
			[]Machine{worker("a", func(m *Machine) { m.Running = 1 }), worker("b")},
			"b", "idle and fits",
		},
		{
			"fewer runs beat more",
			Needs{},
			[]Machine{worker("a", func(m *Machine) { m.Running = 3; m.Capacity = 9 }), worker("b", func(m *Machine) { m.Running = 1; m.Capacity = 9 })},
			"b", "least busy and fits",
		},
		{
			"a code worker beats a computer worker",
			Needs{},
			[]Machine{worker("a", func(m *Machine) { m.Role = "computer" }), worker("b")},
			"b", "idle and fits",
		},
		{
			"then by name",
			Needs{},
			[]Machine{worker("zed"), worker("amy")},
			"amy", "idle and fits",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d := Place(Request{Needs: c.needs}, c.machines)
			if d.Machine != c.want || d.Reason != c.reason {
				t.Fatalf("decision = %+v, want machine %q because %q", d, c.want, c.reason)
			}
		})
	}
}
