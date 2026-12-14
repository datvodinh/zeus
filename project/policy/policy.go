// Package policy decides allow, deny or ask for a normalized request. Pure, no I/O.
// Order: deny rules, then firm asks (the short list that confirms even over an allow rule), then allow rules,
// then ask rules, then the default (allow). Agents work on their own; only the short list reaches you.
package policy

import (
	"path"
	"slices"
	"strings"
)

// Effect of a rule.
type Effect string

// Effects.
const (
	Allow Effect = "allow"
	Deny  Effect = "deny"
	Ask   Effect = "ask"
)

// Rule matches requests. Empty fields match anything.
type Rule struct {
	Effect Effect   `json:"effect"`
	Action []string `json:"action,omitempty"`
	// Glob patterns over the command or path, "|" separated.
	Cmd string `json:"cmd,omitempty"`
	// Glob patterns the rule never matches.
	Except string `json:"except,omitempty"`
	// Only inside the run's own worktree.
	InWorktree bool `json:"inWorktree,omitempty"`
	// Hosts for network rules; "@egress-allowlist" means the grant's allowlist.
	Host []string `json:"host,omitempty"`
	// Network rules: only hosts outside the grant's allowlist.
	Unlisted bool `json:"unlisted,omitempty"`
	// Only commands that publish: a package registry, or a push to a repository's default branch.
	Publishes bool `json:"publishes,omitempty"`
	// Asks even when an allow rule matches.
	Firm bool `json:"firm,omitempty"`
	// Capability rules: only read-only commands.
	ReadOnly bool `json:"readOnly,omitempty"`
	// Only writes (capability writes).
	WriteOnly bool `json:"writeOnly,omitempty"`
	// After "first_approval_per_thread": allow once you approved the same pattern in this thread.
	After string `json:"after,omitempty"`
	// Project scope for saved "always allow" rules.
	Project string `json:"project,omitempty"`
	// Blocked even when approved (shown as such in the Inbox).
	AlwaysBlocked bool   `json:"alwaysBlocked,omitempty"`
	Note          string `json:"note,omitempty"`
	// Saved rules: id, agent (harness) scope and expiry (unix ms, 0 = never).
	ID        string   `json:"id,omitempty"`
	Harness   []string `json:"harness,omitempty"`
	ExpiresMs int64    `json:"expiresMs,omitempty"`
	CreatedBy string   `json:"createdBy,omitempty"`
	CreatedMs int64    `json:"createdMs,omitempty"`
}

// Request is one normalized permission request.
type Request struct {
	Project  string
	Action   string
	Detail   string
	Cwd      string
	Worktree string
	// Files is the run's copy of the project's files, which counts as the thread's folder too.
	Files string
	Host  string
	Write bool
	// You approved the same pattern earlier in this thread.
	ApprovedInThread bool
	// Hosts the run's grant allows.
	EgressAllowlist []string
	Harness         string
	// Now in unix ms, for rule expiry (0 skips the check).
	NowMs int64
	// DefaultBranches are the project's repository's default branch, beside main and master, which always count.
	DefaultBranches []string
}

// Result of a decision.
type Result struct {
	Effect Effect
	Rule   *Rule
	// Risk for the card: low | medium | high.
	Risk string
}

// Network settings: hosts no run reaches, and whether runs reach only listed hosts.
type Network struct {
	Blocked    []string
	ListedOnly bool
}

// SavedByPerson says a schedule was saved by someone in an app, not by the coordinator or from the repository's
// file: only then do the connections it names reach its runs (D17).
func SavedByPerson(by string) bool { return by != "coordinator" && by != "repository" && by != "" }

// Defaults are the starting rules, in the default mode.
func Defaults() []Rule { return ForMode("", Network{}) }

// Mode is what agents ask before: auto (they work on their own, the default), ask_installs or ask_every.
// Anything else, the retired ask_risky included, is auto.
func Mode(mode string) string {
	switch mode {
	case "ask_installs", "ask_every":
		return mode
	}
	return "auto"
}

// Installs are the commands "Ask for installs and deploys" asks for, with Deploys.
const Installs = "npm install*|npm i *|npm ci*|pnpm install*|pnpm add *|yarn add *|yarn install*|pip install *|uv add *|uv sync*|cargo add *|cargo install *|go get *|go install *|brew install *|apt-get install *|apt install *|sudo *"

// Deploys are the commands that change what runs; "Ask for installs and deploys" asks for them.
const Deploys = "*deploy*|kubectl apply*|kubectl rollout*|kubectl delete*|helm install*|helm upgrade*|helm uninstall*|terraform apply*|terraform destroy*|vercel *|wrangler *|fly *|flyctl *|mise run *deploy*"

// ComputerClasses are the computer actions that send, buy or delete: on the short list in every mode.
var ComputerClasses = []string{"cu_action:send", "cu_action:buy", "cu_action:delete"}

// MetadataHosts are cloud metadata and link-local addresses, which no run reaches.
var MetadataHosts = []string{"169.254.*", "fd00:ec2::254", "metadata.google.internal", "metadata.goog"}

// ForMode builds the rules for Settings: always-blocked commands and hosts, the short list that still confirms
// (capability writes, publishing, pushing to a default branch, a computer action that sends, buys or deletes), and
// the mode.
func ForMode(mode string, net Network) []Rule {
	rules := []Rule{
		{Effect: Deny, Action: []string{"shell", "push"}, Cmd: "rm -rf /|rm -rf /*|rm -rf ~*|git push --force*|git push -f*|mkfs*|dd if=*of=/dev/*", AlwaysBlocked: true, Note: "destructive"},
		{Effect: Deny, Action: []string{"network"}, Host: append(slices.Clone(MetadataHosts), net.Blocked...), AlwaysBlocked: true, Note: "blocked host"},
	}
	if net.ListedOnly {
		rules = append(rules, Rule{Effect: Deny, Action: []string{"network"}, Unlisted: true, Note: "only listed hosts"})
	}
	rules = append(rules,
		Rule{Effect: Ask, Firm: true, Action: []string{"capability"}, WriteOnly: true, Note: "capability writes"},
		Rule{Effect: Ask, Firm: true, Action: []string{"shell", "push"}, Publishes: true, Note: "publishing"},
		Rule{Effect: Ask, Firm: true, Action: ComputerClasses, Note: "sends, buys or deletes on a screen"},
		Rule{Effect: Allow, Action: []string{"file_read", "search"}},
		// A connection's values reach a thread once a person allowed it there (Inbox), in every mode.
		Rule{Effect: Allow, Action: []string{"secret"}, After: "first_approval_per_thread"},
		// A connection is never a card: a host is reached or refused (the block list, "only listed hosts"), in
		// every mode, "ask every step" included.
		Rule{Effect: Allow, Action: []string{"network"}},
		Rule{Effect: Ask, Action: []string{"secret"}, Note: "a connection, once per thread"},
	)
	switch Mode(mode) {
	case "ask_installs":
		rules = append(rules, Rule{Effect: Ask, Action: []string{"shell"}, Cmd: Installs + "|" + Deploys, Note: "ask for installs and deploys"})
	case "ask_every":
		rules = append(rules, Rule{Effect: Ask, Note: "ask every step"})
	}
	return rules
}

// Decide applies the rules. Saved rules (always-allow) are checked with the allow rules.
func Decide(rules []Rule, req Request) Result {
	pass := func(eff Effect, firm bool) *Rule {
		for i := range rules {
			r := &rules[i]
			if r.Effect == eff && (eff != Ask || r.Firm == firm) && matches(r, req) {
				return r
			}
		}
		return nil
	}
	if r := pass(Deny, false); r != nil {
		return Result{Effect: Deny, Rule: r, Risk: risk(req, Deny)}
	}
	if r := pass(Ask, true); r != nil {
		return Result{Effect: Ask, Rule: r, Risk: risk(req, Ask)}
	}
	if r := pass(Allow, false); r != nil {
		return Result{Effect: Allow, Rule: r, Risk: risk(req, Allow)}
	}
	if r := pass(Ask, false); r != nil {
		return Result{Effect: Ask, Rule: r, Risk: risk(req, Ask)}
	}
	return Result{Effect: Allow, Risk: risk(req, Allow)}
}

// Publishes says whether a command publishes: a package registry, a release, merging a pull request, or a git push
// to main, master or one of defaults. Pushing any other branch, and opening a pull request, does not.
func Publishes(cmd string, defaults ...string) bool {
	for _, seg := range strings.FieldsFunc(cmd, func(r rune) bool { return r == ';' || r == '&' || r == '|' || r == '\n' }) {
		f := strings.Fields(seg)
		for len(f) > 0 && strings.Contains(f[0], "=") {
			f = f[1:]
		}
		if len(f) < 2 {
			continue
		}
		two := f[0] + " " + f[1]
		switch two {
		case "npm publish", "pnpm publish", "yarn publish", "cargo publish", "twine upload", "docker push", "podman push", "gem push", "gh release":
			return true
		case "uv publish", "poetry publish", "flit publish", "dotnet nuget":
			return true
		case "gh pr":
			if len(f) > 2 && f[2] == "merge" {
				return true
			}
		case "git push":
			if pushesDefault(f[2:], defaults) {
				return true
			}
		}
	}
	return false
}

func pushesDefault(args, defaults []string) bool {
	var pos []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
		}
	}
	if len(pos) < 2 {
		return false
	}
	for _, ref := range pos[1:] {
		dst := ref
		if _, after, ok := strings.Cut(ref, ":"); ok {
			dst = after
		}
		dst = strings.TrimPrefix(strings.TrimPrefix(dst, "+"), "refs/heads/")
		if dst == "main" || dst == "master" || slices.Contains(defaults, dst) {
			return true
		}
	}
	return false
}

func matches(r *Rule, q Request) bool {
	if r.Project != "" && r.Project != q.Project {
		return false
	}
	if r.ExpiresMs > 0 && q.NowMs > 0 && q.NowMs >= r.ExpiresMs {
		return false
	}
	if len(r.Harness) > 0 && !slices.Contains(r.Harness, q.Harness) {
		return false
	}
	if len(r.Action) > 0 && !slices.ContainsFunc(r.Action, func(a string) bool { return actionMatch(a, q.Action) }) {
		return false
	}
	if r.Cmd != "" && !globAny(r.Cmd, q.Detail) {
		return false
	}
	if r.Except != "" && globAny(r.Except, q.Detail) {
		return false
	}
	if r.InWorktree && !inside(q.Worktree, q.Cwd, q.Detail, q.Action) && !inside(q.Files, q.Cwd, q.Detail, q.Action) {
		return false
	}
	if r.Unlisted && slices.ContainsFunc(q.EgressAllowlist, func(p string) bool { m, _ := path.Match(p, q.Host); return m }) {
		return false
	}
	if r.Publishes && !Publishes(q.Detail, q.DefaultBranches...) {
		return false
	}
	if r.WriteOnly && !q.Write {
		return false
	}
	if len(r.Host) > 0 {
		ok := false
		for _, h := range r.Host {
			if h == "@egress-allowlist" {
				ok = ok || slices.ContainsFunc(q.EgressAllowlist, func(p string) bool { m, _ := path.Match(p, q.Host); return m })
			} else if m, _ := path.Match(h, q.Host); m {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	if r.ReadOnly && q.Write {
		return false
	}
	if r.After == "first_approval_per_thread" && !q.ApprovedInThread {
		return false
	}
	return true
}

// actionMatch: "cu_action:send" matches action "cu_action:send"; "cu_action" matches every cu_action.
func actionMatch(rule, action string) bool {
	if rule == action {
		return true
	}
	return !strings.Contains(rule, ":") && strings.HasPrefix(action, rule+":")
}

func globAny(patterns, s string) bool {
	s = strings.TrimSpace(s)
	for p := range strings.SplitSeq(patterns, "|") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if globMatch(p, s) {
			return true
		}
	}
	return false
}

// globMatch is a shell-style match where * crosses slashes and spaces.
func globMatch(p, s string) bool {
	if !strings.Contains(p, "*") {
		return p == s
	}
	parts := strings.Split(p, "*")
	if !strings.HasPrefix(s, parts[0]) {
		return false
	}
	s = s[len(parts[0]):]
	for i := 1; i < len(parts); i++ {
		if i == len(parts)-1 {
			return strings.HasSuffix(s, parts[i])
		}
		j := strings.Index(s, parts[i])
		if j < 0 {
			return false
		}
		s = s[j+len(parts[i]):]
	}
	return true
}

func inside(worktree, cwd, detail, action string) bool {
	if worktree == "" {
		return false
	}
	wt := path.Clean(worktree)
	within := func(p string) bool {
		p = path.Clean(p)
		return p == wt || strings.HasPrefix(p, wt+"/")
	}
	if action == "file_write" || action == "file_read" {
		p := detail
		if !path.IsAbs(p) {
			p = path.Join(cwd, p)
		}
		return within(p)
	}
	return within(cwd) && !strings.Contains(detail, "..") && !strings.Contains(detail, "sudo ")
}

func risk(q Request, e Effect) string {
	switch {
	case e == Deny || q.Action == "push" || q.Action == "spend" || strings.HasPrefix(q.Action, "cu_action:"):
		return "high"
	case q.Action == "shell" || q.Action == "file_write" || q.Action == "network":
		return "medium"
	}
	return "low"
}

// Pattern is the key identical requests collapse on and "always allow" saves.
func Pattern(q Request) string {
	d := strings.TrimSpace(q.Detail)
	if q.Action == "shell" {
		if f := strings.Fields(d); len(f) > 0 {
			d = f[0] + "*"
			if len(f) > 1 && !strings.HasPrefix(f[1], "-") {
				d = f[0] + " " + f[1] + "*"
			}
		}
	}
	return q.Action + "|" + d
}
