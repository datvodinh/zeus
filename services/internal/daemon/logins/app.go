package logins

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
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

// loginFile is where a harness's CLI keeps its sign-in under home.
func loginFile(h, home string) string {
	switch h {
	case "opencode":
		return filepath.Join(quirks.DataDirs(home)["XDG_DATA_HOME"], "opencode", "auth.json")
	default:
		return filepath.Join(home, "auth.json")
	}
}

// SharedHome is the home runs on a shared sign-in use, apart from the harness's own so this computer's own sign-in
// is never overwritten.
func SharedHome(h string) string { return h + "-shared" }

// SharedPath is where a run's shared login file goes.
func (d *Service) SharedPath(h string) string { return loginFile(h, d.Home(SharedHome(h))) }

func (d *Service) scratch() (string, error) {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	dir := filepath.Join(d.dir, "scratch", hex.EncodeToString(b))
	return dir, os.MkdirAll(dir, 0o700)
}

func (d *Service) OnRun(m *pb.LoginRun) {
	d.signinMu.Lock()
	if d.appSignins == nil {
		d.appSignins = map[string]*appSignin{}
	}
	cur := d.appSignins[m.Id]
	switch {
	case m.Stop:
		d.signinMu.Unlock()
		if cur != nil {
			cur.cancel()
			if cur.claude != nil {
				cur.claude.end()
			}
		}
		return
	case m.Code != "":
		d.signinMu.Unlock()
		if cur != nil && cur.claude != nil {
			select {
			case cur.claude.codes <- m.Code:
			default:
			}
		}
		return
	case cur != nil:
		d.signinMu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(d.Life(), codex.DeviceTTL+time.Minute)
	si := &appSignin{id: m.Id, cancel: cancel}
	if m.Harness == "claude-code" {
		si.claude = &claudeSetup{codes: make(chan string, 1), stop: make(chan struct{}), login: m.Id}
	}
	d.appSignins[m.Id] = si
	d.signinMu.Unlock()
	go func() {
		defer cancel()
		rep := d.runSignin(ctx, m, si)
		rep.LoginId, rep.Harness, rep.Done = m.Id, m.Harness, true
		d.signinMu.Lock()
		if d.appSignins[m.Id] == si {
			delete(d.appSignins, m.Id)
		}
		d.signinMu.Unlock()
		d.Report(d.Life(), rep)
	}()
}

// runSignin runs one harness's own sign-in in a scratch home and returns what it produced.
func (d *Service) runSignin(ctx context.Context, m *pb.LoginRun, si *appSignin) *pb.LoginReport {
	bin := d.Bin(m.Harness)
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
		d.Report(ctx, &pb.LoginReport{LoginId: m.Id, Harness: m.Harness, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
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

// OnRenew is the keeper's job: the CLI renews the broker's login file in a scratch home and the new file goes
// back. The scratch home is wiped either way.
func (d *Service) OnRenew(m *pb.LoginRenew) {
	go func() {
		rep := &pb.LoginReport{LoginId: m.Id, Harness: m.Harness, Renewed: true, Done: true}
		defer func() { d.Report(d.Life(), rep) }()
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
		ctx, cancel := context.WithTimeout(d.Life(), 2*time.Minute)
		defer cancel()
		switch m.Harness {
		case "codex":
			err = codex.Renew(ctx, d.Bin("codex"), home)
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

// OnUpdated: a shared sign-in that ended is removed from where runs here had it written.
func (d *Service) OnUpdated(m *pb.LoginUpdated) {
	if !m.Ended {
		d.signinMu.Lock()
		if ch := d.loginWatch[m.Id]; ch != nil {
			close(ch)
			delete(d.loginWatch, m.Id)
		}
		d.signinMu.Unlock()
		return
	}
	if m.Harness == "grok-build" || m.Harness == "opencode" {
		_ = os.Remove(d.SharedPath(m.Harness))
	}
}

// Watch closes when the shared sign-in next changes.
func (d *Service) Watch(id string) <-chan struct{} {
	d.signinMu.Lock()
	defer d.signinMu.Unlock()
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
