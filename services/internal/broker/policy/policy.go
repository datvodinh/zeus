// Package policy decides allow, deny or ask for a normalized request. Pure, no I/O.
// Order: deny rules, then allow rules, then ask rules, then the default (ask). "Always allow" adds an allow rule.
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
	Env    []string `json:"env,omitempty"`
	Action []string `json:"action,omitempty"`
	// Glob patterns over the command or path, "|" separated.
	Cmd string `json:"cmd,omitempty"`
	// Glob patterns the rule never matches.
	Except string `json:"except,omitempty"`
	// Only inside the run's own worktree.
	InWorktree bool `json:"inWorktree,omitempty"`
	// Hosts for network rules; "@egress-allowlist" means the grant's allowlist.
	Host []string `json:"host,omitempty"`
	// Capability rules: only read-only commands.
	ReadOnly bool `json:"readOnly,omitempty"`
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
	Env      string
	Action   string
	Detail   string
	Cwd      string
	Worktree string
	Host     string
	Write    bool
	// You approved the same pattern earlier in this thread.
	ApprovedInThread bool
	// Hosts the run's grant allows.
	EgressAllowlist []string
	Harness         string
	// Now in unix ms, for rule expiry (0 skips the check).
	NowMs int64
}

// Result of a decision.
type Result struct {
	Effect Effect
	Rule   *Rule
	// Risk for the Inbox card: low | medium | high.
	Risk string
}

// Defaults are the starting rules from the architecture, with each environment's default mode.
func Defaults() []Rule { return ForModes(nil) }

// DefaultModes: what each environment asks for when Settings has not changed it.
var DefaultModes = map[string]string{"dev": "ask_risky", "staging": "ask_installs", "prod": "ask_every"}

// InstallsAndDeploys are the commands "Ask for installs and deploys" keeps asking for.
const InstallsAndDeploys = "npm install*|npm i *|npm ci*|pnpm install*|pnpm add *|yarn add *|yarn install*|pip install *|uv add *|uv sync*|cargo add *|cargo install *|go get *|go install *|brew install *|apt-get install *|apt install *|sudo *|" +
	"*deploy*|kubectl apply*|kubectl rollout*|helm install*|helm upgrade*|terraform apply*|docker push*|npm publish*|vercel *|wrangler *|fly *|mise run *deploy*"

// ForModes builds the rules for Settings › Defaults by environment:
// ask_risky allows work inside the thread's folder, ask_installs does too but asks for installs and deploys,
// ask_every asks for every step. Production always asks for every step.
func ForModes(modes map[string]string) []Rule {
	mode := func(env string) string {
		if env == "prod" {
			return "ask_every"
		}
		if m := modes[env]; m != "" {
			return m
		}
		return DefaultModes[env]
	}
	rules := []Rule{
		{Effect: Deny, Action: []string{"shell"}, Cmd: "rm -rf /|rm -rf /*|rm -rf ~*|git push --force*|git push -f*|mkfs*|dd if=*of=/dev/*", AlwaysBlocked: true, Note: "destructive"},
	}
	for _, env := range []string{"dev", "staging"} {
		switch mode(env) {
		case "ask_risky":
			rules = append(rules, Rule{Effect: Allow, Env: []string{env}, Action: []string{"shell", "file_write", "file_read"}, InWorktree: true, Note: env + ": ask for risky steps"})
		case "ask_installs":
			rules = append(rules, Rule{Effect: Allow, Env: []string{env}, Action: []string{"shell", "file_write", "file_read"}, InWorktree: true, Except: InstallsAndDeploys, Note: env + ": ask for installs and deploys"})
		}
	}
	rules = append(rules,
		Rule{Effect: Allow, Action: []string{"file_read", "search"}},
		Rule{Effect: Allow, Action: []string{"network"}, Host: []string{"@egress-allowlist"}},
		Rule{Effect: Allow, Action: []string{"capability"}, Env: []string{"prod"}, ReadOnly: true, After: "first_approval_per_thread"},
	)
	if mode("dev") != "ask_every" {
		rules = append(rules, Rule{Effect: Allow, Env: []string{"dev"}, Action: []string{"cu_action"}})
	}
	return append(rules,
		Rule{Effect: Ask, Env: []string{"prod"}},
		Rule{Effect: Ask, Action: []string{"push", "spend", "cu_action:send", "cu_action:buy", "cu_action:delete", "schedule", "login"}},
	)
}

// Decide applies the rules. Saved rules (always-allow) are checked with the allow rules.
func Decide(rules []Rule, req Request) Result {
	for _, eff := range []Effect{Deny, Allow, Ask} {
		for i := range rules {
			r := &rules[i]
			if r.Effect == eff && matches(r, req) {
				return Result{Effect: eff, Rule: r, Risk: risk(req, eff)}
			}
		}
	}
	return Result{Effect: Ask, Risk: risk(req, Ask)}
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
	if len(r.Env) > 0 && !slices.Contains(r.Env, q.Env) {
		return false
	}
	if len(r.Action) > 0 && !slices.ContainsFunc(r.Action, func(a string) bool { return actionMatch(a, q.Action, r.Effect != Allow) }) {
		return false
	}
	if r.Cmd != "" && !globAny(r.Cmd, q.Detail) {
		return false
	}
	if r.Except != "" && globAny(r.Except, q.Detail) {
		return false
	}
	if r.InWorktree && !inside(q.Worktree, q.Cwd, q.Detail, q.Action) {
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

// actionMatch: "cu_action:send" matches action "cu_action:send"; "cu_action" in an ask or deny rule matches every
// cu_action, but an allow rule never covers the classes (send, buy, delete), which always ask.
func actionMatch(rule, action string, classes bool) bool {
	if rule == action {
		return true
	}
	return classes && !strings.Contains(rule, ":") && strings.HasPrefix(action, rule+":")
}

func globAny(patterns, s string) bool {
	s = strings.TrimSpace(s)
	for _, p := range strings.Split(patterns, "|") {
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
	case e == Deny || q.Env == "prod" || q.Action == "push" || q.Action == "spend" || strings.HasPrefix(q.Action, "cu_action:"):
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
	return q.Env + "|" + q.Action + "|" + d
}
