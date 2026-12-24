package daemon

import (
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common"
	"example.com/app/shared/common/reach"
	"example.com/app/shared/common/sealbox"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents"
	"example.com/app/worker/daemon/bucket"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/editor"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/host"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/logins"
	"example.com/app/worker/daemon/records"
	"example.com/app/worker/daemon/remote"
	"example.com/app/worker/daemon/runner"
	"example.com/app/worker/daemon/settings"
	"example.com/app/worker/daemon/snapshots"
	"example.com/app/worker/daemon/update"
	"example.com/app/worker/daemon/utils/hardware"
	"example.com/app/worker/daemon/utils/keystore"
	"example.com/app/worker/daemon/workplace"
)

// HealthAfter is less than the minute after which the threads of a computer that is away go on somewhere else, so that the
// last version is back before that when a new one does not connect.
const HealthAfter = 45 * time.Second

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
	// Local is what the flags say of the settings a person may also choose on this computer's page.
	Local settings.Local
	// Self is this executable, used for the hook and MCP helper subcommands.
	Self string
	// SignInLook is how often the daemon looks at which of its agents are signed in. Default one minute.
	SignInLook time.Duration
	// Commands this capability node answers.
	Commands []Command
	// HealthAfter is how long a new version has to connect before it is rolled back.
	HealthAfter time.Duration
	// RecordsURL is a database for the records of the projects this computer hosts; empty has the daemon run its own.
	RecordsURL string
	// RecordsBin holds Postgres binaries to run in place of the pinned download.
	RecordsBin string
	// Rclone is the rclone that mounts the projects' assets in place of the pinned download ("off": no mount), and
	// RcloneDir where the download is kept (<state>/bin when empty).
	Rclone, RcloneDir string
	// Service is the service manager that runs this daemon (launchd, systemd, task), or empty when none does.
	Service string
	// RemoteHelper is the capture helper and RemoteSunshine the encoder it starts; with no helper this computer has
	// no remote desktop.
	RemoteHelper, RemoteSunshine string
}

// Daemon is one machine's connection to the broker. It is a facade: it composes the parts below, hands each the
// same Link, and routes every broker event to the part that owns it (onEvent). Parts never reach each other.
type Daemon struct {
	// Link is the broker connection every part shares: Call, HTTPClient, Life.
	*link.Link

	st  *State
	cfg Config
	log *slog.Logger
	// editors are the editors this computer runs for its owner.
	editors *editor.Service
	// logins are the sign-ins on this computer; they also hold the context that ends when Run returns.
	logins *logins.Service
	// updater takes signed releases from the broker.
	updater *update.Updater
	// desks are the screens this computer runs.
	desks *desktops.Set
	// places are what the agents have on this computer. agents are those that go on when this daemon ends, runner holds
	// the runs of the others.
	places *workplace.Places
	agents *agents.Service
	runner *runner.Runner
	// coord runs the coordinator turns of the projects this computer hosts.
	coord *coordinator.Service
	// relayed remembers the relay tokens this computer answered.
	relayed relayed
	// records is the database of the projects this computer hosts.
	records *records.Service
	// host is the project side this computer runs on those records.
	host *host.Service
	// mount keeps the workspace's assets mounted from the broker's bucket.
	mount *bucket.Mount
	// setup is the Finish setup list it sends with its facts and heartbeats.
	setup finishSetup
	// remote is the remote desktop (nil without a capture helper); remoteReady says its first still went up.
	remote      *remote.Remote
	remoteReady atomic.Bool
	// snaps takes the pictures of this computer's own screen while the broker has them on.
	snaps *snapshots.Service
	// settings are what you set for this computer on its page.
	settings *settings.Service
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
	if cfg.SignInLook == 0 {
		cfg.SignInLook = time.Minute
	}
	if cfg.HealthAfter == 0 {
		cfg.HealthAfter = HealthAfter
	}
	d := &Daemon{Link: link.New(st.DaemonURL, st.tlsConfig), st: st, cfg: cfg, log: log}
	d.settings = d.newSettings()
	d.logins = logins.New(st.Dir, cfg.HarnessBins, log, d.Link)
	d.desks = desktops.New(desktops.Config{Dir: filepath.Join(st.Dir, "desks"), Keep: []string{cfg.Self, "desk", "--dir"}, Sandbox: d.settings.Sidecar, Host: cfg.HostScreenCmd}, log, d.Link)
	d.mount = d.newMount()
	keys := &bucket.Store{M: d.mount, Machine: st.MachineID}
	d.coord = coordinator.New(coordinator.Config{
		Self: cfg.Self, HarnessBins: cfg.HarnessBins, Home: filepath.Join(st.Dir, "coordinator"),
		Clones: filepath.Join(st.Dir, "project", "repos"),
	}, log, d.Link)
	d.places = workplace.New(workplace.Config{
		Dir: st.Dir, WorkDir: cfg.WorkDir, Repos: d.settings.Checkouts, HarnessBins: cfg.HarnessBins, Self: cfg.Self,
		Sandboxes: func() bool { return len(d.settings.Sidecar()) > 0 }, HostScreen: len(cfg.HostScreenCmd) > 0, Assets: d.assetsFolder, Stage: keys.StageFile,
		Coordinator: d.coord,
	}, log, d.logins, d.desks, d.Link)
	onTurn := func(thread string) { d.editors.TurnChanged(thread) }
	d.agents = agents.New(agents.Config{Dir: st.Dir, Self: cfg.Self, IdleAfter: d.settings.Idle, OnTurn: onTurn}, log, d.places, d.Link)
	d.runner = runner.New(runner.Config{IdleAfter: d.settings.Idle, OnTurn: onTurn}, log, d.places, d.Link)
	d.editors = d.newEditors()
	d.host = host.New(filepath.Join(st.Dir, "project"), d.Call, log)
	d.host.Kept = func(project string) { d.coord.KeepClone(project, time.Now()) }
	d.host.Box = func() *ecdh.PrivateKey { return st.box }
	d.host.Sign = func(msg []byte) []byte { return ed25519.Sign(st.key, msg) }
	d.host.Assets = keys
	d.records = records.New(records.Config{Dir: filepath.Join(st.Dir, "records"), URL: cfg.RecordsURL, BinDir: cfg.RecordsBin, Opened: d.host.Open}, log)
	d.updater = update.New(st.Dir, cfg.Self, cfg.HealthAfter, log, d.Link, d.held)
	d.updater.UnderService = cfg.Service != ""
	d.remote = d.newRemote()
	d.snaps = d.newSnapshots()
	return d, nil
}

// Facts is shared by pairing and hello.
func Facts(cfg Config) *pb.Machine {
	host, _ := os.Hostname()
	m := &pb.Machine{
		Name: host, Os: osName(), Arch: runtime.GOARCH, Apps: cfg.Apps, Version: common.Version, Sandbox: doors.SandboxBin() != "",
		Screen:   &pb.MachineScreen{Sandbox: len(cfg.SidecarCmd) > 0, Host: len(cfg.HostScreenCmd) > 0, Remote: remoteFacts(cfg), Snapshots: snapshotFacts()},
		Hardware: hardware.Info(), Editor: editor.Offered(cfg.Local.Editor), Agents: os.Getenv("AGENT_CORE") != "0", AllAgents: os.Getenv("AGENT_CORE") != "0",
	}
	for _, n := range adapters.Names() {
		a, _ := adapters.Get(n)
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

// Run keeps the broker connection up until ctx ends, or returns ErrUpdated once a new version took over (ErrRestart
// under a service manager, which starts the new version).
func (d *Daemon) Run(ctx context.Context) error {
	d.SetLife(ctx)
	// A computer that hosted a project before opens its records at once; a new host opens them with its first turn.
	if d.records.Exists() {
		d.records.Ensure(ctx)
	}
	defer d.records.Close()
	defer d.host.Close()
	defer d.editors.StopAll()
	defer d.coord.Wait()
	if d.remote != nil {
		defer d.remote.Off()
	}
	defer d.snaps.Off()
	// How busy the computer is, read apart from the heartbeats that carry it.
	go hardware.Watch(ctx, 10*time.Second)
	go d.logins.WatchFound(ctx, func() []string { return d.Facts().Harnesses }, d.cfg.SignInLook)
	d.setup.look(d.cfg)
	go d.setup.watch(ctx, d.cfg, time.Hour)
	go d.settings.Watch(ctx, time.Hour)
	if d.cfg.Rclone != "off" {
		go d.mount.Run(ctx)
	}
	defer d.agents.Close()
	if err := d.openAgents(ctx); err != nil && update.OnTrial() {
		return err // the last version has them again
	}
	backoff := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		var next *update.Release
		err := d.session(ctx, &next)
		if ctx.Err() != nil {
			break
		}
		if next != nil {
			d.agents.Close() // the new version goes on with them
			terr := d.updater.Trial(ctx, *next)
			if errors.Is(terr, ErrUpdated) || errors.Is(terr, ErrRestart) {
				return terr
			}
			_ = d.openAgents(ctx)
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
	d.Dropped(conn)
	// Off may have been said while the computer was away; the broker says on again after the next hello.
	d.snaps.Off()
	select {
	case u := <-got:
		*next = &u
		conn.Close("updating")
	default:
	}
	return err
}

func (d *Daemon) onEvent(ctx context.Context, conn *wire.Conn, ev *pb.Event) {
	switch k := ev.Kind.(type) {
	case *pb.Event_Challenge:
		go d.hello(ctx, conn, k.Challenge.Nonce)
	case *pb.Event_RunAssigned:
		// Taken in order with what follows: a message for the run that comes next must find it.
		if k.RunAssigned.Agent != nil {
			d.agents.Assigned(k.RunAssigned)
		} else {
			d.runner.Start(ctx, k.RunAssigned)
		}
	case *pb.Event_Wake:
		d.records.Ensure(d.Life())
		d.coord.Take(d.Life(), k.Wake)
	case *pb.Event_RelayRequest:
		go d.relay(k.RelayRequest)
	case *pb.Event_HostFrame:
		d.host.Got(ctx, k.HostFrame)
	case *pb.Event_RunInput:
		if !d.agents.Input(k.RunInput) {
			go d.runner.Input(k.RunInput)
		}
	case *pb.Event_RunCancel:
		if !d.agents.Cancel(k.RunCancel.Run, k.RunCancel.Reason) {
			go d.runner.Cancel(k.RunCancel.Run, k.RunCancel.Reason)
		}
	case *pb.Event_RunSetModel:
		go d.runner.SetModel(k.RunSetModel.Run, k.RunSetModel.Model)
	case *pb.Event_RemoteSwitch:
		d.remoteSwitch(k.RemoteSwitch.On)
	case *pb.Event_MachineSettings:
		d.settings.Take(ctx, k.MachineSettings)
	case *pb.Event_SnapshotSwitch:
		if k.SnapshotSwitch.On {
			d.snaps.On()
		} else {
			d.snaps.Off()
		}
	case *pb.Event_ScreenWatch:
		if isRemote(k.ScreenWatch.Desktop) {
			go d.remoteWatch(d.Life(), k.ScreenWatch)
			return
		}
		if k2 := d.desks.Find(desktops.Key(k.ScreenWatch.Desktop, k.ScreenWatch.Run)); k2 != nil {
			k2.SetWatch(k.ScreenWatch)
		}
	case *pb.Event_DesktopOpen:
		if strings.HasPrefix(k.DesktopOpen.Desktop, "host:") {
			d.desks.Get(k.DesktopOpen.Desktop, "").Boot()
		}
	case *pb.Event_DesktopClose:
		if k2 := d.desks.Find(k.DesktopClose.Desktop); k2 != nil {
			go k2.Close()
		}
	case *pb.Event_RunPushBranch:
		go d.pushBranch(context.WithoutCancel(ctx), k.RunPushBranch)
	case *pb.Event_DiffGet:
		go d.places.Diff(context.WithoutCancel(ctx), k.DiffGet)
	case *pb.Event_DaemonUpdate:
		go d.updater.Offer(d.Life(), k.DaemonUpdate)
	case *pb.Event_CapabilityRun:
		go d.capabilityRun(context.WithoutCancel(ctx), k.CapabilityRun)
	case *pb.Event_ModelsProbe:
		go d.logins.OnModelsProbe(d.Life(), k.ModelsProbe)
	case *pb.Event_EditorStart:
		d.editors.Start(ctx, k.EditorStart)
	case *pb.Event_EditorDial:
		d.editors.Dial(ctx, k.EditorDial)
	case *pb.Event_EditorStop:
		go d.editors.Stop(k.EditorStop.Session)
	case *pb.Event_ProjectForget:
		go d.forget(k.ProjectForget.GetProject())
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
	d.Connected(conn)
	d.online()
	d.log.Info("connected", "machine", d.st.MachineID, "version", common.Version)
	if d.updater.MarkHealthy() {
		if gone, err := keystore.Settle(d.st.Dir); err != nil {
			d.log.Warn("key files kept", "err", err)
		} else if len(gone) > 0 {
			d.log.Info("keys moved to the keystore", "deleted", gone)
		}
	}
	go d.logins.OfferCodex()
	go d.host.Hello(ctx)
	go d.heartbeat(ctx, conn, every)
	go d.watch(ctx, conn, every)
}

func (d *Daemon) heartbeat(ctx context.Context, conn *wire.Conn, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	sent := setupKey(d.setup.now())
	for {
		hb := &pb.Heartbeat{Runs: d.runs(), Load: hardware.Load(), SignIns: d.logins.Found(), Wakes: &pb.MachineWakes{Wakes: d.coord.Running()}}
		items := d.setup.now()
		if setupKey(items) != sent {
			hb.Setup = &pb.MachineSetup{Items: items}
		}
		if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: hb}}); err != nil {
			return
		}
		sent = setupKey(items)
		select {
		case <-ctx.Done():
			return
		case <-conn.Closed():
			return
		case <-d.logins.FoundChanged():
		case <-t.C:
		}
	}
}

// pongWait is how long the broker has to answer a ping.
const pongWait = 15 * time.Second

// watch ends a connection whose broker gives no sign of life. A line lost without a word (a Wi-Fi left, a router
// restarted) looks open for many minutes, and everything sent on it waits for an answer that never comes.
func (d *Daemon) watch(ctx context.Context, conn *wire.Conn, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-conn.Closed():
			return
		case <-t.C:
		}
		pctx, cancel := context.WithTimeout(ctx, pongWait)
		err := conn.Ping(pctx)
		cancel()
		if err != nil && ctx.Err() == nil {
			d.log.Warn("the broker does not answer, so the connection is made again", "err", err)
			conn.Drop()
			return
		}
	}
}

// ErrUpdated is what Run returns once a new version took over.
var ErrUpdated = update.ErrUpdated

// ErrRestart is what Run returns under a service manager once the new version proved healthy.
var ErrRestart = update.ErrRestart
