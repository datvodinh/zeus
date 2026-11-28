package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/daemon/update"
	"example.com/app/services/internal/harness"
)

// Config is how this machine runs work.
type Config struct {
	// WorkDir holds one folder per thread when the run has no repo.
	WorkDir string
	// Repos are named checkouts the broker can place code threads in.
	Repos map[string]string
	// Apps this computer can drive (computer role).
	Apps []string
	// HarnessBins overrides harness executables, e.g. claude-code=/opt/claude.
	HarnessBins map[string]string
	// SidecarCmd starts the sandbox sidecar for computer-use runs.
	SidecarCmd []string
	// HostScreenCmd starts the sidecar on this computer's real screen; empty keeps the real screen out of reach.
	HostScreenCmd []string
	// Self is this executable, used for the hook and MCP helper subcommands.
	Self string
	// IdleAfter closes a session's process after its last turn (a later message resumes it).
	IdleAfter time.Duration
	// SetupPage is how long one Claude sign-in page waits for its code before a fresh page replaces it.
	SetupPage time.Duration
	// Commands this capability node answers.
	Commands []Command
	// HealthAfter is how long a new version has to connect before it is rolled back.
	HealthAfter time.Duration
}

// Daemon is one machine's connection to the broker.
type Daemon struct {
	st     *State
	cfg    Config
	log    *slog.Logger
	mu     sync.Mutex
	conn   *wire.Conn
	runs   map[string]*run
	connCh chan struct{} // closed and replaced on each new connection
	// loginMu guards logins, the device-code sign-ins in flight per harness.
	loginMu sync.Mutex
	logins  map[string]*signIn
	// setup is the one-time Claude token setup running here, if any (guarded by loginMu).
	setup *claudeSetup
	// appSignins are the sign-ins the app started that run here, by login id (guarded by signinMu).
	appSignins map[string]*appSignin
	// loginWatch wakes runs waiting for a shared sign-in when it changes (guarded by signinMu).
	loginWatch map[string]chan struct{}
	// probing marks harnesses whose model list is being read (guarded by loginMu).
	probing map[string]bool
	// life ends when Run returns; sign-ins run under it.
	life context.Context
	// updater takes signed releases from the broker.
	updater *update.Updater
	// deskMu guards desks, the sandbox desktops by id.
	deskMu sync.Mutex
	desks  map[string]*desktop
}

// New prepares a paired daemon.
func New(st *State, cfg Config, log *slog.Logger) (*Daemon, error) {
	if !st.Paired() {
		return nil, errors.New("this machine is not paired yet; run the pair command from the app first")
	}
	if cfg.Self == "" {
		cfg.Self, _ = os.Executable()
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = filepath.Join(st.Dir, "work")
	}
	if cfg.IdleAfter == 0 {
		cfg.IdleAfter = 10 * time.Minute
	}
	if cfg.SetupPage == 0 {
		cfg.SetupPage = 30 * time.Minute
	}
	if cfg.HealthAfter == 0 {
		cfg.HealthAfter = time.Minute
	}
	d := &Daemon{st: st, cfg: cfg, log: log, runs: map[string]*run{}, connCh: make(chan struct{})}
	d.updater = update.New(st.Dir, cfg.Self, cfg.HealthAfter, log, updateHost{d})
	return d, nil
}

// Facts describes this machine to the broker.
func (d *Daemon) Facts() *pb.Machine { return Facts(d.cfg) }

// Facts is shared by pairing and hello.
func Facts(cfg Config) *pb.Machine {
	host, _ := os.Hostname()
	m := &pb.Machine{Name: host, Os: osName(), Arch: runtime.GOARCH, Apps: cfg.Apps, Version: common.Version, Sandbox: sandboxBin() != "",
		Screen: &pb.MachineScreen{Sandbox: len(cfg.SidecarCmd) > 0, Host: len(cfg.HostScreenCmd) > 0}}
	for _, n := range harness.Names() {
		a, _ := harness.Get(n)
		if bin := cfg.HarnessBins[n]; bin != "" {
			m.Harnesses = append(m.Harnesses, n)
		} else if a.Binary() == "" {
			// Built into the daemon; the computer-use agent needs a screen to drive.
			if n != "computer-use" || len(cfg.SidecarCmd) > 0 {
				m.Harnesses = append(m.Harnesses, n)
			}
		} else if _, err := exec.LookPath(a.Binary()); err == nil {
			m.Harnesses = append(m.Harnesses, n)
		}
	}
	for name := range cfg.Repos {
		m.Repos = append(m.Repos, name)
	}
	sort.Strings(m.Repos)
	for _, c := range cfg.Commands {
		m.Commands = append(m.Commands, c.spec())
	}
	return m
}

func osName() string {
	if runtime.GOOS == "darwin" {
		return "macos"
	}
	return runtime.GOOS
}

// Run keeps the broker connection up until ctx ends, or returns ErrUpdated once a new version took over.
func (d *Daemon) Run(ctx context.Context) error {
	d.loginMu.Lock()
	d.life = ctx
	d.loginMu.Unlock()
	backoff := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		var next *update.Release
		err := d.session(ctx, &next)
		if ctx.Err() != nil {
			break
		}
		if next != nil {
			terr := d.updater.Trial(ctx, *next)
			if errors.Is(terr, ErrUpdated) {
				return ErrUpdated
			}
			if terr != nil {
				d.log.Error("update", "err", terr)
			}
			d.updater.Reset()
			continue
		}
		if time.Since(start) > time.Minute {
			backoff = time.Second
		}
		d.log.Warn("broker connection ended", "err", err, "retry_in", backoff)
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
	d.mu.Lock()
	for _, r := range d.runs {
		r.stop("daemon stopped")
	}
	d.mu.Unlock()
	d.loginMu.Lock()
	var flights []*signIn
	for _, f := range d.logins {
		flights = append(flights, f)
	}
	d.loginMu.Unlock()
	for _, f := range flights {
		select {
		case <-f.done:
		case <-time.After(5 * time.Second):
		}
	}
	return nil
}

func (d *Daemon) session(ctx context.Context, next **update.Release) error {
	tc, err := d.st.tlsConfig()
	if err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	ws, _, err := websocket.Dial(dctx, wsURL(d.st.DaemonURL)+"/v1/daemon", &websocket.DialOptions{HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}})
	cancel()
	if err != nil {
		return err
	}
	conn := wire.New(ws)
	sctx, stop := context.WithCancel(ctx)
	defer stop()
	got := make(chan update.Release, 1)
	go func() {
		select {
		case u := <-d.updater.Ready():
			got <- u
			stop()
		case <-sctx.Done():
		}
	}()
	conn.OnEvent = func(ectx context.Context, ev *pb.Event) { d.onEvent(sctx, conn, ev) }
	conn.OnRequest = func(context.Context, *pb.Request) (*pb.Response, error) {
		return nil, wire.Errf("forbidden", "the daemon takes no requests")
	}
	err = conn.Serve(sctx)
	d.mu.Lock()
	if d.conn == conn {
		d.conn = nil
	}
	d.mu.Unlock()
	select {
	case u := <-got:
		*next = &u
		conn.Close("updating")
	default:
	}
	return err
}

// call sends a request on the current connection, waiting for one if the broker is away.
func (d *Daemon) call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	for {
		d.mu.Lock()
		c, ch := d.conn, d.connCh
		d.mu.Unlock()
		if c != nil {
			res, err := c.Call(ctx, req)
			var we *wire.Error
			if err == nil || errors.As(err, &we) || ctx.Err() != nil {
				return res, err
			}
			// Connection dropped mid-call: wait for the next one and retry.
		}
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (d *Daemon) onEvent(ctx context.Context, conn *wire.Conn, ev *pb.Event) {
	switch k := ev.Kind.(type) {
	case *pb.Event_Challenge:
		go d.hello(ctx, conn, k.Challenge.Nonce)
	case *pb.Event_RunAssigned:
		go d.startRun(ctx, k.RunAssigned)
	case *pb.Event_RunInput:
		if r := d.run(k.RunInput.Run); r != nil {
			go r.input(k.RunInput.Text, k.RunInput.Trust, k.RunInput.Steer)
		}
	case *pb.Event_RunCancel:
		if r := d.run(k.RunCancel.Run); r != nil {
			go r.stop(k.RunCancel.Reason)
		}
	case *pb.Event_RunSetModel:
		if r := d.run(k.RunSetModel.Run); r != nil {
			go r.setModel(k.RunSetModel.Model)
		}
	case *pb.Event_ScreenWatch:
		if k2 := d.findDesktop(deskKey(k.ScreenWatch.Desktop, k.ScreenWatch.Run)); k2 != nil {
			k2.setWatch(k.ScreenWatch)
		}
	case *pb.Event_DesktopOpen:
		if strings.HasPrefix(k.DesktopOpen.Desktop, "sandbox:") || strings.HasPrefix(k.DesktopOpen.Desktop, "host:") {
			d.desktop(k.DesktopOpen.Desktop, "").boot()
		}
	case *pb.Event_DesktopClose:
		if k2 := d.findDesktop(k.DesktopClose.Desktop); k2 != nil {
			go k2.close()
		}
	case *pb.Event_RunPushBranch:
		if r := d.run(k.RunPushBranch.Run); r != nil {
			go r.pushBranch(context.WithoutCancel(ctx), k.RunPushBranch)
		}
	case *pb.Event_DaemonUpdate:
		go d.updater.Offer(d.lifeCtx(), k.DaemonUpdate)
	case *pb.Event_CapabilityRun:
		go d.capabilityRun(context.WithoutCancel(ctx), k.CapabilityRun)
	case *pb.Event_ClaudeSetup:
		d.onClaudeSetup(k.ClaudeSetup)
	case *pb.Event_LoginRun:
		d.onLoginRun(k.LoginRun)
	case *pb.Event_LoginRenew:
		d.onLoginRenew(k.LoginRenew)
	case *pb.Event_LoginUpdated:
		d.onLoginUpdated(k.LoginUpdated)
	case *pb.Event_ModelsProbe:
		go d.onModelsProbe(d.lifeCtx(), k.ModelsProbe)
	case *pb.Event_ScreenInput:
		if k2 := d.findDesktop(deskKey(k.ScreenInput.Desktop, k.ScreenInput.Run)); k2 != nil {
			go k2.input(k.ScreenInput)
		}
	}
}

func (d *Daemon) run(id string) *run {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.runs[id]
}

func (d *Daemon) hello(ctx context.Context, conn *wire.Conn, nonce string) {
	res, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{
		Signature: d.st.sign(nonce), Version: common.Version, Facts: d.Facts(),
	}}})
	if err != nil {
		d.log.Error("hello refused", "err", err)
		conn.Close("hello refused")
		return
	}
	h := res.GetHello()
	if h != nil && h.CertPem != "" {
		_ = d.st.save(h.CertPem, "")
	}
	every := 15 * time.Second
	if h != nil && h.HeartbeatS > 0 {
		every = time.Duration(h.HeartbeatS) * time.Second
	}
	d.mu.Lock()
	d.conn = conn
	close(d.connCh)
	d.connCh = make(chan struct{})
	d.mu.Unlock()
	d.log.Info("connected", "machine", d.st.MachineID, "version", common.Version)
	d.updater.MarkHealthy()
	go d.offerCodexLogin()
	go d.heartbeat(ctx, conn, every)
}

func (d *Daemon) heartbeat(ctx context.Context, conn *wire.Conn, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		d.mu.Lock()
		var ids []string
		for id := range d.runs {
			ids = append(ids, id)
		}
		d.mu.Unlock()
		if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: ids}}}); err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-conn.Closed():
			return
		case <-t.C:
		}
	}
}

func (d *Daemon) startRun(ctx context.Context, a *pb.RunAssigned) {
	d.mu.Lock()
	if _, ok := d.runs[a.Run.Id]; ok {
		d.mu.Unlock()
		return
	}
	r := newRun(d, a)
	d.runs[a.Run.Id] = r
	d.mu.Unlock()
	err := r.start(ctx)
	if err != nil {
		d.log.Error("run failed to start", "run", a.Run.Id, "err", err)
		r.finish(ctx, "failed", fmt.Sprintf("could not start %s: %v", a.Run.Harness, err))
	}
}

func (d *Daemon) forget(id string) {
	d.mu.Lock()
	delete(d.runs, id)
	d.mu.Unlock()
}

func (d *Daemon) lifeCtx() context.Context {
	d.loginMu.Lock()
	defer d.loginMu.Unlock()
	if d.life == nil {
		return context.Background()
	}
	return d.life
}

// ErrUpdated is what Run returns once a new version took over.
var ErrUpdated = update.ErrUpdated

// updateHost is what the updater needs from the daemon.
type updateHost struct{ d *Daemon }

func (h updateHost) HTTPClient() (*http.Client, string, error) { return h.d.httpClient() }

func (h updateHost) Busy() int {
	h.d.mu.Lock()
	defer h.d.mu.Unlock()
	return len(h.d.runs)
}
