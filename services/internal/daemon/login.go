package daemon

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/acp"
	"example.com/app/services/internal/harness/adapters/codex"
)

// signIn is one device-code sign-in in flight on this machine; runs that need it wait on it together. While any run
// waits, an expired or refused code is replaced by a fresh one in the same Inbox item.
type signIn struct {
	ready   chan struct{}
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	dev     harness.Device
	waiters int
	err     error
}

func (f *signIn) code() harness.Device {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dev
}

func (f *signIn) wait(n int) {
	f.mu.Lock()
	f.waiters += n
	f.mu.Unlock()
}

func (f *signIn) waiting() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.waiters > 0
}

// signer is one harness's ChatGPT sign-in on this machine.
type signer struct {
	harness  string
	bin      string
	home     string
	signedIn func(ctx context.Context) (bool, error)
	device   func(ctx context.Context, onCode func(harness.Device)) error
}

func (d *Daemon) harnessBin(name string) string {
	if b := d.cfg.HarnessBins[name]; b != "" {
		return b
	}
	a, err := harness.Get(name)
	if err != nil || a.Binary() == "" {
		return ""
	}
	if p, err := exec.LookPath(a.Binary()); err == nil {
		return p
	}
	return ""
}

// home is a harness's own folder on this machine, apart from the person's config.
func (d *Daemon) home(name string) string { return filepath.Join(d.st.Dir, "homes", name) }

// codexHome is where Codex runs on this machine: the daemon's own Codex home once it is signed in, else the
// machine's own Codex sign-in ($CODEX_HOME or ~/.codex) when there is one, so a signed-in machine never asks again.
func (d *Daemon) codexHome() string {
	own := d.home("codex")
	if signedInHome(own) {
		return own
	}
	machine := os.Getenv("CODEX_HOME")
	if machine == "" {
		if h, err := os.UserHomeDir(); err == nil {
			machine = filepath.Join(h, ".codex")
		}
	}
	if machine != "" && signedInHome(machine) {
		return machine
	}
	return own
}

func signedInHome(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "auth.json"))
	return err == nil && st.Size() > 0
}

func (d *Daemon) codexSigner() signer {
	bin, home := d.harnessBin("codex"), d.codexHome()
	return signer{harness: "codex", bin: bin, home: home,
		signedIn: func(ctx context.Context) (bool, error) { return codex.SignedIn(ctx, bin, home) },
		device:   func(ctx context.Context, f func(harness.Device)) error { return codex.DeviceLogin(ctx, bin, home, f) }}
}

func (d *Daemon) openCodeSigner() signer {
	bin, home := d.harnessBin("opencode"), d.home("opencode")
	return signer{harness: "opencode", bin: bin, home: home,
		signedIn: func(context.Context) (bool, error) { return acp.OpenCodeSignedIn(home), nil },
		device:   func(ctx context.Context, f func(harness.Device)) error { return acp.OpenCodeLogin(ctx, bin, home, f) }}
}

func (d *Daemon) grokSigner() signer {
	bin, home := d.harnessBin("grok-build"), d.home("grok-build")
	return signer{harness: "grok-build", bin: bin, home: home,
		signedIn: func(context.Context) (bool, error) { return acp.GrokSignedIn(home), nil },
		device:   func(ctx context.Context, f func(harness.Device)) error { return acp.GrokLogin(ctx, bin, home, f) }}
}

func (d *Daemon) report(ctx context.Context, l *pb.LoginReport) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := d.call(ctx, &pb.Request{Params: &pb.Request_LoginReport{LoginReport: l}}); err != nil {
		d.log.Warn("login report", "err", err)
	}
}

// signInFor returns the harness's sign-in in flight, starting one when none is.
func (d *Daemon) signInFor(s signer) *signIn {
	d.loginMu.Lock()
	defer d.loginMu.Unlock()
	if f := d.logins[s.harness]; f != nil {
		return f
	}
	f := &signIn{ready: make(chan struct{}), done: make(chan struct{})}
	life := d.life
	if life == nil {
		life = context.Background()
	}
	if d.logins == nil {
		d.logins = map[string]*signIn{}
	}
	d.logins[s.harness] = f
	go func() {
		var err error
		for backoff := 2 * time.Second; ; backoff = min(backoff*2, 30*time.Second) {
			ctx, cancel := context.WithTimeout(life, codex.DeviceTTL+time.Minute)
			err = s.device(ctx, func(dv harness.Device) {
				f.mu.Lock()
				f.dev = dv
				f.mu.Unlock()
				f.once.Do(func() { close(f.ready) })
				d.report(ctx, &pb.LoginReport{Harness: s.harness, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
			})
			cancel()
			if err == nil || errors.Is(err, harness.ErrNoDevice) || !f.waiting() || life.Err() != nil {
				break
			}
			d.log.Warn("sign-in, asking again", "harness", s.harness, "err", err)
			select {
			case <-time.After(backoff):
			case <-life.Done():
			}
		}
		f.err = err
		f.once.Do(func() { close(f.ready) })
		if err != nil {
			d.log.Warn("sign-in", "harness", s.harness, "err", err)
		}
		if life.Err() == nil {
			d.report(life, &pb.LoginReport{Harness: s.harness, Done: true, Ok: err == nil})
		}
		d.loginMu.Lock()
		delete(d.logins, s.harness)
		d.loginMu.Unlock()
		close(f.done)
	}()
	return f
}

// ensureLogin holds a run until the harness is signed in to ChatGPT on this machine; the code waits in the Inbox.
// Only stopping the run gives up; ErrNoDevice says the harness cannot sign in here at all.
func (r *run) ensureLogin(ctx context.Context, s signer) error {
	if s.bin == "" {
		return errors.New(s.harness + " is not installed on this computer")
	}
	for {
		ok, err := s.signedIn(ctx)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if err := r.waitSignIn(ctx, s.harness, r.d.signInFor(s)); err != nil {
			return err
		}
	}
}

func (r *run) waitSignIn(ctx context.Context, name string, f *signIn) error {
	f.wait(1)
	defer f.wait(-1)
	select {
	case <-f.ready:
	case <-r.halt:
		return errors.New("stopped")
	}
	if dv := f.code(); dv.Code != "" {
		r.d.report(ctx, &pb.LoginReport{Harness: name, Run: r.id, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
	}
	select {
	case <-f.done:
	case <-r.halt:
		return errors.New("stopped")
	}
	if errors.Is(f.err, harness.ErrNoDevice) {
		return f.err
	}
	if f.err != nil {
		select {
		case <-time.After(2 * time.Second):
		case <-r.halt:
			return errors.New("stopped")
		}
	}
	return nil
}

// offerCodexLogin: the first time this machine connects, a Codex here that is not signed in asks for a sign-in in
// the Inbox, once. Once Codex here is signed in, by that sign-in or the machine's own, the item clears.
func (d *Daemon) offerCodexLogin() {
	s := d.codexSigner()
	marker := filepath.Join(d.st.Dir, "codex-login-offered")
	if s.bin == "" {
		return
	}
	prev, err := os.ReadFile(marker)
	offered := err == nil
	if offered && string(prev) == "done" {
		return
	}
	d.loginMu.Lock()
	life := d.life
	d.loginMu.Unlock()
	if life == nil {
		life = context.Background()
	}
	ctx, cancel := context.WithTimeout(life, time.Minute)
	ok, err := s.signedIn(ctx)
	cancel()
	switch {
	case err != nil:
		return
	case ok:
		if offered {
			d.report(life, &pb.LoginReport{Harness: s.harness, Done: true, Ok: true})
		}
		_ = os.WriteFile(marker, []byte("done"), 0o600)
	case !offered:
		_ = os.WriteFile(marker, nil, 0o600)
		d.signInFor(s)
	}
}

// openCodeChatGPT: an OpenCode run on an OpenAI model uses this machine's ChatGPT sign-in through OpenCode. Where
// that sign-in cannot work it is marked unavailable and the run takes the provider API key instead.
func (r *run) openCodeChatGPT(ctx context.Context, env map[string]string) error {
	s := r.d.openCodeSigner()
	unavailable := filepath.Join(s.home, "chatgpt-unavailable")
	if _, err := os.Stat(unavailable); err != nil {
		err := r.ensureLogin(ctx, s)
		if err == nil || !errors.Is(err, harness.ErrNoDevice) {
			return err
		}
		r.d.log.Warn("opencode chatgpt sign-in unavailable", "err", err)
		_ = os.MkdirAll(s.home, 0o700)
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
