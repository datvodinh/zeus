package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/daemon/logins"
	"example.com/app/services/internal/harness"
)

// The run's side of signing in: where each harness's home is, and holding a run until its sign-in is there.

func (d *Daemon) home(name string) string       { return d.logins.Home(name) }
func (d *Daemon) codexHome() string             { return d.logins.CodexHome() }
func (d *Daemon) codexSigner() logins.Signer    { return d.logins.CodexSigner() }
func (d *Daemon) grokSigner() logins.Signer     { return d.logins.GrokSigner() }
func (d *Daemon) openCodeSigner() logins.Signer { return d.logins.OpenCodeSigner() }
func (d *Daemon) lifeCtx() context.Context      { return d.logins.Life() }

func sharedHome(h string) string            { return logins.SharedHome(h) }
func sharedPath(d *Daemon, h string) string { return d.logins.SharedPath(h) }

// loginsHost is what sign-ins need from the daemon.
type loginsHost struct{ d *Daemon }

func (h loginsHost) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return h.d.call(ctx, req)
}

// ensureLogin holds a run until the harness is signed in to ChatGPT on this machine; the code waits in the Inbox.
// Only stopping the run gives up; ErrNoDevice says the harness cannot sign in here at all.
func (r *run) ensureLogin(ctx context.Context, s logins.Signer) error {
	if s.Bin == "" {
		return errors.New(s.Harness + " is not installed on this computer")
	}
	for {
		ok, err := s.SignedIn(ctx)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if err := r.waitSignIn(ctx, s.Harness, r.d.logins.For(s)); err != nil {
			return err
		}
	}
}

func (r *run) waitSignIn(ctx context.Context, name string, f *logins.SignIn) error {
	f.Wait(1)
	defer f.Wait(-1)
	select {
	case <-f.Ready():
	case <-r.halt:
		return errors.New("stopped")
	}
	if dv := f.Code(); dv.Code != "" {
		r.d.logins.Report(ctx, &pb.LoginReport{Harness: name, Run: r.id, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
	}
	select {
	case <-f.Done():
	case <-r.halt:
		return errors.New("stopped")
	}
	if errors.Is(f.Err(), harness.ErrNoDevice) {
		return f.Err()
	}
	if f.Err() != nil {
		select {
		case <-time.After(2 * time.Second):
		case <-r.halt:
			return errors.New("stopped")
		}
	}
	return nil
}

// openCodeChatGPT: an OpenCode run on an OpenAI model uses this machine's ChatGPT sign-in through OpenCode. Where
// that sign-in cannot work it is marked unavailable and the run takes the provider API key instead.
func (r *run) openCodeChatGPT(ctx context.Context, env map[string]string) error {
	s := r.d.openCodeSigner()
	unavailable := filepath.Join(s.Home, "chatgpt-unavailable")
	if _, err := os.Stat(unavailable); err != nil {
		err := r.ensureLogin(ctx, s)
		if err == nil || !errors.Is(err, harness.ErrNoDevice) {
			return err
		}
		r.d.log.Warn("opencode chatgpt sign-in unavailable", "err", err)
		_ = os.MkdirAll(s.Home, 0o700)
		_ = os.WriteFile(unavailable, []byte(err.Error()), 0o600)
	}
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id, Kinds: []string{"fallback_key"}}}})
	if err != nil {
		return nil
	}
	for k, v := range res.GetLease().GetEnv() {
		env[k] = v
		r.mu.Lock()
		r.known = append(r.known, []byte(v))
		r.mu.Unlock()
	}
	r.login = "api_key"
	return nil
}

// awaitShared: the shared sign-in has ended. A computer signed in on its own runs on that; otherwise the run waits
// under the shared sign-in's one item until you sign in again, then takes the new one.
func (r *run) awaitShared(ctx context.Context) error {
	var s logins.Signer
	switch r.a.Run.Harness {
	case "codex":
		s = r.d.codexSigner()
	case "grok-build":
		s = r.d.grokSigner()
	case "opencode":
		s = r.d.openCodeSigner()
	default:
		return nil
	}
	for {
		if s.Bin != "" {
			if in, err := s.SignedIn(ctx); err == nil && in {
				return nil
			}
		}
		ch := r.d.logins.Watch(r.waitLogin)
		r.d.logins.Report(ctx, &pb.LoginReport{Harness: r.a.Run.Harness, Run: r.id, LoginId: r.waitLogin})
		select {
		case <-ch:
		case <-r.halt:
			return errors.New("stopped")
		}
		res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id, Kinds: []string{"model"}}}})
		if err != nil {
			continue
		}
		if l := res.GetLease(); l.GetToken().GetAccessToken() != "" || l.GetFile() != "" {
			r.mu.Lock()
			r.shared, r.waitLogin = l, ""
			r.known = append(r.known, []byte(l.GetToken().GetAccessToken()))
			r.mu.Unlock()
			return nil
		}
	}
}

// writeShared puts the lease's login file where the run's CLI reads it.
func (r *run) writeShared(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(r.shared.GetFile()), 0o600); err != nil {
		return err
	}
	r.sharedPath = path
	return nil
}

// sendSharedBack: if the CLI renewed the shared file itself during the run, that file is now the only valid copy and
// goes to the broker at once.
func (r *run) sendSharedBack(ctx context.Context) {
	if r.sharedPath == "" {
		return
	}
	b, err := os.ReadFile(r.sharedPath)
	if err != nil || len(b) == 0 || string(b) == r.shared.GetFile() {
		return
	}
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if _, err := r.d.call(cctx, &pb.Request{Params: &pb.Request_LoginFileChanged{LoginFileChanged: &pb.LoginFileChanged{
		Id: r.shared.GetLoginId(), Harness: r.a.Run.Harness, File: string(b)}}}); err != nil {
		r.d.log.Warn("send renewed login file", "harness", r.a.Run.Harness, "err", err)
	}
}

// refreshChatGPT answers Codex asking for a fresh token mid-run: the broker's current one.
func (r *run) refreshChatGPT(ctx context.Context) (*harness.ChatGPTTokens, error) {
	res, err := r.d.call(ctx, &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: r.id, Kinds: []string{"model"}}}})
	if err != nil {
		return nil, err
	}
	t := res.GetLease().GetToken()
	if t.GetAccessToken() == "" {
		return nil, errors.New("the shared sign-in is gone")
	}
	r.mu.Lock()
	r.known = append(r.known, []byte(t.AccessToken))
	r.mu.Unlock()
	return &harness.ChatGPTTokens{Access: t.AccessToken, Account: t.AccountId, Plan: t.Plan}, nil
}
