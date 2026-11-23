package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness/adapters/codex"
)

// signIn is one device-code sign-in in flight on this machine; runs that need it wait on it together.
type signIn struct {
	ready chan struct{}
	done  chan struct{}
	once  sync.Once
	dev   codex.Device
	err   error
}

func (d *Daemon) codexBin() string {
	if b := d.cfg.HarnessBins["codex"]; b != "" {
		return b
	}
	if p, err := exec.LookPath("codex"); err == nil {
		return p
	}
	return ""
}

// codexHome keeps this machine's ChatGPT sign-in for Codex, apart from the person's own ~/.codex.
func (d *Daemon) codexHome() string { return filepath.Join(d.st.Dir, "homes", "codex") }

// codexKeyHome is used by runs on the API key, so the key's sign-in never mixes with the subscription's.
func (d *Daemon) codexKeyHome() string { return filepath.Join(d.st.Dir, "homes", "codex-key") }

func (d *Daemon) report(ctx context.Context, l *pb.LoginReport) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := d.call(ctx, &pb.Request{Params: &pb.Request_LoginReport{LoginReport: l}}); err != nil {
		d.log.Warn("login report", "err", err)
	}
}

// codexSignIn returns the sign-in in flight, starting one when none is.
func (d *Daemon) codexSignIn(bin string) *signIn {
	d.loginMu.Lock()
	defer d.loginMu.Unlock()
	if d.login != nil {
		return d.login
	}
	f := &signIn{ready: make(chan struct{}), done: make(chan struct{})}
	d.login = f
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), codex.DeviceTTL+time.Minute)
		defer cancel()
		err := codex.DeviceLogin(ctx, bin, d.codexHome(), func(dv codex.Device) {
			f.dev = dv
			f.once.Do(func() { close(f.ready) })
			d.report(ctx, &pb.LoginReport{Harness: "codex", Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
		})
		f.err = err
		f.once.Do(func() { close(f.ready) })
		if err != nil {
			d.log.Warn("codex sign-in", "err", err)
		}
		d.report(context.Background(), &pb.LoginReport{Harness: "codex", Done: true, Ok: err == nil})
		d.loginMu.Lock()
		d.login = nil
		d.loginMu.Unlock()
		close(f.done)
	}()
	return f
}

// ensureCodexLogin holds a run until this machine's Codex is signed in to ChatGPT; the code waits in the Inbox.
func (r *run) ensureCodexLogin(ctx context.Context) error {
	bin := r.d.codexBin()
	if bin == "" {
		return errors.New("codex is not installed on this computer")
	}
	ok, err := codex.SignedIn(ctx, bin, r.d.codexHome())
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	f := r.d.codexSignIn(bin)
	select {
	case <-f.ready:
	case <-r.halt:
		return errors.New("stopped")
	}
	if f.dev.Code != "" {
		r.d.report(ctx, &pb.LoginReport{Harness: "codex", Run: r.id, Code: f.dev.Code, Url: f.dev.URL, ExpiresMs: f.dev.Expires.UnixMilli()})
	}
	select {
	case <-f.done:
	case <-r.halt:
		return errors.New("stopped")
	}
	if f.err != nil {
		return fmt.Errorf("the ChatGPT sign-in for Codex did not finish: %w", f.err)
	}
	return nil
}

// offerCodexLogin: the first time this machine connects, a Codex here that is not signed in asks for a sign-in in
// the Inbox, once.
func (d *Daemon) offerCodexLogin() {
	bin := d.codexBin()
	marker := filepath.Join(d.st.Dir, "codex-login-offered")
	if bin == "" {
		return
	}
	if _, err := os.Stat(marker); err == nil {
		return
	}
	_ = os.WriteFile(marker, nil, 0o600)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	ok, err := codex.SignedIn(ctx, bin, d.codexHome())
	cancel()
	if err != nil || ok {
		return
	}
	d.codexSignIn(bin)
}
