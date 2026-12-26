package logins

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/harness/adapters/acp"
	"example.com/app/worker/daemon/harness/adapters/codex"
)

// SignIn is one device-code sign-in in flight on this machine; runs that need it wait on it together. While any run
// waits, an expired or refused code is replaced by a fresh one in the same Inbox item.
type SignIn struct {
	ready   chan struct{}
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	dev     harness.Device
	waiters int
	over    bool
	err     error
}

func (f *SignIn) Code() harness.Device {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dev
}

func (f *SignIn) Wait(n int) {
	f.mu.Lock()
	f.waiters += n
	f.mu.Unlock()
}

func (f *SignIn) live() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.over && f.dev.Code != "" && time.Now().Before(f.dev.Expires)
}

func (f *SignIn) end(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.over, f.err = true, err
}

func (f *SignIn) waiting() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.waiters > 0
}

// Signer is one harness's own device sign-in on this machine.
type Signer struct {
	Harness  string
	Bin      string
	Home     string
	SignedIn func(ctx context.Context) (bool, error)
	Device   func(ctx context.Context, onCode func(harness.Device)) error
}

func (d *Service) Bin(name string) string {
	if b := d.bins[name]; b != "" {
		return b
	}
	a, err := adapters.Get(name)
	if err != nil || a.Binary() == "" {
		return ""
	}
	if p, err := exec.LookPath(a.Binary()); err == nil {
		return p
	}
	return ""
}

// Home is a harness's own folder on this machine, apart from the person's config.
func (d *Service) Home(name string) string { return filepath.Join(d.dir, "homes", name) }

// CodexHome is where Codex runs on this machine: the daemon's own Codex home once it is signed in, else the
// machine's own Codex sign-in ($CODEX_HOME or ~/.codex) when there is one, so a signed-in machine never asks again.
func (d *Service) CodexHome() string {
	own := d.Home("codex")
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

func (d *Service) CodexSigner() Signer {
	bin, home := d.Bin("codex"), d.CodexHome()
	return Signer{
		Harness: "codex", Bin: bin, Home: home,
		SignedIn: func(ctx context.Context) (bool, error) { return codex.SignedIn(ctx, bin, home) },
		Device:   func(ctx context.Context, f func(harness.Device)) error { return codex.DeviceLogin(ctx, bin, home, f) },
	}
}

func (d *Service) OpenCodeSigner() Signer {
	bin, home := d.Bin("opencode"), d.Home("opencode")
	return Signer{
		Harness: "opencode", Bin: bin, Home: home,
		SignedIn: func(context.Context) (bool, error) { return acp.OpenCodeSignedIn(home), nil },
		Device:   func(ctx context.Context, f func(harness.Device)) error { return acp.OpenCodeLogin(ctx, bin, home, f) },
	}
}

func (d *Service) GrokSigner() Signer {
	bin, home := d.Bin("grok-build"), d.Home("grok-build")
	return Signer{
		Harness: "grok-build", Bin: bin, Home: home,
		SignedIn: func(context.Context) (bool, error) { return acp.GrokSignedIn(home), nil },
		Device:   func(ctx context.Context, f func(harness.Device)) error { return acp.GrokLogin(ctx, bin, home, f) },
	}
}

func (d *Service) Report(ctx context.Context, l *pb.LoginReport) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := d.link.Call(ctx, &pb.Request{Params: &pb.Request_LoginReport{LoginReport: l}}); err != nil {
		d.log.Warn("login report", "err", err)
	}
}

// For returns the harness's sign-in in flight, starting one when none is.
func (d *Service) For(s Signer) *SignIn {
	d.mu.Lock()
	defer d.mu.Unlock()
	if f := d.flights[s.Harness]; f != nil {
		return f
	}
	f := &SignIn{ready: make(chan struct{}), done: make(chan struct{})}
	life := d.link.Life()
	if d.flights == nil {
		d.flights = map[string]*SignIn{}
	}
	d.flights[s.Harness] = f
	go func() {
		var err error
		for backoff := 2 * time.Second; ; backoff = min(backoff*2, 30*time.Second) {
			ctx, cancel := context.WithTimeout(life, codex.DeviceTTL+time.Minute)
			err = s.Device(ctx, func(dv harness.Device) {
				f.mu.Lock()
				f.dev = dv
				f.mu.Unlock()
				f.once.Do(func() { close(f.ready) })
				d.Report(ctx, &pb.LoginReport{Harness: s.Harness, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
			})
			cancel()
			if err == nil || errors.Is(err, harness.ErrNoDevice) || !f.waiting() || life.Err() != nil {
				break
			}
			d.log.Warn("sign-in, asking again", "harness", s.Harness, "err", err)
			select {
			case <-time.After(backoff):
			case <-life.Done():
			}
		}
		f.end(err)
		f.once.Do(func() { close(f.ready) })
		if err != nil {
			d.log.Warn("sign-in", "harness", s.Harness, "err", err)
		}
		if life.Err() == nil {
			end := &pb.LoginReport{Harness: s.Harness, Done: true, Ok: err == nil}
			if err != nil {
				end.Error = err.Error()
			} else {
				d.lookNow()
			}
			d.Report(life, end)
		}
		d.mu.Lock()
		delete(d.flights, s.Harness)
		d.mu.Unlock()
		close(f.done)
	}()
	return f
}

// OfferCodex: the first time this machine connects, a Codex here that is not signed in asks for a sign-in in
// the Inbox, once. Once Codex here is signed in, by that sign-in or the machine's own, the item clears.
func (d *Service) OfferCodex() {
	s := d.CodexSigner()
	marker := filepath.Join(d.dir, "codex-login-offered")
	// With a key in the daemon's environment Codex runs on that: nobody is asked to sign in.
	if s.Bin == "" || HasKey("codex") {
		return
	}
	prev, err := os.ReadFile(marker)
	offered := err == nil
	if offered && string(prev) == "done" {
		return
	}
	life := d.link.Life()
	ctx, cancel := context.WithTimeout(life, time.Minute)
	ok, err := s.SignedIn(ctx)
	cancel()
	switch {
	case err != nil:
		return
	case ok:
		if offered {
			d.Report(life, &pb.LoginReport{Harness: s.Harness, Done: true, Ok: true})
		}
		_ = os.WriteFile(marker, []byte("done"), 0o600)
	case !offered:
		_ = os.WriteFile(marker, nil, 0o600)
		d.For(s)
	}
}
