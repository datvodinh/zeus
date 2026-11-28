package broker

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/common/wire"
)

// One sign-in per harness for every computer (contract section 17). Sign In runs the CLI's own sign-in on one
// connected computer; what the CLI produced comes back here and is sealed in the vault as the harness's Login.
// Runs anywhere then get its short-lived part (Codex) or the login file (Grok Build, OpenCode), and only the broker's
// copy renews (renew.go). Claude's setup-token is stored as before (claude_token), shown as the Claude Code Login.

// loginKind is the vault kind of a shared sign-in, named by its harness.
const loginKind = "agent_login"

// loginBlob is what is sealed for a shared sign-in: the CLI's login file and what was read from it.
type loginBlob struct {
	File      string `json:"file"`
	Account   string `json:"account,omitempty"`
	Plan      string `json:"plan,omitempty"`
	ExpiresMs int64  `json:"expires_ms,omitempty"`
	RenewedMs int64  `json:"renewed_ms,omitempty"`
	// State is ok, or expired once the vendor refused a renewal.
	State string `json:"state,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

// signinRun is a sign-in running on a computer.
type signinRun struct {
	machine string
	method  string
	step    *pb.LoginStep
}

var apiKeyMethod = func(label, provider string) *pb.LoginMethod {
	return &pb.LoginMethod{Id: "api_key:" + provider, Label: label, Kind: "api_key", Provider: provider}
}

// loginMethods are what Sign In offers per harness, the CLI's own subscription sign-in first.
var loginMethods = map[string][]*pb.LoginMethod{
	"claude-code": {
		{Id: "setup_token", Label: "Claude subscription", Kind: "subscription", Command: "claude setup-token"},
		{Id: "token", Label: "Paste a token", Kind: "token", Command: "claude setup-token"},
		apiKeyMethod("Anthropic API key", "anthropic"),
	},
	"codex": {
		{Id: "device", Label: "ChatGPT", Kind: "subscription", Command: "codex login --device-auth"},
		apiKeyMethod("OpenAI API key", "openai"),
	},
	"opencode": {
		{Id: "chatgpt", Label: "ChatGPT", Kind: "subscription", Command: "opencode auth login"},
		apiKeyMethod("OpenAI API key", "openai"), apiKeyMethod("Anthropic API key", "anthropic"),
		apiKeyMethod("OpenRouter API key", "openrouter"), apiKeyMethod("Google API key", "google"), apiKeyMethod("xAI API key", "xai"),
	},
	"grok-build": {
		{Id: "device", Label: "Grok", Kind: "subscription", Command: "grok login --device-auth"},
		apiKeyMethod("xAI API key", "xai"),
	},
	"gemini-cli":   {apiKeyMethod("Google API key", "google")},
	"computer-use": {apiKeyMethod("Anthropic API key", "anthropic")},
}

// loginHarnesses are the harnesses with a sign-in, in the order Settings > Agents lists them.
var loginHarnesses = []string{"claude-code", "codex", "opencode", "grok-build", "gemini-cli", "computer-use"}

// sharedFile says the harness's subscription sign-in is a login file kept here (the others keep none or a token).
func sharedFile(h string) bool { return h == "codex" || h == "grok-build" || h == "opencode" }

func loginID(h string) string { return "login:" + h }

func signinHarness(id string) (string, error) {
	h, ok := strings.CutPrefix(id, "login:")
	h, _, _ = strings.Cut(h, ":")
	if !ok || !slices.Contains(loginHarnesses, h) {
		return "", bad("no such sign-in")
	}
	return h, nil
}

func methodOf(h, id string) *pb.LoginMethod {
	for _, m := range loginMethods[h] {
		if m.Id == id {
			return m
		}
	}
	return nil
}

func (s *Server) sharedLogin(ctx context.Context, h string) (*loginBlob, error) {
	raw, err := s.lease.Named(ctx, loginKind, h, "")
	if err != nil {
		return nil, err
	}
	var b loginBlob
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Server) putSharedLogin(ctx context.Context, h string, b *loginBlob) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	exp := time.Time{}
	if b.ExpiresMs > 0 {
		exp = time.UnixMilli(b.ExpiresMs)
	}
	if err := s.lease.Put(ctx, loginKind, h, "", b.Account, string(raw), exp); err != nil {
		return err
	}
	return s.q.SetCredentialScope(ctx, store.SetCredentialScopeParams{Kind: loginKind, Name: h, Env: "", Machines: []string{}, Agents: []string{}, LeaseS: 3600})
}

// loginView is one harness's sign-in as it stands.
func (s *Server) loginView(ctx context.Context, h string) *pb.Login {
	l := &pb.Login{Id: loginID(h), Harness: h, Methods: loginMethods[h]}
	s.mu.Lock()
	run := s.signins[l.Id]
	s.mu.Unlock()
	switch {
	case h == "claude-code" && s.hasClaudeToken(ctx):
		l.Kind, l.State, l.Delivery = "subscription", "ok", "token"
		if c, err := s.q.GetCredentialSealed(ctx, store.GetCredentialSealedParams{Kind: "claude_token", Name: "claude", Env: ""}); err == nil {
			l.ExpiresMs, l.RenewedMs = ms(c.ExpiresAt), ms(c.UpdatedAt)
		}
	case sharedFile(h):
		if b, err := s.sharedLogin(ctx, h); err == nil {
			l.Kind, l.Account, l.Plan, l.ExpiresMs, l.RenewedMs, l.Hint = "subscription", b.Account, b.Plan, b.ExpiresMs, b.RenewedMs, b.Hint
			l.State = cmpStr(b.State, "ok")
			l.Delivery = "file"
			if h == "codex" {
				l.Delivery = "token"
			}
		}
	}
	if l.Kind == "" {
		for _, m := range loginMethods[h] {
			if m.Kind == "api_key" && s.lease.HasAPIKey(ctx, m.Provider) {
				l.Kind, l.State, l.Delivery = "api_key", "ok", "token"
				break
			}
		}
	}
	if run != nil {
		l.State = "signing_in"
	}
	return l
}

func cmpStr(s, or string) string {
	if s == "" {
		return or
	}
	return s
}

func (s *Server) loginList(ctx context.Context) *pb.Logins {
	out := &pb.Logins{}
	for _, h := range loginHarnesses {
		out.Logins = append(out.Logins, s.loginView(ctx, h))
	}
	return out
}

func (s *Server) loginChanged(ctx context.Context, h string) *pb.Login {
	l := s.loginView(ctx, h)
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: l.Id, Kind: "login.changed", Body: &pb.StreamEvent_LoginChanged{LoginChanged: &pb.LoginChanged{Login: l}}})
	return l
}

func (s *Server) loginStep(ctx context.Context, st *pb.LoginStep) {
	s.mu.Lock()
	if r := s.signins[st.Id]; r != nil {
		r.step = st
	}
	s.mu.Unlock()
	s.emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "step:" + st.Id, Kind: "login.step", Body: &pb.StreamEvent_LoginStep{LoginStep: st}})
}

// signinMachine is where a sign-in runs: the most recently connected computer that has the CLI.
func (s *Server) signinMachine(ctx context.Context, h string) *daemonSess {
	s.mu.Lock()
	ds := make([]*daemonSess, 0, len(s.daemons))
	for _, d := range s.daemons {
		ds = append(ds, d)
	}
	s.mu.Unlock()
	slices.SortFunc(ds, func(a, b *daemonSess) int { return b.connected.Compare(a.connected) })
	for _, d := range ds {
		if m, err := s.q.GetMachine(ctx, d.id); err == nil && m.Status == "approved" && slices.Contains(factsOf(m).Harnesses, h) {
			return d
		}
	}
	return nil
}

// loginStart: a key or token method waits for what you paste (login.answer); a subscription method runs the CLI's
// sign-in on a computer, whose steps come as login.step.
func (s *Server) loginStart(ctx context.Context, who auth.Identity, ls *pb.LoginStart) (*pb.Login, error) {
	if !slices.Contains(loginHarnesses, ls.Harness) {
		return nil, bad("no such agent")
	}
	m := methodOf(ls.Harness, ls.Method)
	if m == nil {
		return nil, bad("%s has no sign-in %q", ls.Harness, ls.Method)
	}
	id := loginID(ls.Harness)
	if m.Kind != "subscription" {
		return s.loginView(ctx, ls.Harness), nil
	}
	if ls.Harness == "claude-code" && !s.adoptClaudeSetup(ctx) {
		return nil, wire.Errf("conflict", "a Claude sign-in is already running")
	}
	d := s.signinMachine(ctx, ls.Harness)
	if d == nil {
		e := wire.Errf("unavailable", "no computer with %s is online", ls.Harness)
		e.Reason = "offline"
		return nil, e
	}
	s.mu.Lock()
	if prev := s.signins[id]; prev != nil {
		s.mu.Unlock()
		s.stopSignin(ctx, id, prev)
		s.mu.Lock()
	}
	if s.signins == nil {
		s.signins = map[string]*signinRun{}
	}
	s.signins[id] = &signinRun{machine: d.id, method: m.Id}
	s.mu.Unlock()
	if err := d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: id, Harness: ls.Harness, Method: m.Id}}}); err != nil {
		s.mu.Lock()
		delete(s.signins, id)
		s.mu.Unlock()
		return nil, err
	}
	s.audit(ctx, who.UserID, "login.start", map[string]string{"harness": ls.Harness, "method": m.Id, "machine": d.id})
	return s.loginChanged(ctx, ls.Harness), nil
}

// adoptClaudeSetup: the app's Claude sign-in replaces a first-machine setup that is waiting on nobody.
func (s *Server) adoptClaudeSetup(ctx context.Context) bool {
	s.mu.Lock()
	running := s.claudeSetup != ""
	s.mu.Unlock()
	if running {
		s.stopClaudeSetup(ctx)
	}
	return true
}

func (s *Server) stopSignin(ctx context.Context, id string, r *signinRun) {
	if d := s.daemonFor(r.machine); d != nil {
		h, _ := signinHarness(id)
		_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: id, Harness: h, Stop: true}}})
	}
	s.mu.Lock()
	if s.signins[id] == r {
		delete(s.signins, id)
	}
	s.mu.Unlock()
}

// loginAnswer takes what you pasted: a key or token is stored here; a code goes to the computer running the sign-in.
func (s *Server) loginAnswer(ctx context.Context, who auth.Identity, a *pb.LoginAnswer) (*pb.Login, error) {
	h, err := signinHarness(a.Id)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(a.Code)
	if m := methodOf(h, a.Method); m != nil && m.Kind != "subscription" {
		if code == "" {
			return nil, bad("paste the %s", strings.ToLower(m.Label))
		}
		kind := &pb.CredentialSet{Kind: "api_key", Provider: m.Provider, Name: m.Provider, Value: code}
		if m.Kind == "token" {
			kind = &pb.CredentialSet{Kind: "claude_token", Value: code}
		}
		if err := s.setCredential(ctx, who, kind); err != nil {
			return nil, err
		}
		s.clearLoginRequired(ctx, h)
		go s.modelsAfterLogin(context.WithoutCancel(ctx), h)
		return s.loginChanged(ctx, h), nil
	}
	s.mu.Lock()
	r := s.signins[a.Id]
	s.mu.Unlock()
	if r == nil {
		return nil, wire.Errf("not_found", "no sign-in is running; start it again")
	}
	if code == "" && a.Choice == "" {
		return nil, bad("paste the code the page showed")
	}
	d := s.daemonFor(r.machine)
	if d == nil {
		return nil, wire.Errf("unavailable", "the computer running the sign-in went offline; start it again")
	}
	if err := d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: a.Id, Harness: h, Code: cmpStr(code, a.Choice)}}}); err != nil {
		return nil, err
	}
	return s.loginView(ctx, h), nil
}

func (s *Server) loginCancel(ctx context.Context, c *pb.LoginCancel) (*pb.Login, error) {
	h, err := signinHarness(c.Id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	r := s.signins[c.Id]
	s.mu.Unlock()
	if r != nil {
		s.stopSignin(ctx, c.Id, r)
	}
	return s.loginChanged(ctx, h), nil
}

// loginEnd signs out: the broker's copy goes, every lease of it ends (its runs stop and are placed again), and the
// computers drop what they wrote from it.
func (s *Server) loginEnd(ctx context.Context, who auth.Identity, e *pb.LoginEnd) (*pb.Login, error) {
	h, err := signinHarness(e.Id)
	if err != nil {
		return nil, err
	}
	kind, name := loginKind, h
	if h == "claude-code" {
		kind, name = "claude_token", "claude"
	}
	if _, err := s.q.GetCredentialScope(ctx, store.GetCredentialScopeParams{Kind: kind, Name: name, Env: ""}); err != nil {
		return nil, wire.Errf("not_found", "%s is not signed in here", h)
	}
	if sharedFile(h) {
		if err := s.signOutShared(ctx, who, h); err != nil {
			return nil, err
		}
	} else if err := s.revokeCredential(ctx, who, &pb.CredentialRevoke{Kind: kind, Name: name, Env: "", Delete: true}); err != nil {
		return nil, err
	}
	s.pushLoginUpdated(ctx, h, true)
	s.audit(ctx, who.UserID, "login.end", map[string]string{"harness": h})
	return s.loginChanged(ctx, h), nil
}

func (s *Server) pushLoginUpdated(ctx context.Context, h string, ended bool) {
	s.mu.Lock()
	ds := make([]*daemonSess, 0, len(s.daemons))
	for _, d := range s.daemons {
		ds = append(ds, d)
	}
	s.mu.Unlock()
	for _, d := range ds {
		_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginUpdated{LoginUpdated: &pb.LoginUpdated{Id: loginID(h), Harness: h, Ended: ended}}})
	}
}

// signinReport is a LoginReport for a sign-in the app started, or for a renewal.
func (s *Server) signinReport(ctx context.Context, d *daemonSess, l *pb.LoginReport) error {
	h, err := signinHarness(l.LoginId)
	if err != nil {
		return err
	}
	if l.Renewed {
		return s.renewReport(ctx, d, h, l)
	}
	if l.Run != "" {
		return s.waitOnShared(ctx, d, h, l.Run)
	}
	s.mu.Lock()
	r := s.signins[l.LoginId]
	if r != nil && r.machine != d.id {
		r = nil
	}
	s.mu.Unlock()
	if r == nil {
		return nil
	}
	st := &pb.LoginStep{Id: l.LoginId, Harness: h, Url: l.Url, Code: l.Code, ExpiresMs: l.ExpiresMs, MachineName: d.name}
	if m := methodOf(h, r.method); m != nil {
		st.Command = m.Command
	}
	if !l.Done {
		st.Kind = "confirm_code"
		if l.Paste {
			st.Kind = "paste_code"
		} else if l.Code == "" {
			st.Kind = "open_url"
		}
		s.loginStep(ctx, st)
		return nil
	}
	s.mu.Lock()
	delete(s.signins, l.LoginId)
	s.mu.Unlock()
	st.Url, st.Code = "", ""
	ok := l.Ok
	if ok {
		if err := s.storeSignin(ctx, d, h, l); err != nil {
			s.logger.Warn("store sign-in", "harness", h, "err", err)
			ok, l.Error = false, "the sign-in could not be stored"
		}
	}
	if ok {
		st.Kind = "done"
		s.clearLoginRequired(ctx, h)
		go s.replacePaused(context.WithoutCancel(ctx))
		go s.modelsAfterLogin(context.WithoutCancel(ctx), h)
	} else {
		st.Kind, st.Error = "failed", cmpStr(l.Error, "the sign-in did not finish")
	}
	s.audit(ctx, d.id, "login.done", map[string]any{"harness": h, "ok": ok, "shared": true})
	s.loginStep(ctx, st)
	s.loginChanged(ctx, h)
	return nil
}

func (s *Server) storeSignin(ctx context.Context, d *daemonSess, h string, l *pb.LoginReport) error {
	if h == "claude-code" {
		if strings.TrimSpace(l.Token) == "" {
			return errors.New("no token")
		}
		return s.setCredential(ctx, auth.Identity{UserID: d.id}, &pb.CredentialSet{Kind: "claude_token", Value: l.Token})
	}
	if l.File == "" {
		return errors.New("no login file")
	}
	li := readLoginFile(h, l.File)
	b := &loginBlob{File: l.File, Account: li.Account, Plan: li.Plan, RenewedMs: time.Now().UnixMilli(), State: "ok"}
	if !li.Expires.IsZero() {
		b.ExpiresMs = li.Expires.UnixMilli()
	}
	if err := s.putSharedLogin(ctx, h, b); err != nil {
		return err
	}
	s.pushLoginUpdated(ctx, h, false)
	return nil
}

// clearLoginRequired ends the harness's one sign-in item, and the per-computer items the shared sign-in replaces.
func (s *Server) clearLoginRequired(ctx context.Context, h string) {
	s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: loginID(h), Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{Harness: h, ExpiresMs: 1}}})
	if !sharedFile(h) {
		return
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return
	}
	for _, m := range ms {
		s.emit(ctx, eventlog.InboxStream, &pb.StreamEvent{Id: "login:" + h + ":" + m.ID, Kind: "login.required", Body: &pb.StreamEvent_LoginRequired{LoginRequired: &pb.LoginRequired{
			Harness: h, Machine: m.ID, MachineName: m.Name, ExpiresMs: 1}}})
	}
}

// modelsAfterLogin reads the harness's model list again: a new sign-in can change it.
func (s *Server) modelsAfterLogin(ctx context.Context, h string) {
	if slices.Contains(modelHarnesses, h) {
		s.probeModels(ctx, h, "")
	}
}

// loginFileChanged: in file mode the CLI renewed the file itself, so it is now the only valid copy; it replaces the
// stored one and the other computers drop theirs.
func (s *Server) loginFileChanged(ctx context.Context, d *daemonSess, c *pb.LoginFileChanged) error {
	if !sharedFile(c.Harness) || c.File == "" {
		return bad("not a shared login file")
	}
	b, err := s.sharedLogin(ctx, c.Harness)
	if err != nil {
		return wire.Errf("not_found", "no shared sign-in for %s", c.Harness)
	}
	li := readLoginFile(c.Harness, c.File)
	b.File, b.RenewedMs, b.State, b.Hint = c.File, time.Now().UnixMilli(), "ok", ""
	if !li.Expires.IsZero() {
		b.ExpiresMs = li.Expires.UnixMilli()
	}
	if err := s.putSharedLogin(ctx, c.Harness, b); err != nil {
		return err
	}
	s.audit(ctx, d.id, "login.file_changed", map[string]string{"harness": c.Harness})
	s.pushLoginUpdated(ctx, c.Harness, false)
	s.loginChanged(ctx, c.Harness)
	return nil
}

// sharedLease adds a shared sign-in to a run's lease: Codex gets only the access token, Grok Build and OpenCode
// (on ChatGPT) the login file. It reports whether the run got one.
func (s *Server) sharedLease(ctx context.Context, h, model string, l *pb.Lease) bool {
	if !sharedFile(h) || l.Login == "api_key" {
		return false
	}
	if h == "opencode" && providerOf(h, model) != "openai" {
		return false
	}
	b, err := s.sharedLogin(ctx, h)
	if err != nil {
		return false
	}
	l.LoginId = loginID(h)
	if b.State == "expired" {
		// No token: the computer runs on its own sign-in if it has one, else the run waits on this sign-in's item.
		return false
	}
	if h == "codex" {
		li := readLoginFile(h, b.File)
		if li.Access == "" {
			return false
		}
		l.Token = &pb.LoginToken{AccessToken: li.Access, AccountId: li.AccountID, Plan: cmpStr(b.Plan, li.Plan), ExpiresMs: b.ExpiresMs}
		return true
	}
	l.File = b.File
	return true
}

// pausedSignedOut is why a thread stopped when you signed out of the shared sign-in it ran on; it goes on when you
// sign in again (or send it a message).
const pausedSignedOut = "Signed out"

// signOutShared ends a shared sign-in: runs holding it stop and their threads pause, and the stored file is deleted.
func (s *Server) signOutShared(ctx context.Context, who auth.Identity, h string) error {
	runs, err := s.q.RevokeLeases(ctx, store.RevokeLeasesParams{Kind: loginKind, Name: h, Env: ""})
	if err != nil {
		return err
	}
	for _, id := range runs {
		r, err := s.q.GetRun(ctx, id)
		if err != nil || !slices.Contains([]string{"starting", "running"}, r.State) {
			continue
		}
		if t, err := s.q.GetThread(ctx, r.ThreadID); err == nil && !slices.Contains([]string{"done", "failed", "paused"}, t.State) {
			s.setThreadState(ctx, t.ID, "paused", pausedSignedOut, "Sign in again in Agents")
		}
		if d := s.daemonFor(text(r.MachineID)); d != nil {
			_ = d.conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: id, Reason: "signed out"}}})
		}
	}
	if err := s.q.DeleteCredential(ctx, store.DeleteCredentialParams{Kind: loginKind, Name: h, Env: ""}); err != nil {
		return err
	}
	s.audit(ctx, who.UserID, "credential.revoke", map[string]string{"kind": loginKind, "name": h, "delete": "yes"})
	return nil
}

// waitOnShared: a run on a computer with no sign-in of its own waits for the shared one, so its thread needs you
// under the harness's one sign-in item rather than a per-computer one.
func (s *Server) waitOnShared(ctx context.Context, d *daemonSess, h, run string) error {
	r, err := s.ownRun(ctx, d, run)
	if err != nil {
		return err
	}
	what := loginNames[h]
	if what == "" {
		what = h
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil || (t.State != "working" && t.State != "review_ready" && t.State != "needs_you") {
		return nil
	}
	if t.State != "needs_you" {
		t = s.setThreadState(ctx, t.ID, "needs_you", "Waiting for you to sign in to "+what, "")
	}
	if t.SignIn != loginID(h) {
		if nt, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: t.ID, SignIn: loginID(h)}); err == nil {
			s.emitThreadState(ctx, nt)
		}
		go s.replacePaused(context.WithoutCancel(ctx))
	}
	return nil
}
