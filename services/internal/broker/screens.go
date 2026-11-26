package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/policy"
	"example.com/app/services/internal/broker/store"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// ---------- agents ----------

// knownHarnesses are the harnesses an agent can be.
var knownHarnesses = []string{"claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"}

func (s *Server) agents(ctx context.Context) []*pb.Agent {
	var raw []json.RawMessage
	if b, err := s.q.GetSetting(ctx, "agents"); err == nil {
		_ = json.Unmarshal(b, &raw)
	}
	out := make([]*pb.Agent, 0, len(raw))
	for _, r := range raw {
		a := &pb.Agent{}
		if jsonIn.Unmarshal(r, a) == nil {
			out = append(out, a)
		}
	}
	return out
}

func (s *Server) putAgents(ctx context.Context, as []*pb.Agent) error {
	raw := make([]json.RawMessage, 0, len(as))
	for _, a := range as {
		b, err := jsonOut.Marshal(a)
		if err != nil {
			return err
		}
		raw = append(raw, b)
	}
	b, _ := json.Marshal(raw)
	return s.q.PutSetting(ctx, store.PutSettingParams{Key: "agents", Value: b})
}

func (s *Server) setAgent(ctx context.Context, who auth.Identity, a *pb.Agent) (*pb.Agent, error) {
	if a == nil || !slices.Contains(knownHarnesses, a.Harness) {
		return nil, bad("pick a harness")
	}
	if a.MaxParallel <= 0 {
		a.MaxParallel = 2
	}
	if a.Login == "" {
		a.Login = "subscription"
	}
	as := s.agents(ctx)
	if a.Id == "" {
		a.Id = ids.New("ag")
		as = append(as, a)
	} else {
		i := slices.IndexFunc(as, func(x *pb.Agent) bool { return x.Id == a.Id })
		if i < 0 {
			return nil, wire.Errf("not_found", "no such agent")
		}
		as[i] = a
	}
	if err := s.putAgents(ctx, as); err != nil {
		return nil, err
	}
	s.audit(ctx, who.UserID, "agent.set", map[string]string{"id": a.Id, "harness": a.Harness})
	go s.replacePaused(context.WithoutCancel(ctx))
	return a, nil
}

func (s *Server) deleteAgent(ctx context.Context, who auth.Identity, id string) error {
	as := s.agents(ctx)
	n := slices.DeleteFunc(as, func(x *pb.Agent) bool { return x.Id == id })
	s.audit(ctx, who.UserID, "agent.delete", map[string]string{"id": id})
	return s.putAgents(ctx, n)
}

// agentFor returns the configured agent for a harness, if any.
func agentFor(as []*pb.Agent, harness string) *pb.Agent {
	for _, a := range as {
		if a.Harness == harness {
			return a
		}
	}
	return nil
}

// Command globs behind the agent toggles "Run tests and linters", "Edit files, open PRs", "Install packages".
const (
	testCmds    = "npm test*|npm run test*|npm run lint*|pnpm test*|pnpm run test*|pnpm lint*|pnpm run lint*|yarn test*|go test *|go vet *|golangci-lint *|cargo test*|cargo clippy*|cargo nextest*|pytest*|uv run pytest*|ruff *|make test*|make lint*|eslint *|biome *|tsc*|mise run *test*|mise run *lint*|mise run *check*"
	prCmds      = "git add *|git commit *|git checkout -b *|git switch -c *|gh pr create*|gh pr view*|git push -u origin *|git push origin *"
	packageCmds = "npm install*|npm i *|npm ci*|pnpm install*|pnpm add *|yarn add *|pip install *|uv add *|uv sync*|cargo add *|cargo fetch*|go get *|go mod download*|brew install *|apt-get install *|apt install *"
)

// agentRules turns each agent's dev toggles into allow rules scoped to its harness.
func agentRules(as []*pb.Agent) []policy.Rule {
	var out []policy.Rule
	for _, a := range as {
		h := []string{a.Harness}
		if a.AutoTests {
			out = append(out, policy.Rule{Effect: policy.Allow, Env: []string{"dev"}, Action: []string{"shell"}, Cmd: testCmds, Harness: h, Note: "agent: tests and linters"})
		}
		if a.AutoEdits {
			out = append(out,
				policy.Rule{Effect: policy.Allow, Env: []string{"dev"}, Action: []string{"file_write"}, Harness: h, Note: "agent: edit files"},
				policy.Rule{Effect: policy.Allow, Env: []string{"dev"}, Action: []string{"shell", "push"}, Cmd: prCmds, Harness: h, Note: "agent: open PRs"})
		}
		if a.AutoPackages {
			out = append(out, policy.Rule{Effect: policy.Allow, Env: []string{"dev"}, Action: []string{"shell"}, Cmd: packageCmds, Harness: h, Note: "agent: install packages"})
		}
	}
	return out
}

// ---------- standing rules ----------

func (s *Server) savedRules(ctx context.Context) []policy.Rule {
	var saved []policy.Rule
	if b, err := s.q.GetSetting(ctx, "policy.saved"); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	return saved
}

func (s *Server) ruleList(ctx context.Context) []*pb.RuleInfo {
	var out []*pb.RuleInfo
	now := time.Now().UnixMilli()
	for _, r := range s.savedRules(ctx) {
		if r.ExpiresMs > 0 && r.ExpiresMs <= now {
			continue
		}
		ri := &pb.RuleInfo{Id: r.ID, Pattern: r.Cmd, Project: r.Project, ExpiresMs: r.ExpiresMs, CreatedBy: r.CreatedBy, CreatedMs: r.CreatedMs}
		if len(r.Action) > 0 {
			ri.Action = r.Action[0]
		}
		if len(r.Env) > 0 {
			ri.Env = r.Env[0]
		}
		if len(r.Harness) > 0 {
			ri.Harness = r.Harness[0]
		}
		out = append(out, ri)
	}
	return out
}

func (s *Server) deleteRule(ctx context.Context, who auth.Identity, id string) error {
	saved := s.savedRules(ctx)
	n := slices.DeleteFunc(saved, func(r policy.Rule) bool { return r.ID == id })
	if len(n) == len(saved) {
		return wire.Errf("not_found", "no such rule")
	}
	b, _ := json.Marshal(n)
	s.audit(ctx, who.UserID, "rule.delete", map[string]string{"id": id})
	return s.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: b})
}

// ---------- projects ----------

// repoList is every repository a paired machine reported.
func (s *Server) repoList(ctx context.Context) ([]string, error) {
	rows, err := s.q.ListMachines(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range rows {
		if m.Status != "approved" {
			continue
		}
		for _, r := range factsOf(m).Repos {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func (s *Server) createProject(ctx context.Context, who auth.Identity, p *pb.ProjectCreate) (*pb.Project, error) {
	f, err := projectFields(p.Name, p.Env, p.SessionVisibility, p.Icon, p.Color)
	if err != nil {
		return nil, err
	}
	pr, err := s.q.CreateProjectScoped(ctx, store.CreateProjectScopedParams{
		ID: ids.New("p"), Name: f.name, Instructions: p.Instructions, Repos: nonNil(p.Repos), Machines: nonNil(p.Machines), Env: f.env,
		SessionVisibility: f.vis, Icon: p.Icon, Color: p.Color,
	})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, who.UserID, "project.create", map[string]string{"id": pr.ID, "name": pr.Name})
	return projectPB(pr, 0), nil
}

// updateProject writes a project's settings from the project panel, with the same rules as a new project.
func (s *Server) updateProject(ctx context.Context, who auth.Identity, p *pb.ProjectUpdate) (*pb.Project, error) {
	if _, err := s.q.GetProject(ctx, p.Id); err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	f, err := projectFields(p.Name, p.Env, p.SessionVisibility, p.Icon, p.Color)
	if err != nil {
		return nil, err
	}
	pr, err := s.q.UpdateProject(ctx, store.UpdateProjectParams{
		ID: p.Id, Name: f.name, Instructions: p.Instructions, Repos: nonNil(p.Repos), Machines: nonNil(p.Machines), Env: f.env,
		SessionVisibility: f.vis, Icon: p.Icon, Color: p.Color,
	})
	if err != nil {
		return nil, err
	}
	s.audit(ctx, who.UserID, "project.update", map[string]string{"id": pr.ID, "name": pr.Name, "env": pr.Env})
	return projectPB(pr, 0), nil
}

type projectSettings struct{ name, env, vis string }

// projectFields checks a project's name, environment, thread visibility and appearance keys, filling the defaults.
func projectFields(name, env, vis, icon, color string) (projectSettings, error) {
	f := projectSettings{name: strings.TrimSpace(name), env: env, vis: vis}
	if f.name == "" {
		return f, bad("a project needs a name")
	}
	if f.env == "" {
		f.env = "dev"
	}
	if !slices.Contains([]string{"dev", "staging", "prod"}, f.env) {
		return f, bad("environment is dev, staging or prod")
	}
	if f.vis == "" {
		f.vis = "env"
	}
	if !slices.Contains([]string{"tree", "env", "project"}, f.vis) {
		return f, bad("session visibility is tree, env or project")
	}
	if icon != "" && !projectIcons[icon] {
		return f, bad("unknown project icon %s", icon)
	}
	if color != "" && !projectColors[color] {
		return f, bad("unknown project color %s", color)
	}
	return f, nil
}

func (s *Server) projectList(ctx context.Context) (*pb.Projects, error) {
	rows, err := s.q.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	open := map[string]int32{}
	if cs, err := s.q.CountOpenThreads(ctx); err == nil {
		for _, c := range cs {
			open[c.ProjectID] = c.Open
		}
	}
	active := map[string]int32{}
	if cs, err := s.q.CountActiveThreads(ctx); err == nil {
		for _, c := range cs {
			active[c.ProjectID] = c.Active
		}
	}
	out := &pb.Projects{}
	for _, r := range rows {
		p := projectPB(store.Project{ID: r.ID, Name: r.Name, Instructions: r.Instructions, CreatedAt: r.CreatedAt, Repos: r.Repos,
			Machines: r.Machines, Env: r.Env, SessionVisibility: r.SessionVisibility, Icon: r.Icon, Color: r.Color}, r.NeedsYou)
		p.OpenThreads = open[r.ID]
		p.ActiveThreads = active[r.ID]
		out.Projects = append(out.Projects, p)
	}
	return out, nil
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// ---------- credentials ----------

var credentialKinds = []string{"claude_token", "api_key", "env_var", "ssh_key", "login", "github_token", "secret"}

func (s *Server) setCredential(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error {
	if !slices.Contains(credentialKinds, c.Kind) {
		return bad("unknown credential kind")
	}
	name := strings.TrimSpace(c.Name)
	value := strings.TrimSpace(c.Value)
	switch c.Kind {
	case "claude_token":
		name, c.Provider, c.Env = "claude", "anthropic", ""
		if c.ExpiresMs == 0 {
			// setup-token lasts about a year.
			c.ExpiresMs = time.Now().AddDate(1, 0, 0).UnixMilli()
		}
	case "github_token":
		name, c.Provider, c.Env = "github", "github", ""
	case "api_key":
		if c.Provider == "" {
			c.Provider = providerFromName(name)
		}
		if name == "" {
			name = c.Provider
		}
		if name == "" {
			return bad("an API key needs a name")
		}
	default:
		if name == "" {
			return bad("a credential needs a name")
		}
	}
	if c.Env == "" && c.Kind != "claude_token" && c.Kind != "github_token" && c.Kind != "api_key" {
		c.Env = "dev"
	}
	if c.Env != "" && !slices.Contains([]string{"dev", "staging", "prod"}, c.Env) {
		return bad("environment is dev, staging or prod")
	}
	_, existsErr := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: c.Kind, Name: name, Env: c.Env})
	if value == "" && existsErr != nil {
		return bad("empty value")
	}
	hint := ""
	if value != "" {
		var exp time.Time
		if c.ExpiresMs > 0 {
			exp = time.UnixMilli(c.ExpiresMs)
		}
		if err := s.lease.Put(ctx, c.Kind, name, c.Env, c.Provider, value, exp); err != nil {
			return err
		}
		if len(value) >= 12 {
			hint = value[len(value)-4:]
		}
	}
	lease := c.LeaseS
	if lease <= 0 {
		lease = 3600
	}
	if err := s.q.SetCredentialScope(ctx, store.SetCredentialScopeParams{
		Kind: c.Kind, Name: name, Env: c.Env, Machines: nonNil(c.Machines), Agents: nonNil(c.Agents), LeaseS: lease, AskEachTime: c.AskEachTime, Hint: hint,
	}); err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "credential.set", map[string]string{"kind": c.Kind, "name": name, "env": c.Env})
	if c.Kind == "claude_token" && value != "" {
		s.stopClaudeSetup(ctx)
	}
	// New login: paused threads waiting on a login may fit now.
	go s.replacePaused(context.WithoutCancel(ctx))
	return nil
}

// providerFromName guesses a key's provider from a name like "openrouter/api-key".
func providerFromName(name string) string {
	n := strings.ToLower(name)
	for _, p := range []string{"anthropic", "openai", "google", "xai", "openrouter"} {
		if strings.Contains(n, p) {
			return p
		}
	}
	if i := strings.IndexAny(n, "/-_"); i > 0 {
		return n[:i]
	}
	return n
}

func (s *Server) credentialList(ctx context.Context) (*pb.Credentials, error) {
	rows, err := s.q.ListCredentialInfo(ctx)
	if err != nil {
		return nil, err
	}
	leases, _ := s.q.ListLiveLeases(ctx)
	out := &pb.Credentials{}
	for _, r := range rows {
		ci := &pb.CredentialInfo{
			Kind: r.Kind, Name: r.Name, Env: r.Env, Provider: r.Provider, ExpiresMs: ms(r.ExpiresAt), UpdatedMs: ms(r.UpdatedAt),
			Machines: r.Machines, Agents: r.Agents, LeaseS: r.LeaseS, AskEachTime: r.AskEachTime, Hint: r.Hint,
		}
		for _, l := range leases {
			if l.Kind == r.Kind && l.Name == r.Name && l.Env == r.Env {
				ci.Leases = append(ci.Leases, &pb.LeaseInfo{Run: l.RunID, MachineName: l.MachineName, Harness: l.Harness, ThreadTitle: l.ThreadTitle, IssuedMs: ms(l.IssuedAt), ExpiresMs: ms(l.ExpiresAt)})
			}
		}
		out.Credentials = append(out.Credentials, ci)
	}
	return out, nil
}

// revokeCredential ends every live lease: running harnesses holding it are cancelled and re-placed with a fresh lease.
func (s *Server) revokeCredential(ctx context.Context, who auth.Identity, c *pb.CredentialRevoke) error {
	runs, err := s.q.RevokeLeases(ctx, store.RevokeLeasesParams{Kind: c.Kind, Name: c.Name, Env: c.Env})
	if err != nil {
		return err
	}
	for _, run := range runs {
		if r, err := s.q.GetRun(ctx, run); err == nil && slices.Contains([]string{"starting", "running"}, r.State) {
			if d := s.daemonFor(text(r.MachineID)); d != nil {
				// When it stops, the thread goes on in a new run that leases again.
				s.mu.Lock()
				s.release[run] = true
				s.mu.Unlock()
				_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: run, Reason: "credential revoked"}}})
			}
		}
	}
	if c.Delete {
		if err := s.q.DeleteCredential(ctx, store.DeleteCredentialParams{Kind: c.Kind, Name: c.Name, Env: c.Env}); err != nil {
			return err
		}
	}
	s.audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": c.Kind, "name": c.Name, "env": c.Env, "delete": boolWord(c.Delete)})
	return nil
}

func boolWord(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// recordLease notes a credential handed to a run, for Credentials › Leases now.
func (s *Server) recordLease(ctx context.Context, kind, name, env string, r store.Run, exp time.Time) {
	if name == "" {
		return
	}
	_ = s.q.AddLease(ctx, store.AddLeaseParams{
		ID: ids.New("ls"), Kind: kind, Name: name, Env: env, RunID: r.ID, MachineID: r.MachineID, Harness: r.Harness, ExpiresAt: tsz(exp),
	})
}

// ---------- library ----------

func (s *Server) outputList(ctx context.Context, project string) (*pb.Outputs, error) {
	rows, err := s.q.ListProjectOutputs(ctx, project)
	if err != nil {
		return nil, err
	}
	out := &pb.Outputs{}
	seen := map[string]bool{}
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if jsonIn.Unmarshal(r.Body, ev) != nil || ev.GetOutputAdded().GetOutput() == nil {
			continue
		}
		o := ev.GetOutputAdded().GetOutput()
		if seen[o.Id] {
			continue
		}
		seen[o.Id] = true
		out.Outputs = append(out.Outputs, &pb.OutputItem{Output: o, Thread: r.ThreadID, ThreadTitle: r.ThreadTitle, CreatedMs: ms(r.Ts)})
	}
	return out, nil
}

// ---------- machines ----------

// scopeMachine sets a machine's environment and allowed agents (from Add a Machine or the machine's page).
func (s *Server) scopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	if env == "" {
		env = m.Env
	}
	if !slices.Contains([]string{"dev", "staging", "prod"}, env) {
		return bad("environment is dev, staging or prod")
	}
	allowed := m.Allowed
	if harnesses != nil {
		allowed = harnesses
	}
	if hostScripts != nil {
		f := factsOf(m)
		f.HostScripts = *hostScripts
		b, _ := json.Marshal(f)
		if _, err := s.pool.Exec(ctx, `UPDATE machines SET facts = $2 WHERE id = $1`, id, b); err != nil {
			return err
		}
		s.audit(ctx, who.UserID, "machine.host_scripts", map[string]any{"machine": id, "on": *hostScripts})
	}
	m, err = s.q.SetMachineScope(ctx, store.SetMachineScopeParams{ID: id, Env: env, Allowed: nonNil(allowed)})
	if err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "machine.scope", map[string]string{"machine": id, "env": env, "agents": strings.Join(allowed, ",")})
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.machineView(ctx, m)}}})
	go s.replacePaused(context.WithoutCancel(ctx))
	return nil
}

// usableHarnesses is what placement may start on a machine: what it has, narrowed by what you allowed there and by
// each agent's "Runs on" list.
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	var out []string
	for _, h := range has {
		// Scripts are the daemon's own runner, not an agent you switch on.
		if h == "script" {
			out = append(out, h)
			continue
		}
		if len(m.Allowed) > 0 && !slices.Contains(m.Allowed, h) {
			continue
		}
		if a := agentFor(as, h); a != nil && len(a.Machines) > 0 && !slices.Contains(a.Machines, m.Name) {
			continue
		}
		out = append(out, h)
	}
	return out
}

// leaseSecrets adds the thread's named secrets to a run's env, within each credential's scope (environment,
// computers, agents). Each one handed out is recorded as a lease that Revoke All Leases can end.
func (s *Server) leaseSecrets(ctx context.Context, d *daemonSess, r store.Run, t store.Thread, env map[string]string) {
	needs := needsFromJSON(t.Needs)
	if len(needs.Secrets) == 0 {
		return
	}
	// Credentials are per environment: the computer's environment picks which ones apply.
	m, err := s.q.GetMachine(ctx, d.id)
	if err != nil {
		return
	}
	creds, err := s.q.ListCredentialsForEnv(ctx, m.Env)
	if err != nil {
		return
	}
	for _, name := range needs.Secrets {
		for _, c := range creds {
			if c.Name != name {
				continue
			}
			if len(c.Machines) > 0 && !slices.Contains(c.Machines, d.name) {
				continue
			}
			if len(c.Agents) > 0 && !slices.Contains(c.Agents, r.Harness) {
				continue
			}
			if c.AskEachTime && !s.askForSecret(ctx, d, m, r, t, c.Name, c.LeaseS) {
				continue
			}
			v, err := s.lease.Named(ctx, c.Kind, c.Name, c.Env)
			if err != nil {
				continue
			}
			env[envName(c.Name)] = v
			s.recordLease(ctx, c.Kind, c.Name, c.Env, r, time.Now().Add(time.Duration(c.LeaseS)*time.Second))
			break
		}
	}
}

// envName turns "openrouter/api-key" into OPENROUTER_API_KEY.
func envName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(name) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

// askForSecret puts a credential marked Ask each time in the Inbox and waits for your answer.
func (s *Server) askForSecret(ctx context.Context, d *daemonSess, m store.Machine, r store.Run, t store.Thread, name string, leaseS int32) bool {
	if leaseS <= 0 {
		leaseS = 3600
	}
	ap := &pb.Approval{
		Project: t.ProjectID, Thread: t.ID, ThreadTitle: t.Title, Machine: d.id, Env: m.Env, Harness: r.Harness,
		Action: "secret", Detail: name, Risk: "medium",
		Why: fmt.Sprintf("Hands this credential to the agent for %s", leaseWords(leaseS)),
	}
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		ap.ProjectName = pr.Name
	}
	dec, err := s.waitInInbox(ctx, r.ID, t, ap, "secret|"+m.Env+"|"+name+"|"+r.ID)
	return err == nil && dec.GetDecision() == "allow"
}

func leaseWords(sec int32) string {
	switch {
	case sec%86400 == 0:
		return plural(int(sec/86400), "day")
	case sec%3600 == 0:
		return plural(int(sec/3600), "hour")
	default:
		return plural(int((sec+59)/60), "minute")
	}
}

func plural(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return fmt.Sprintf("%d %ss", n, w)
}
