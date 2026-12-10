package policy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestModeFallsBackToAuto(t *testing.T) {
	t.Parallel()
	want := map[string]string{"ask_installs": "ask_installs", "ask_every": "ask_every", "ask_risky": "auto", "": "auto", "x": "auto"}
	for mode, w := range want {
		if got := Mode(mode); got != w {
			t.Errorf("Mode(%q) = %q, want %q", mode, got, w)
		}
	}
}

func TestDefaultsDecide(t *testing.T) {
	t.Parallel()
	rules := Defaults()
	cases := []struct {
		name   string
		req    Request
		effect Effect
		risk   string
		note   string
	}{
		{"a shell command just runs", Request{Action: "shell", Detail: "go test ./..."}, Allow, "medium", ""},
		{"an install just runs in auto", Request{Action: "shell", Detail: "npm install left-pad"}, Allow, "medium", ""},
		{"reading a file is allowed by rule", Request{Action: "file_read", Detail: "/etc/hosts"}, Allow, "low", ""},
		{"writing a file", Request{Action: "file_write", Detail: "a.txt"}, Allow, "medium", ""},
		{"rm -rf / is blocked", Request{Action: "shell", Detail: "rm -rf /"}, Deny, "high", "destructive"},
		{"rm -rf of home is blocked", Request{Action: "shell", Detail: "  rm -rf ~/work "}, Deny, "high", "destructive"},
		{"a force push is blocked", Request{Action: "push", Detail: "git push --force origin feature"}, Deny, "high", "destructive"},
		{"a short force push is blocked", Request{Action: "shell", Detail: "git push -f"}, Deny, "high", "destructive"},
		{"dd onto a device is blocked", Request{Action: "shell", Detail: "dd if=/dev/zero of=/dev/sda"}, Deny, "high", "destructive"},
		{"the metadata address is blocked", Request{Action: "network", Host: "169.254.169.254"}, Deny, "high", "blocked host"},
		{"the metadata name is blocked", Request{Action: "network", Host: "metadata.google.internal"}, Deny, "high", "blocked host"},
		{"any other host is reached", Request{Action: "network", Host: "example.com"}, Allow, "medium", ""},
		{"a deploy just runs", Request{Action: "shell", Detail: "kubectl apply -f app.yaml"}, Allow, "medium", ""},
		{"a capability write asks", Request{Action: "capability", Write: true}, Ask, "low", "capability writes"},
		{"a capability read runs", Request{Action: "capability"}, Allow, "low", ""},
		{"publishing asks", Request{Action: "shell", Detail: "npm publish"}, Ask, "medium", "publishing"},
		{"a push to main asks", Request{Action: "push", Detail: "git push origin main"}, Ask, "high", "publishing"},
		{"a push to a branch runs", Request{Action: "push", Detail: "git push origin feature"}, Allow, "high", ""},
		{"a computer action is high risk", Request{Action: "cu_action:click"}, Allow, "high", ""},
		{"spending is high risk", Request{Action: "spend"}, Allow, "high", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := Decide(rules, c.req)
			if got.Effect != c.effect || got.Risk != c.risk {
				t.Fatalf("Decide = %s / %s, want %s / %s", got.Effect, got.Risk, c.effect, c.risk)
			}
			if c.note != "" && (got.Rule == nil || got.Rule.Note != c.note) {
				t.Fatalf("rule = %+v, want the %q rule", got.Rule, c.note)
			}
		})
	}
}

func TestDecideWithNoRulesAllows(t *testing.T) {
	t.Parallel()
	got := Decide(nil, Request{Action: "search"})
	if got.Effect != Allow || got.Rule != nil || got.Risk != "low" {
		t.Fatalf("Decide = %+v", got)
	}
}

func TestDecideOrder(t *testing.T) {
	t.Parallel()
	deny := Rule{Effect: Deny, Cmd: "danger*", Note: "deny"}
	firm := Rule{Effect: Ask, Firm: true, Cmd: "*ship*", Note: "firm"}
	allow := Rule{Effect: Allow, Cmd: "danger*|*ship*|make *", Note: "allow"}
	ask := Rule{Effect: Ask, Note: "ask"}
	rules := []Rule{ask, allow, firm, deny}
	cases := map[string]string{
		"danger ship": "deny",
		"make ship":   "firm",
		"make build":  "allow",
		"ls":          "ask",
	}
	for detail, want := range cases {
		got := Decide(rules, Request{Action: "shell", Detail: detail})
		if got.Rule == nil || got.Rule.Note != want {
			t.Errorf("Decide(%q) matched %+v, want the %s rule", detail, got.Rule, want)
		}
	}
}

func TestForModeAsksByTheMode(t *testing.T) {
	t.Parallel()
	installs, every := ForMode("ask_installs", Network{}), ForMode("ask_every", Network{})
	cases := []struct {
		name   string
		rules  []Rule
		req    Request
		effect Effect
	}{
		{"an install asks in ask_installs", installs, Request{Action: "shell", Detail: "pnpm add zod"}, Ask},
		{"sudo asks in ask_installs", installs, Request{Action: "shell", Detail: "sudo ls"}, Ask},
		{"a deploy asks in ask_installs", installs, Request{Action: "shell", Detail: "fly deploy"}, Ask},
		{"other commands run in ask_installs", installs, Request{Action: "shell", Detail: "ls -la"}, Allow},
		{"every step asks in ask_every", every, Request{Action: "shell", Detail: "ls"}, Ask},
		{"a file write asks in ask_every", every, Request{Action: "file_write", Detail: "a"}, Ask},
		{"reading still runs in ask_every", every, Request{Action: "file_read", Detail: "a"}, Allow},
		{"a connection is never a card", every, Request{Action: "network", Host: "example.com"}, Allow},
		{"auto just runs", Defaults(), Request{Action: "shell", Detail: "npm install"}, Allow},
	}
	for _, c := range cases {
		if got := Decide(c.rules, c.req); got.Effect != c.effect {
			t.Errorf("%s: Decide = %s, want %s", c.name, got.Effect, c.effect)
		}
	}
}

func TestForModeNetworkSettings(t *testing.T) {
	t.Parallel()
	open := ForMode("", Network{Blocked: []string{"*.evil.test"}})
	listed := ForMode("", Network{Blocked: []string{"*.evil.test"}, ListedOnly: true})
	cases := []struct {
		name   string
		rules  []Rule
		req    Request
		effect Effect
	}{
		{"a blocked host is refused", open, Request{Action: "network", Host: "a.evil.test"}, Deny},
		{"a listed host is reached with only listed hosts", listed, Request{Action: "network", Host: "api.github.com", EgressAllowlist: []string{"*.github.com"}}, Allow},
		{"an unlisted host is refused with only listed hosts", listed, Request{Action: "network", Host: "example.com", EgressAllowlist: []string{"*.github.com"}}, Deny},
		{"an unlisted host is reached otherwise", open, Request{Action: "network", Host: "example.com", EgressAllowlist: []string{"*.github.com"}}, Allow},
		{"a blocked host stays blocked even when listed", listed, Request{Action: "network", Host: "a.evil.test", EgressAllowlist: []string{"a.evil.test"}}, Deny},
	}
	for _, c := range cases {
		if got := Decide(c.rules, c.req); got.Effect != c.effect {
			t.Errorf("%s: Decide = %s, want %s", c.name, got.Effect, c.effect)
		}
	}
	if len(MetadataHosts) != 4 {
		t.Errorf("building the rules changed MetadataHosts: %v", MetadataHosts)
	}
}

func TestRuleFields(t *testing.T) {
	t.Parallel()
	base := Request{Project: "p1", Action: "shell", Detail: "make build", Harness: "codex", NowMs: 1000, Cwd: "/w/t1", Worktree: "/w/t1"}
	with := func(edit func(*Request)) Request {
		q := base
		edit(&q)
		return q
	}
	cases := []struct {
		name string
		rule Rule
		req  Request
		want bool
	}{
		{"empty rule matches anything", Rule{}, base, true},
		{"project scope", Rule{Project: "p1"}, base, true},
		{"another project", Rule{Project: "p2"}, base, false},
		{"not yet expired", Rule{ExpiresMs: 1001}, base, true},
		{"expired at its time", Rule{ExpiresMs: 1000}, base, false},
		{"expiry is skipped without a clock", Rule{ExpiresMs: 1}, with(func(q *Request) { q.NowMs = 0 }), true},
		{"harness scope", Rule{Harness: []string{"codex"}}, base, true},
		{"another harness", Rule{Harness: []string{"claude-code"}}, base, false},
		{"action", Rule{Action: []string{"shell"}}, base, true},
		{"another action", Rule{Action: []string{"push"}}, base, false},
		{"an action family", Rule{Action: []string{"cu_action"}}, with(func(q *Request) { q.Action = "cu_action:send" }), true},
		{"an exact sub-action", Rule{Action: []string{"cu_action:send"}}, with(func(q *Request) { q.Action = "cu_action:send" }), true},
		{"a different sub-action", Rule{Action: []string{"cu_action:send"}}, with(func(q *Request) { q.Action = "cu_action:click" }), false},
		{"a family is not a prefix of another name", Rule{Action: []string{"cu"}}, with(func(q *Request) { q.Action = "cu_action:send" }), false},
		{"cmd glob", Rule{Cmd: "npm *|make *"}, base, true},
		{"cmd exact needs the whole command", Rule{Cmd: "make"}, base, false},
		{"cmd with empty alternatives only", Rule{Cmd: " | "}, base, false},
		{"except removes a match", Rule{Cmd: "make *", Except: "*build*"}, base, false},
		{"except that does not apply", Rule{Cmd: "make *", Except: "*deploy*"}, base, true},
		{"write only on a read", Rule{WriteOnly: true}, base, false},
		{"write only on a write", Rule{WriteOnly: true}, with(func(q *Request) { q.Write = true }), true},
		{"read only on a write", Rule{ReadOnly: true}, with(func(q *Request) { q.Write = true }), false},
		{"read only on a read", Rule{ReadOnly: true}, base, true},
		{"after the first approval", Rule{After: "first_approval_per_thread"}, with(func(q *Request) { q.ApprovedInThread = true }), true},
		{"before the first approval", Rule{After: "first_approval_per_thread"}, base, false},
		{"publishes on a plain command", Rule{Publishes: true}, base, false},
		{"host glob", Rule{Host: []string{"*.example.com"}}, with(func(q *Request) { q.Host = "api.example.com" }), true},
		{"another host", Rule{Host: []string{"*.example.com"}}, with(func(q *Request) { q.Host = "example.org" }), false},
		{"host in the grant's allowlist", Rule{Host: []string{"@egress-allowlist"}}, with(func(q *Request) { q.Host = "a.test"; q.EgressAllowlist = []string{"*.test"} }), true},
		{"host outside the grant's allowlist", Rule{Host: []string{"@egress-allowlist"}}, with(func(q *Request) { q.Host = "a.com"; q.EgressAllowlist = []string{"*.test"} }), false},
		{"a malformed host pattern matches nothing", Rule{Host: []string{"[a"}}, with(func(q *Request) { q.Host = "[a" }), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.rule.Effect = Deny
			got := Decide([]Rule{c.rule}, c.req).Effect == Deny
			if got != c.want {
				t.Fatalf("rule %+v on %+v: matched = %v, want %v", c.rule, c.req, got, c.want)
			}
		})
	}
}

func TestInWorktreeRule(t *testing.T) {
	t.Parallel()
	rule := []Rule{{Effect: Deny, InWorktree: true}}
	cases := []struct {
		name string
		req  Request
		want bool
	}{
		{"a command in the worktree", Request{Action: "shell", Detail: "ls", Cwd: "/w/t1", Worktree: "/w/t1"}, true},
		{"a command in a folder below it", Request{Action: "shell", Detail: "ls", Cwd: "/w/t1/src", Worktree: "/w/t1/"}, true},
		{"a command in a sibling with the same prefix", Request{Action: "shell", Detail: "ls", Cwd: "/w/t10", Worktree: "/w/t1"}, false},
		{"a command that climbs out", Request{Action: "shell", Detail: "cat ../secret", Cwd: "/w/t1", Worktree: "/w/t1"}, false},
		{"a command with sudo", Request{Action: "shell", Detail: "sudo ls", Cwd: "/w/t1", Worktree: "/w/t1"}, false},
		{"no worktree known", Request{Action: "shell", Detail: "ls", Cwd: "/w/t1"}, false},
		{"a relative file inside", Request{Action: "file_write", Detail: "src/a.go", Cwd: "/w/t1", Worktree: "/w/t1"}, true},
		{"a relative file that climbs out", Request{Action: "file_write", Detail: "../../etc/passwd", Cwd: "/w/t1", Worktree: "/w/t1"}, false},
		{"an absolute file inside", Request{Action: "file_read", Detail: "/w/t1/a.go", Cwd: "/elsewhere", Worktree: "/w/t1"}, true},
		{"an absolute file outside", Request{Action: "file_write", Detail: "/etc/passwd", Cwd: "/w/t1", Worktree: "/w/t1"}, false},
		{"an absolute file that climbs out", Request{Action: "file_write", Detail: "/w/t1/../t2/a", Cwd: "/w/t1", Worktree: "/w/t1"}, false},
		{"the run's copy of the project files counts", Request{Action: "file_write", Detail: "/files/r1/notes.md", Cwd: "/w/t1", Worktree: "/w/t1", Files: "/files/r1"}, true},
	}
	for _, c := range cases {
		if got := Decide(rule, c.req).Effect == Deny; got != c.want {
			t.Errorf("%s: inside = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPublishes(t *testing.T) {
	t.Parallel()
	yes := []string{
		"npm publish", "pnpm publish --access public", "yarn publish", "cargo publish", "twine upload dist/*",
		"docker push acme/web", "podman push acme/web", "gem push a.gem", "gh release create v1", "uv publish",
		"poetry publish", "flit publish", "dotnet nuget push a.nupkg", "gh pr merge 12",
		"git push origin main", "git push origin master", "git push -u origin main", "git push origin HEAD:main",
		"git push origin +feature:refs/heads/main", "git push origin feature main",
		"make build && npm publish", "cd web; npm publish", "echo hi | npm publish", "ls\nnpm publish",
		"NPM_TOKEN=x CI=1 npm publish",
	}
	no := []string{
		"", "npm", "npm install", "git push", "git push origin", "git push origin feature", "git push origin main:feature",
		"gh pr create", "gh pr", "git status", "echo npm publish", "git commit -m main", "TOKEN=x", "publish npm",
		"git push --force", "git push origin maintenance",
	}
	for _, cmd := range yes {
		if !Publishes(cmd) {
			t.Errorf("Publishes(%q) = false, want true", cmd)
		}
	}
	for _, cmd := range no {
		if Publishes(cmd) {
			t.Errorf("Publishes(%q) = true, want false", cmd)
		}
	}
	if Publishes(strings.Repeat("a=b ", 100000)) {
		t.Error("a very long line of assignments publishes")
	}
}

func TestAPushToTheRepositorysOwnDefaultBranchAsks(t *testing.T) {
	t.Parallel()
	rules := ForMode("", Network{})
	cases := []struct {
		name     string
		detail   string
		defaults []string
		want     Effect
	}{
		{"trunk is the default", "git push origin trunk", []string{"trunk"}, Ask},
		{"a refspec onto the default", "git push origin HEAD:refs/heads/develop", []string{"develop"}, Ask},
		{"main still asks beside another default", "git push origin main", []string{"trunk"}, Ask},
		{"trunk is free when it is not the default", "git push origin trunk", nil, Allow},
		{"a feature branch is free", "git push origin feature", []string{"trunk"}, Allow},
		{"a branch that only starts with the default's name is free", "git push origin trunk-fix", []string{"trunk"}, Allow},
	}
	for _, c := range cases {
		req := Request{Action: "shell", Detail: c.detail, DefaultBranches: c.defaults}
		if got := Decide(rules, req).Effect; got != c.want {
			t.Errorf("%s: %q = %v, want %v", c.name, c.detail, got, c.want)
		}
	}
}

func TestPattern(t *testing.T) {
	t.Parallel()
	cases := []struct {
		req  Request
		want string
	}{
		{Request{Action: "shell", Detail: "npm install left-pad"}, "shell|npm install*"},
		{Request{Action: "shell", Detail: "  ls -la /tmp "}, "shell|ls*"},
		{Request{Action: "shell", Detail: "make"}, "shell|make*"},
		{Request{Action: "shell", Detail: ""}, "shell|"},
		{Request{Action: "file_write", Detail: " src/a.go "}, "file_write|src/a.go"},
		{Request{Action: "network", Detail: "example.com"}, "network|example.com"},
	}
	for _, c := range cases {
		if got := Pattern(c.req); got != c.want {
			t.Errorf("Pattern(%+v) = %q, want %q", c.req, got, c.want)
		}
	}
}

func TestASavedPatternMatchesTheRequestsItCollapses(t *testing.T) {
	t.Parallel()
	q := Request{Action: "shell", Detail: "npm install left-pad"}
	_, glob, _ := strings.Cut(Pattern(q), "|")
	saved := []Rule{{Effect: Deny, Action: []string{"shell"}, Cmd: glob}}
	if Decide(saved, Request{Action: "shell", Detail: "npm install zod"}).Effect != Deny {
		t.Error("the saved pattern does not match another install")
	}
	if Decide(saved, Request{Action: "shell", Detail: "npm publish"}).Effect == Deny {
		t.Error("the saved pattern matches a different subcommand")
	}
}

func TestRuleJSONRoundTripsAndRefusesGarbage(t *testing.T) {
	t.Parallel()
	in := Rule{Effect: Allow, Action: []string{"shell"}, Cmd: "npm *", Project: "p1", ID: "r1", ExpiresMs: 5, Firm: true}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Rule
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.Effect != in.Effect || out.Cmd != in.Cmd || out.Project != in.Project || out.ID != in.ID || out.ExpiresMs != 5 || !out.Firm {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}
	if string(b) != `{"effect":"allow","action":["shell"],"cmd":"npm *","firm":true,"project":"p1","id":"r1","expiresMs":5}` {
		t.Errorf("wire form changed: %s", b)
	}
	for _, bad := range []string{`{"effect":`, `{"action":"shell"}`, `[]`, `{"expiresMs":"soon"}`} {
		if err := json.Unmarshal([]byte(bad), &out); err == nil {
			t.Errorf("Unmarshal(%s) succeeded", bad)
		}
	}
}
