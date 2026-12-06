package daemon

import (
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/x509"
	"errors"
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
	"example.com/app/services/internal/common/reach"
	"example.com/app/services/internal/common/sealbox"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/daemon/coordinator"
	"example.com/app/services/internal/daemon/desktops"
	"example.com/app/services/internal/daemon/editor"
	"example.com/app/services/internal/daemon/hardware"
	"example.com/app/services/internal/daemon/host"
	"example.com/app/services/internal/daemon/logins"
	"example.com/app/services/internal/daemon/records"
	"example.com/app/services/internal/daemon/runner"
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
	// EditorCmd starts an editor's server (VS Code) for this computer's owner; empty offers none.
	EditorCmd []string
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
	// RecordsURL is a database for the records of the projects this computer hosts; empty has the daemon run its own.
	RecordsURL string
	// RecordsBin holds Postgres binaries to run in place of the pinned download.
	RecordsBin string
}

// Daemon is one machine's connection to the broker.
type Daemon struct {
	st   *State
	cfg  Config
	log  *slog.Logger
	mu   sync.Mutex
	conn *wire.Conn
	// editors are the editors this computer runs for its owner.
	editors *editor.Service
	connCh  chan struct{} // closed and replaced on each new connection
	// logins are the sign-ins on this computer; they also hold the context that ends when Run returns.
	logins *logins.Service
	// updater takes signed releases from the broker.
	updater *update.Updater
	// desks are the screens this computer runs.
	desks *desktops.Set
	// runner holds the agent runs.
	runner *runner.Runner
	// coord runs the coordinator turns of the projects this computer hosts.
	coord *coordinator.Service
	// relayed remembers the relay tokens this computer answered.
	relayed relayed
	// records is the database of the projects this computer hosts.
	records *records.Service
	// host is the project side this computer runs on those records.
	host *host.Service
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
	d := &Daemon{st: st, cfg: cfg, log: log, connCh: make(chan struct{})}
	d.logins = logins.New(st.Dir, cfg.HarnessBins, cfg.SetupPage, log, loginsHost{d})
	d.desks = desktops.New(cfg.SidecarCmd, cfg.HostScreenCmd, log, desktopsHost{d})
	d.runner = runner.New(runner.Config{
		Dir: st.Dir, WorkDir: cfg.WorkDir, Repos: cfg.Repos, HarnessBins: cfg.HarnessBins, Self: cfg.Self,
		IdleAfter: cfg.IdleAfter, Sandboxes: len(cfg.SidecarCmd) > 0, HostScreen: len(cfg.HostScreenCmd) > 0,
	}, log, d.logins, d.desks, runnerHost{d})
	d.coord = coordinator.New(coordinator.Config{
		Self: cfg.Self, HarnessBins: cfg.HarnessBins, Home: filepath.Join(st.Dir, "coordinator"), OpenGrant: d.logins.OpenGrant,
		Clones: filepath.Join(st.Dir, "project", "repos"),
	}, log)
	d.editors = d.newEditors()
	d.host = host.New(filepath.Join(st.Dir, "project"), d.call, log)
	d.host.Box = func() *ecdh.PrivateKey { return st.box }
	d.host.Sign = func(msg []byte) []byte { return ed25519.Sign(st.key, msg) }
	d.records = records.New(records.Config{Dir: filepath.Join(st.Dir, "records"), URL: cfg.RecordsURL, BinDir: cfg.RecordsBin, Opened: d.host.Open}, log)
	d.updater = update.New(st.Dir, cfg.Self, cfg.HealthAfter, log, updateHost{d})
	return d, nil
}

// Facts describes this machine to the broker.
func (d *Daemon) Facts() *pb.Machine { return Facts(d.cfg) }

// Facts is shared by pairing and hello.
func Facts(cfg Config) *pb.Machine {
	host, _ := os.Hostname()
	m := &pb.Machine{
		Name: host, Os: osName(), Arch: runtime.GOARCH, Apps: cfg.Apps, Version: common.Version, Sandbox: runner.SandboxBin() != "",
		Screen:   &pb.MachineScreen{Sandbox: len(cfg.SidecarCmd) > 0, Host: len(cfg.HostScreenCmd) > 0},
		Hardware: hardware.Info(), Editor: editor.Offered(cfg.EditorCmd),
	}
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
	d.logins.SetLife(ctx)
	// A computer that hosted a project before opens its records at once; a new host opens them with its first turn.
	if d.records.Exists() {
		d.records.Ensure(ctx)
	}
	defer d.records.Close()
	defer d.host.Close()
	defer d.editors.StopAll()
	defer d.coord.WaitClones()
	// How busy the computer is, read apart from the heartbeats that carry it.
	go hardware.Watch(ctx, 10*time.Second)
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
	d.runner.StopAll("daemon stopped")
	for _, f := range d.logins.Flights() {
		select {
		case <-f.Done():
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
	ws, _, err := websocket.Dial(dctx, reach.SocketURL(d.st.DaemonURL)+"/v1/daemon", &websocket.DialOptions{HTTPClient: &http.Client{Transport: reach.Transport(d.st.DaemonURL, tc)}}) //nolint:bodyclose // the websocket owns the response body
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
	conn.OnEvent = func(_ context.Context, ev *pb.Event) { d.onEvent(sctx, conn, ev) }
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
		// Taken in order with what follows: a message for the run that comes next must find it.
		d.runner.Start(ctx, k.RunAssigned)
	case *pb.Event_Wake:
		d.records.Ensure(d.logins.Life())
		go d.coord.RunWake(ctx, conn, k.Wake)
	case *pb.Event_RelayRequest:
		go d.relay(ctx, conn, k.RelayRequest)
	case *pb.Event_HostFrame:
		d.host.Got(ctx, k.HostFrame)
	case *pb.Event_RunInput:
		go d.runner.Input(k.RunInput)
	case *pb.Event_RunCancel:
		go d.runner.Cancel(k.RunCancel.Run, k.RunCancel.Reason)
	case *pb.Event_RunSetModel:
		go d.runner.SetModel(k.RunSetModel.Run, k.RunSetModel.Model)
	case *pb.Event_ScreenWatch:
		if k2 := d.desks.Find(desktops.Key(k.ScreenWatch.Desktop, k.ScreenWatch.Run)); k2 != nil {
			k2.SetWatch(k.ScreenWatch)
		}
	case *pb.Event_DesktopOpen:
		if strings.HasPrefix(k.DesktopOpen.Desktop, "sandbox:") || strings.HasPrefix(k.DesktopOpen.Desktop, "host:") {
			d.desks.Get(k.DesktopOpen.Desktop, "").Boot()
		}
	case *pb.Event_DesktopClose:
		if k2 := d.desks.Find(k.DesktopClose.Desktop); k2 != nil {
			go k2.Close()
		}
	case *pb.Event_RunPushBranch:
		go d.runner.PushBranch(context.WithoutCancel(ctx), k.RunPushBranch)
	case *pb.Event_DiffGet:
		go d.runner.Diff(context.WithoutCancel(ctx), k.DiffGet)
	case *pb.Event_DaemonUpdate:
		go d.updater.Offer(d.logins.Life(), k.DaemonUpdate)
	case *pb.Event_CapabilityRun:
		go d.capabilityRun(context.WithoutCancel(ctx), k.CapabilityRun)
	case *pb.Event_ClaudeSetup:
		d.logins.OnClaudeSetup(k.ClaudeSetup)
	case *pb.Event_LoginRun:
		d.logins.OnRun(k.LoginRun)
	case *pb.Event_LoginRenew:
		d.logins.OnRenew(k.LoginRenew)
	case *pb.Event_LoginUpdated:
		d.logins.OnUpdated(k.LoginUpdated)
	case *pb.Event_LoginSeal:
		d.logins.OnSeal(k.LoginSeal)
	case *pb.Event_LoginKeep:
		d.logins.OnKeep(k.LoginKeep)
	case *pb.Event_ModelsProbe:
		go d.logins.OnModelsProbe(d.logins.Life(), k.ModelsProbe)
	case *pb.Event_EditorStart:
		d.editors.Start(ctx, k.EditorStart)
	case *pb.Event_EditorDial:
		d.editors.Dial(ctx, k.EditorDial)
	case *pb.Event_EditorStop:
		go d.editors.Stop(k.EditorStop.Session)
	case *pb.Event_ScreenInput:
		if k2 := d.desks.Find(desktops.Key(k.ScreenInput.Desktop, k.ScreenInput.Run)); k2 != nil {
			go k2.Input(k.ScreenInput)
		}
	}
}

func (d *Daemon) hello(ctx context.Context, conn *wire.Conn, nonce string) {
	res, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{
		Signature: d.st.sign(nonce), Version: common.Version, Facts: d.Facts(),
		BoxKey: d.st.box.PublicKey().Bytes(), BoxSig: sealbox.SignKey(d.st.key, d.st.box.PublicKey().Bytes()),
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
	// The broker knows no editor from before this connection.
	d.editors.StopAll()
	d.mu.Lock()
	d.conn = conn
	close(d.connCh)
	d.connCh = make(chan struct{})
	d.mu.Unlock()
	d.log.Info("connected", "machine", d.st.MachineID, "version", common.Version)
	d.updater.MarkHealthy()
	go d.logins.OfferCodex()
	go d.host.Hello(ctx)
	go d.heartbeat(ctx, conn, every)
}

func (d *Daemon) heartbeat(ctx context.Context, conn *wire.Conn, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: d.runner.IDs(), Load: hardware.Load()}}}); err != nil {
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

// ErrUpdated is what Run returns once a new version took over.
var ErrUpdated = update.ErrUpdated

// updateHost is what the updater needs from the daemon.
type updateHost struct{ d *Daemon }

func (h updateHost) HTTPClient() (*http.Client, string, error) { return h.d.httpClient() }

func (h updateHost) Busy() int { return h.d.runner.Count() + h.d.coord.Count() }

// desktopsHost is what desktops need from the daemon.
type desktopsHost struct{ d *Daemon }

func (h desktopsHost) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return h.d.call(ctx, req)
}

func (h desktopsHost) Life() context.Context { return h.d.logins.Life() }

// loginsHost is what sign-ins need from the daemon.
type loginsHost struct{ d *Daemon }

func (h loginsHost) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return h.d.call(ctx, req)
}

func (h loginsHost) Box() *ecdh.PrivateKey          { return h.d.st.box }
func (h loginsHost) CA() (*x509.Certificate, error) { return h.d.st.caCert() }
func (h loginsHost) CheckToken(token string, call []byte) error {
	_, err := h.d.checkToken(token, call)
	return err
}

// runnerHost is what runs need from the daemon.
type runnerHost struct{ d *Daemon }

func (h runnerHost) Call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return h.d.call(ctx, req)
}

func (h runnerHost) HTTPClient() (*http.Client, string, error) { return h.d.httpClient() }

// httpClient talks to the broker's daemon port with this machine's certificate.
func (d *Daemon) httpClient() (*http.Client, string, error) {
	tc, err := d.st.tlsConfig()
	if err != nil {
		return nil, "", err
	}
	return &http.Client{Transport: reach.Transport(d.st.DaemonURL, tc), Timeout: 10 * time.Minute}, reach.Base(d.st.DaemonURL), nil
}
