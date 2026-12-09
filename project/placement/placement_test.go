package placement

import (
	"strings"
	"testing"
)

func worker(id string, edit ...func(*Machine)) Machine {
	m := Machine{ID: id, Name: id, Role: "code", Env: "dev", OS: "linux", Harnesses: []string{"claude-code"}, Online: true, Approved: true, Capacity: 2}
	for _, e := range edit {
		e(&m)
	}
	return m
}

func TestPlacePicksAFittingMachineAndItsHarness(t *testing.T) {
	t.Parallel()
	d := Place(Request{}, []Machine{worker("a")})
	if d.Paused || d.Machine != "a" || d.Harness != "claude-code" {
		t.Fatalf("decision = %+v, want machine a on claude-code", d)
	}
	if d.Reason != "the only computer that fits" {
		t.Errorf("Reason = %q", d.Reason)
	}
}

func TestPlaceFiltersEachUnfitMachineAndSaysWhy(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		req        Request
		edit       func(*Machine)
		reason, fx string
	}{
		{"offline", Request{}, func(m *Machine) { m.Online = false }, "No computer is online", "Turn on a paired computer"},
		{"offline Mac", Request{Needs: Needs{OS: "macos"}}, func(m *Machine) { m.Online = false; m.OS = "macOS" }, "No Mac is online", "Turn on a paired Mac"},
		{"busy", Request{}, func(m *Machine) { m.Running = 2 }, "Every computer that fits is busy", "frees up"},
		{"wrong role for computer work", Request{Needs: Needs{Kind: "computer"}}, nil, "No computer fits", "Pair a computer"},
		{"wrong env", Request{Needs: Needs{Env: "prod"}}, nil, "No computer fits", "Pair a computer for prod"},
		{"wrong os", Request{Needs: Needs{OS: "windows"}}, nil, "No Windows PC fits", "Pair a Windows PC"},
		{"other os name", Request{Needs: Needs{OS: "plan9"}}, nil, "No plan9 computer fits", "Pair a plan9 computer"},
		{"missing app", Request{Needs: Needs{Apps: []string{"Xcode", "Figma"}}}, func(m *Machine) { m.Apps = []string{"xcode"} }, "No computer has Xcode, Figma", "Pair a computer with Xcode, Figma"},
		{"missing secret", Request{Needs: Needs{Secrets: []string{"stripe"}}}, nil, "No computer holds the credentials it needs", "Add stripe in Connections"},
		{"no harness", Request{}, func(m *Machine) { m.Harnesses = nil }, "No agent login has room right now", "limit resets"},
		{"fixed harness missing", Request{Harness: "codex"}, nil, "No agent login has room right now", "limit resets"},
		{"fixed harness has no room", Request{Harness: "claude-code", Available: []string{"codex"}}, nil, "No agent login has room right now", "limit resets"},
		{"none of the available harnesses", Request{Available: []string{"codex"}}, nil, "No agent login has room right now", "limit resets"},
		{"harness without its key", Request{Harness: "gemini-cli"}, func(m *Machine) { m.NoKey = []string{"gemini-cli"} }, "No worker has a Gemini key", "Set GEMINI_API_KEY"},
		{"unknown harness without its key", Request{Harness: "other"}, func(m *Machine) { m.NoKey = []string{"other"} }, "No worker has a key for other", "Set its provider's key"},
		{"script needs a sandbox", Request{Needs: Needs{Script: true, Runtime: "sandbox"}}, func(m *Machine) { m.HostScripts = true }, "No computer can run this script in a sandbox", "bubblewrap"},
		{"script needs the host", Request{Needs: Needs{Script: true, Runtime: "host"}}, func(m *Machine) { m.Sandbox = true }, "No computer allows scripts outside a sandbox", "Allow host scripts"},
		{"script with neither", Request{Needs: Needs{Script: true}}, nil, "No computer can run this script in a sandbox", "bubblewrap"},
		{"avoided", Request{Avoid: []string{"a"}}, nil, "No computer fits", "Pair a computer"},
		{"no capability node", Request{Needs: Needs{Kind: "capability", Env: "prod"}}, func(m *Machine) { m.Env = "prod" }, "No capability node fits", "Pair a capability node for prod"},
		{"unknown kind", Request{Needs: Needs{Kind: "quantum"}}, nil, "No computer fits", "Pair a computer"},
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

func TestPlaceNeverUsesAnUnapprovedMachine(t *testing.T) {
	t.Parallel()
	d := Place(Request{}, []Machine{worker("a", func(m *Machine) { m.Approved = false })})
	if !d.Paused || d.Reason != "No computer fits" {
		t.Fatalf("decision = %+v, want paused: an unapproved computer is not even counted", d)
	}
}

func TestPlaceWithNoMachinesPauses(t *testing.T) {
	t.Parallel()
	if d := Place(Request{}, nil); !d.Paused || d.Fix != "Pair a computer" {
		t.Fatalf("decision = %+v", d)
	}
}

func TestPlaceMatchesOSAppsAndSecretsWithoutCase(t *testing.T) {
	t.Parallel()
	m := worker("a", func(m *Machine) { m.OS = "macOS"; m.Apps = []string{"Xcode"}; m.Secrets = []string{"GitHub"} })
	d := Place(Request{Needs: Needs{OS: "MACOS", Apps: []string{"xcode"}, Secrets: []string{"github"}}}, []Machine{m})
	if d.Paused || d.Machine != "a" {
		t.Fatalf("decision = %+v, want machine a", d)
	}
}

func TestPlaceRolesByKind(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind, role string
		fits       bool
	}{
		{"", "code", true},
		{"", "computer", true},
		{"", "capability", false},
		{"code", "code", true},
		{"code", "computer", true},
		{"code", "capability", false},
		{"computer", "computer", true},
		{"computer", "code", false},
		{"capability", "capability", true},
		{"capability", "code", false},
	}
	for _, c := range cases {
		m := worker("a", func(m *Machine) { m.Role = c.role })
		d := Place(Request{Needs: Needs{Kind: c.kind}}, []Machine{m})
		if d.Paused == c.fits {
			t.Errorf("kind %q on a %s machine: paused = %v, want fits = %v", c.kind, c.role, d.Paused, c.fits)
		}
	}
}

func TestPlaceCapabilityWorkNeedsNoHarness(t *testing.T) {
	t.Parallel()
	m := worker("node", func(m *Machine) { m.Role = "capability"; m.Harnesses = nil })
	d := Place(Request{Needs: Needs{Kind: "capability"}}, []Machine{m})
	if d.Paused || d.Machine != "node" || d.Harness != "" {
		t.Fatalf("decision = %+v, want the node with no harness", d)
	}
}

func TestPlaceZeroCapacityIsNeverBusy(t *testing.T) {
	t.Parallel()
	m := worker("a", func(m *Machine) { m.Capacity = 0; m.Running = 50 })
	if d := Place(Request{}, []Machine{m}); d.Paused {
		t.Fatalf("decision = %+v, want it placed", d)
	}
}

func TestPlaceHarnessChoice(t *testing.T) {
	t.Parallel()
	both := worker("a", func(m *Machine) { m.Harnesses = []string{"claude-code", "codex"} })
	cases := []struct {
		name string
		req  Request
		want string
	}{
		{"the machine's first when nothing is asked", Request{}, "claude-code"},
		{"the thread's fixed harness", Request{Harness: "codex"}, "codex"},
		{"the first available one the machine has", Request{Available: []string{"gemini-cli", "codex", "claude-code"}}, "codex"},
		{"the fixed harness when it has room", Request{Harness: "codex", Available: []string{"claude-code", "codex"}}, "codex"},
	}
	for _, c := range cases {
		if d := Place(c.req, []Machine{both}); d.Harness != c.want {
			t.Errorf("%s: Harness = %q (%+v), want %q", c.name, d.Harness, d, c.want)
		}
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
			"a preferred computer beats an idle one",
			Needs{Prefer: []string{"b"}},
			[]Machine{worker("a"), worker("b", func(m *Machine) { m.Running = 1 })},
			"b", "your preferred computer",
		},
		{
			"the earlier preference wins",
			Needs{Prefer: []string{"c", "b"}},
			[]Machine{worker("a"), worker("b"), worker("c")},
			"c", "your preferred computer",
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

func TestPlaceAvoidsTheMachineARunJustLeft(t *testing.T) {
	t.Parallel()
	d := Place(Request{Avoid: []string{"a"}}, []Machine{worker("a"), worker("b", func(m *Machine) { m.Running = 1 })})
	if d.Machine != "b" {
		t.Fatalf("decision = %+v, want machine b", d)
	}
}

func TestPausedReasonPrecedence(t *testing.T) {
	t.Parallel()
	offline := worker("off", func(m *Machine) { m.Online = false })
	busy := worker("busy", func(m *Machine) { m.Running = 2 })
	noHarness := worker("nh", func(m *Machine) { m.Harnesses = nil })
	noKey := worker("nk", func(m *Machine) { m.Harnesses = nil; m.NoKey = []string{"computer-use"} })
	cases := []struct {
		name     string
		req      Request
		machines []Machine
		reason   string
	}{
		{"offline comes before busy", Request{}, []Machine{offline, busy}, "No computer is online"},
		{"busy comes before a missing harness", Request{}, []Machine{busy, noHarness}, "Every computer that fits is busy"},
		{"a missing key is named only when no login is the problem elsewhere", Request{Harness: "computer-use"}, []Machine{noKey}, "No worker has an Anthropic key"},
		{"a missing key beside a missing harness is a login problem", Request{Harness: "computer-use"}, []Machine{noKey, noHarness}, "No agent login has room right now"},
		{
			"an offline machine does not hide a missing app",
			Request{Needs: Needs{Apps: []string{"Xcode"}}},
			[]Machine{offline, worker("a")},
			"No computer has Xcode",
		},
	}
	for _, c := range cases {
		if d := Place(c.req, c.machines); d.Reason != c.reason {
			t.Errorf("%s: Reason = %q, want %q", c.name, d.Reason, c.reason)
		}
	}
}

func TestPlaceAppsOnTheWrongRoleNamesTheApps(t *testing.T) {
	t.Parallel()
	d := Place(Request{Needs: Needs{Kind: "computer", Apps: []string{"Figma"}}}, []Machine{worker("a")})
	if d.Reason != "No computer has Figma" {
		t.Fatalf("Reason = %q", d.Reason)
	}
}

func TestLacksKeyRespectsTheAvailableHarnesses(t *testing.T) {
	t.Parallel()
	m := worker("a", func(m *Machine) { m.Harnesses = nil; m.NoKey = []string{"gemini-cli"} })
	d := Place(Request{Available: []string{"claude-code"}}, []Machine{m})
	if d.Reason != "No agent login has room right now" {
		t.Fatalf("Reason = %q: a harness with no room is not a missing key", d.Reason)
	}
	d = Place(Request{Available: []string{"gemini-cli"}}, []Machine{m})
	if d.Reason != "No worker has a Gemini key" {
		t.Fatalf("Reason = %q", d.Reason)
	}
}
