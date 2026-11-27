package daemon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/acp"
	"example.com/app/services/internal/harness/adapters/acp/quirks"
	"example.com/app/services/internal/harness/adapters/codex"
)

// Shared sign-ins (contract section 17): the app's Sign In runs the CLI's own sign-in here in a private folder; the
// file the CLI wrote goes to the broker and the folder is wiped. The broker's keeper has a computer renew its copy
// the same way. Runs get the result through their lease (run.go).

// appSignin is a sign-in the app started that runs here.
type appSignin struct {
	id     string
	cancel context.CancelFunc
	claude *claudeSetup
}

var signinMu sync.Mutex

// loginFile is where a harness's CLI keeps its sign-in under home.
func loginFile(h, home string) string {
	switch h {
	case "opencode":
		return filepath.Join(quirks.DataDirs(home)["XDG_DATA_HOME"], "opencode", "auth.json")
	default:
		return filepath.Join(home, "auth.json")
	}
}

// sharedHome is the home runs on a shared sign-in use, apart from the harness's own so this computer's own sign-in
// is never overwritten.
func sharedHome(h string) string { return h + "-shared" }

// sharedPath is where a run's shared login file goes.
func sharedPath(d *Daemon, h string) string { return loginFile(h, d.home(sharedHome(h))) }

func (d *Daemon) scratch() (string, error) {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	dir := filepath.Join(d.st.Dir, "scratch", hex.EncodeToString(b))
	return dir, os.MkdirAll(dir, 0o700)
}

func (d *Daemon) onLoginRun(m *pb.LoginRun) {
	signinMu.Lock()
	if d.appSignins == nil {
		d.appSignins = map[string]*appSignin{}
	}
	cur := d.appSignins[m.Id]
	switch {
	case m.Stop:
		signinMu.Unlock()
		if cur != nil {
			cur.cancel()
			if cur.claude != nil {
				cur.claude.end()
			}
		}
		return
	case m.Code != "":
		signinMu.Unlock()
		if cur != nil && cur.claude != nil {
			select {
			case cur.claude.codes <- m.Code:
			default:
			}
		}
		return
	case cur != nil:
		signinMu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(d.lifeCtx(), codex.DeviceTTL+time.Minute)
	si := &appSignin{id: m.Id, cancel: cancel}
	if m.Harness == "claude-code" {
		si.claude = &claudeSetup{codes: make(chan string, 1), stop: make(chan struct{}), login: m.Id}
	}
	d.appSignins[m.Id] = si
	signinMu.Unlock()
	go func() {
		defer cancel()
		rep := d.runSignin(ctx, m, si)
		rep.LoginId, rep.Harness, rep.Done = m.Id, m.Harness, true
		signinMu.Lock()
		if d.appSignins[m.Id] == si {
			delete(d.appSignins, m.Id)
		}
		signinMu.Unlock()
		d.report(d.lifeCtx(), rep)
	}()
}

// runSignin runs one harness's own sign-in in a scratch home and returns what it produced.
func (d *Daemon) runSignin(ctx context.Context, m *pb.LoginRun, si *appSignin) *pb.LoginReport {
	bin := d.harnessBin(m.Harness)
	if bin == "" {
		return &pb.LoginReport{Error: m.Harness + " is not installed on this computer"}
	}
	if m.Harness == "claude-code" {
		token := d.runClaudeSetup(bin, si.claude)
		if token == "" {
			return &pb.LoginReport{Error: "the Claude sign-in did not finish"}
		}
		return &pb.LoginReport{Ok: true, Token: token}
	}
	home, err := d.scratch()
	if err != nil {
		return &pb.LoginReport{Error: err.Error()}
	}
	defer func() { _ = os.RemoveAll(home) }()
	onCode := func(dv harness.Device) {
		d.report(ctx, &pb.LoginReport{LoginId: m.Id, Harness: m.Harness, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
	}
	switch m.Harness {
	case "codex":
		err = codex.DeviceLogin(ctx, bin, home, onCode)
	case "grok-build":
		err = acp.GrokLogin(ctx, bin, home, onCode)
	case "opencode":
		err = acp.OpenCodeLogin(ctx, bin, home, onCode)
	default:
		err = errors.New(m.Harness + " has no sign-in to run")
	}
	if err != nil {
		return &pb.LoginReport{Error: err.Error()}
	}
	b, err := os.ReadFile(loginFile(m.Harness, home))
	if err != nil || len(b) == 0 {
		return &pb.LoginReport{Error: "the CLI finished without writing its sign-in"}
	}
	return &pb.LoginReport{Ok: true, File: string(b)}
}

// onLoginRenew is the keeper's job: the CLI renews the broker's login file in a scratch home and the new file goes
// back. The scratch home is wiped either way.
func (d *Daemon) onLoginRenew(m *pb.LoginRenew) {
	go func() {
		rep := &pb.LoginReport{LoginId: m.Id, Harness: m.Harness, Renewed: true, Done: true}
		defer func() { d.report(d.lifeCtx(), rep) }()
		home, err := d.scratch()
		if err != nil {
			rep.Error = err.Error()
			return
		}
		defer func() { _ = os.RemoveAll(home) }()
		path := loginFile(m.Harness, home)
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		if err := os.WriteFile(path, []byte(m.File), 0o600); err != nil {
			rep.Error = err.Error()
			return
		}
		ctx, cancel := context.WithTimeout(d.lifeCtx(), 2*time.Minute)
		defer cancel()
		switch m.Harness {
		case "codex":
			err = codex.Renew(ctx, d.harnessBin("codex"), home)
		default:
			err = errors.New(m.Harness + " has no renewal call")
		}
		if err != nil {
			rep.Error = err.Error()
			return
		}
		b, err := os.ReadFile(path)
		if err != nil || len(b) == 0 {
			rep.Error = "the CLI renewed without writing its sign-in"
			return
		}
		rep.Ok, rep.File = true, string(b)
	}()
}

// onLoginUpdated: a shared sign-in that ended is removed from where runs here had it written.
func (d *Daemon) onLoginUpdated(m *pb.LoginUpdated) {
	if !m.Ended {
		signinMu.Lock()
		if ch := d.loginWatch[m.Id]; ch != nil {
			close(ch)
			delete(d.loginWatch, m.Id)
		}
		signinMu.Unlock()
		return
	}
	if m.Harness == "grok-build" || m.Harness == "opencode" {
		_ = os.Remove(sharedPath(d, m.Harness))
	}
}

// watchLogin closes when the shared sign-in next changes.
func (d *Daemon) watchLogin(id string) <-chan struct{} {
	signinMu.Lock()
	defer signinMu.Unlock()
	if d.loginWatch == nil {
		d.loginWatch = map[string]chan struct{}{}
	}
	ch := d.loginWatch[id]
	if ch == nil {
		ch = make(chan struct{})
		d.loginWatch[id] = ch
	}
	return ch
}

// awaitShared: the shared sign-in has ended. A computer signed in on its own runs on that; otherwise the run waits
// under the shared sign-in's one item until you sign in again, then takes the new one.
func (r *run) awaitShared(ctx context.Context) error {
	var s signer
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
		if s.bin != "" {
			if in, err := s.signedIn(ctx); err == nil && in {
				return nil
			}
		}
		ch := r.d.watchLogin(r.waitLogin)
		r.d.report(ctx, &pb.LoginReport{Harness: r.a.Run.Harness, Run: r.id, LoginId: r.waitLogin})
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
