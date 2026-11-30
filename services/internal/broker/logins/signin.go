package logins

import (
	"context"
	"slices"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/seam"
)

// One sign-in per harness for every computer (contract section 17). Sign In runs the CLI's own sign-in on one of your
// connected computers; what the CLI produced stays on that computer (the keeper), and only who is signed in comes
// back here. Runs anywhere then get its short-lived part (Codex), the login file (Grok Build, OpenCode) or the token
// (Claude Code) sealed by the keeper for their computer (keeper.go), and only the keeper's copy renews (renew.go).

// Kind is the lease kind of a shared sign-in, named by its harness.
const Kind = seam.LoginKind

// signinRun is a sign-in running on a computer. done closes when it ended (set for a pasted token, which is waited
// for).
type signinRun struct {
	machine string
	method  string
	step    *pb.LoginStep
	done    chan struct{}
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

// loginView is one harness's sign-in as it stands.
func (s *Service) loginView(ctx context.Context, h string) *pb.Login {
	l := &pb.Login{Id: loginID(h), Harness: h, Methods: loginMethods[h]}
	s.mu.Lock()
	run := s.signins[l.Id]
	s.mu.Unlock()
	if row, err := s.Shared(ctx, h); err == nil {
		l.Kind, l.Account, l.Plan, l.ExpiresMs, l.RenewedMs, l.Hint = "subscription", row.Account, row.Plan, pgval.Ms(row.ExpiresAt), pgval.Ms(row.RenewedAt), row.Hint
		l.State = cmpStr(row.State, "ok")
		l.Delivery = "file"
		if h == "codex" || h == "claude-code" {
			l.Delivery = "token"
		}
		if l.State == "ok" && s.online.Get(row.MachineID) == nil {
			// The sign-in is fine, but nothing can take it from a computer that is off.
			l.Hint = cmpStr(s.host.MachineName(ctx, row.MachineID), "Its computer") + " is off"
		}
	} else if h == "claude-code" && s.hasPending(h) {
		l.Kind, l.State, l.Delivery = "subscription", "ok", "token"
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

func (s *Service) List(ctx context.Context) *pb.Logins {
	out := &pb.Logins{}
	for _, h := range loginHarnesses {
		out.Logins = append(out.Logins, s.loginView(ctx, h))
	}
	return out
}

func (s *Service) loginChanged(ctx context.Context, h string) *pb.Login {
	l := s.loginView(ctx, h)
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: l.Id, Kind: "login.changed", Body: &pb.StreamEvent_LoginChanged{LoginChanged: &pb.LoginChanged{Login: l}}})
	return l
}

func (s *Service) loginStep(ctx context.Context, st *pb.LoginStep) {
	s.mu.Lock()
	if r := s.signins[st.Id]; r != nil {
		r.step = st
	}
	s.mu.Unlock()
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "step:" + st.Id, Kind: "login.step", Body: &pb.StreamEvent_LoginStep{LoginStep: st}})
}

// loginStart: a key or token method waits for what you paste (login.answer); a subscription method runs the CLI's
// sign-in on a computer, whose steps come as login.step.
func (s *Service) Start(ctx context.Context, who auth.Identity, ls *pb.LoginStart) (*pb.Login, error) {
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
	d := s.keeperFor(ctx, ls.Harness)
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
	s.signins[id] = &signinRun{machine: d.ID, method: m.Id}
	s.mu.Unlock()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: id, Harness: ls.Harness, Method: m.Id}}}); err != nil {
		s.mu.Lock()
		delete(s.signins, id)
		s.mu.Unlock()
		return nil, err
	}
	s.host.Audit(ctx, who.UserID, "login.start", map[string]string{"harness": ls.Harness, "method": m.Id, "machine": d.ID})
	return s.loginChanged(ctx, ls.Harness), nil
}

// adoptClaudeSetup: the app's Claude sign-in replaces a first-machine setup that is waiting on nobody.
func (s *Service) adoptClaudeSetup(ctx context.Context) bool {
	s.mu.Lock()
	running := s.claudeSetup != ""
	s.mu.Unlock()
	if running {
		s.StopClaudeSetup(ctx)
	}
	return true
}

func (s *Service) stopSignin(ctx context.Context, id string, r *signinRun) {
	if d := s.online.Get(r.machine); d != nil {
		h, _ := signinHarness(id)
		_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: id, Harness: h, Stop: true}}})
	}
	s.mu.Lock()
	if s.signins[id] == r {
		delete(s.signins, id)
	}
	s.mu.Unlock()
}

// loginAnswer takes what you pasted: a key is stored here, a token goes to a computer that keeps it, and a code
// goes to the computer running the sign-in.
func (s *Service) Answer(ctx context.Context, who auth.Identity, a *pb.LoginAnswer) (*pb.Login, error) {
	h, err := signinHarness(a.Id)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(a.Code)
	if m := methodOf(h, a.Method); m != nil && m.Kind != "subscription" {
		if code == "" {
			return nil, bad("paste the %s", strings.ToLower(m.Label))
		}
		if m.Kind == "token" {
			if err := s.TakeToken(ctx, who, h, code); err != nil {
				return nil, err
			}
		} else if err := s.host.SetCredential(ctx, who, &pb.CredentialSet{Kind: "api_key", Provider: m.Provider, Name: m.Provider, Value: code}); err != nil {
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
	d := s.online.Get(r.machine)
	if d == nil {
		return nil, wire.Errf("unavailable", "the computer running the sign-in went offline; start it again")
	}
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_LoginRun{LoginRun: &pb.LoginRun{Id: a.Id, Harness: h, Code: cmpStr(code, a.Choice)}}}); err != nil {
		return nil, err
	}
	return s.loginView(ctx, h), nil
}

func (s *Service) Cancel(ctx context.Context, c *pb.LoginCancel) (*pb.Login, error) {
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

// TakeToken takes a Claude token you pasted, in Agents or as a credential: a computer keeps it, never the broker.
func (s *Service) TakeToken(ctx context.Context, who auth.Identity, h, token string) error {
	if h != "claude-code" || token == "" {
		return bad("paste the token")
	}
	if err := s.KeepToken(ctx, h, token); err != nil {
		return err
	}
	s.StopClaudeSetup(ctx)
	s.host.Audit(ctx, who.UserID, "login.token", map[string]string{"harness": h})
	go s.host.ReplacePaused(context.WithoutCancel(ctx))
	return nil
}

// loginEnd signs out: the keeper deletes its copy, every lease of it ends (its runs stop and their threads pause),
// and the computers drop what they wrote from it.
func (s *Service) End(ctx context.Context, who auth.Identity, e *pb.LoginEnd) (*pb.Login, error) {
	h, err := signinHarness(e.Id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	pending := s.pendingToken[h] != ""
	delete(s.pendingToken, h)
	s.mu.Unlock()
	if _, err := s.Shared(ctx, h); err != nil {
		if pending {
			return s.loginChanged(ctx, h), nil
		}
		return nil, wire.Errf("not_found", "%s is not signed in here", h)
	}
	if err := s.signOutShared(ctx, who, h); err != nil {
		return nil, err
	}
	s.pushLoginUpdated(ctx, h, true)
	s.host.Audit(ctx, who.UserID, "login.end", map[string]string{"harness": h})
	return s.loginChanged(ctx, h), nil
}
