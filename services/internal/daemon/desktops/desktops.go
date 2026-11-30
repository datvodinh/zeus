// Package desktops runs the screens on this computer for the daemon.
//
// Desktops are the screens this computer runs, one sidecar each, keyed by desktop id: the standing sandbox
// (sandbox:<machine>, opened from Machines, its home kept between boots), one per agent run (run:<run>), booted at the
// agent's first computer_* call or at the start of a computer thread, and the computer's real screen (host:<machine>)
// where the daemon has a host-screen sidecar. The real screen is lent to one computer thread at a time and never torn
// down with it.
package desktops

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/daemon/sidecar"
)

// standingIdle is how long the standing desktop stays up after its last use.
var standingIdle = 30 * time.Minute

// Host is what desktops need from the daemon.
type Host interface {
	Call(ctx context.Context, req *pb.Request) (*pb.Response, error)
	// Life is the context that ends when the daemon stops.
	Life() context.Context
}

// Set holds this computer's desktops by id.
type Set struct {
	sidecarCmd, hostCmd []string
	log                 *slog.Logger
	host                Host

	mu    sync.Mutex
	desks map[string]*Desktop
}

// New makes the set. sidecarCmd starts a sandbox desktop's sidecar, hostCmd the one on the computer's real screen;
// an empty command means the computer has none of that kind.
func New(sidecarCmd, hostCmd []string, log *slog.Logger, host Host) *Set {
	return &Set{sidecarCmd: sidecarCmd, hostCmd: hostCmd, log: log, host: host}
}

type Desktop struct {
	d        *Set
	id       string
	kind     string // sandbox | host
	standing bool
	cmd      []string

	// run is the agent run on it, and cover says it sends that run's thread a still now and then. The real screen
	// changes hands, so both are read under mu.
	run   string
	cover bool

	mu      sync.Mutex
	state   string // off | booting | ready
	sc      *sidecar.Client
	err     error
	ready   chan struct{}
	stop    chan struct{}
	driving bool
	watch   *pb.ScreenWatch
	watchCh chan *pb.ScreenWatch
	used    time.Time
	frame   uint64
	// reports go to the broker in order, off the event loop that boots and closes desktops.
	reports chan *pb.Desktop
	gone    chan struct{}
}

// Get returns the desktop with this id, making it on first use.
func (d *Set) Get(id, run string) *Desktop {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.desks == nil {
		d.desks = map[string]*Desktop{}
	}
	if k := d.desks[id]; k != nil {
		return k
	}
	k := &Desktop{
		d: d, id: id, run: run, kind: "sandbox", standing: strings.HasPrefix(id, "sandbox:"), cmd: d.sidecarCmd, state: "off", cover: run != "",
		reports: make(chan *pb.Desktop, 32), gone: make(chan struct{}),
	}
	switch {
	case strings.HasPrefix(id, "host:"):
		k.kind, k.standing, k.cmd = "host", true, d.hostCmd
	case k.standing:
		k.cmd = append(slices.Clone(d.sidecarCmd), "--name", "standing-desktop")
	}
	d.desks[id] = k
	go k.sendReports()
	return k
}

// Drop closes a run's desktop for good once its run ends.
func (d *Set) Drop(k *Desktop) {
	k.Close()
	d.mu.Lock()
	if d.desks[k.id] == k {
		delete(d.desks, k.id)
	}
	d.mu.Unlock()
	close(k.gone)
}

func (d *Set) Find(id string) *Desktop {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.desks[id]
}

// Key is the id of the desktop an event names: the desktop itself, or the run's own.
func Key(desktop, run string) string {
	if desktop != "" {
		return desktop
	}
	return "run:" + run
}

// Boot starts the desktop's sidecar once; it is ready when client returns.
func (k *Desktop) Boot() {
	k.mu.Lock()
	if k.state != "off" {
		k.used = time.Now()
		k.mu.Unlock()
		return
	}
	if len(k.cmd) == 0 {
		k.err = errors.New("this computer has no desktops (it needs Docker or Podman and the sandbox)")
		if k.kind == "host" {
			k.err = errors.New("this computer cannot show its real screen (start the daemon with -host-screen)")
		}
		k.mu.Unlock()
		return
	}
	k.state, k.err, k.used = "booting", nil, time.Now()
	k.ready, k.stop = make(chan struct{}), make(chan struct{})
	k.watchCh = make(chan *pb.ScreenWatch, 4)
	ready, stop := k.ready, k.stop
	k.mu.Unlock()
	k.report()
	go func() {
		ctx := k.d.host.Life()
		c, err := sidecar.Start(ctx, k.cmd)
		k.mu.Lock()
		select {
		case <-stop:
			k.mu.Unlock()
			if c != nil {
				c.Close()
			}
			close(ready)
			return
		default:
		}
		k.sc, k.err = c, err
		if err != nil {
			k.state = "off"
		} else {
			k.state = "ready"
		}
		k.mu.Unlock()
		close(ready)
		if err != nil {
			k.d.log.Error("desktop", "desktop", k.id, "err", err)
		}
		k.report()
		if err == nil {
			go k.frames(ctx, stop)
			if k.standing {
				go k.idle(stop)
			}
		}
	}()
}

// Client boots the desktop if needed and waits for it.
func (k *Desktop) Client(ctx context.Context) (*sidecar.Client, error) {
	k.Boot()
	k.mu.Lock()
	ready, err := k.ready, k.err
	k.mu.Unlock()
	if ready == nil {
		return nil, err
	}
	select {
	case <-ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(10 * time.Minute):
		return nil, errors.New("the desktop took too long to start")
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.used = time.Now()
	if k.sc == nil && k.err == nil {
		return nil, errors.New("the desktop was closed")
	}
	return k.sc, k.err
}

// Close stops the sidecar; the standing desktop's home stays for its next boot. The real screen also stops being
// lent to its agent.
func (k *Desktop) Close() {
	k.mu.Lock()
	lent := k.kind == "host" && k.run != ""
	if lent {
		k.run, k.cover = "", false
	}
	if k.state == "off" {
		k.mu.Unlock()
		if lent {
			k.report()
		}
		return
	}
	c := k.sc
	k.sc, k.state, k.driving, k.watch = nil, "off", false, nil
	close(k.stop)
	k.mu.Unlock()
	if c != nil {
		go c.Close()
	}
	k.report()
}

// report queues where the desktop stands now for the broker.
func (k *Desktop) report() {
	k.mu.Lock()
	dk := &pb.Desktop{Id: k.id, Kind: k.kind, Standing: k.standing, State: k.state, Run: k.run}
	if k.sc != nil {
		dk.Width, dk.Height = int32(k.sc.W), int32(k.sc.H)
	}
	k.mu.Unlock()
	select {
	case k.reports <- dk:
	default:
		k.d.log.Warn("desktop reports backed up", "desktop", k.id)
	}
}

func (k *Desktop) sendReports() {
	life := k.d.host.Life()
	send := func(dk *pb.Desktop) {
		ctx, cancel := context.WithTimeout(life, 30*time.Second)
		defer cancel()
		_, _ = k.d.host.Call(ctx, &pb.Request{Params: &pb.Request_DesktopReport{DesktopReport: &pb.DesktopReport{Desktop: dk}}})
	}
	for {
		select {
		case <-life.Done():
			return
		case dk := <-k.reports:
			send(dk)
		case <-k.gone:
			for {
				select {
				case dk := <-k.reports:
					send(dk)
				default:
					return
				}
			}
		}
	}
}

// idle stops the standing desktop once nobody has used, watched or driven it for standingIdle.
func (k *Desktop) idle(stop chan struct{}) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		k.mu.Lock()
		busy := k.driving || k.run != "" || (k.watch != nil && (k.watch.On || k.watch.Thumb))
		if busy {
			k.used = time.Now()
		}
		quiet := time.Since(k.used) >= standingIdle
		k.mu.Unlock()
		if quiet {
			k.d.log.Info("standing desktop idle, stopping", "desktop", k.id)
			k.Close()
			return
		}
	}
}

// Lend gives the real screen to a run's computer tools; release takes it back when the run ends or you stop letting
// agents use it.
func (k *Desktop) Lend(run string) {
	k.mu.Lock()
	k.run, k.cover, k.used = run, true, time.Now()
	k.mu.Unlock()
	k.report()
}

func (k *Desktop) Release(run string) {
	k.mu.Lock()
	if k.run == "" || (run != "" && k.run != run) {
		k.mu.Unlock()
		return
	}
	k.run, k.cover, k.used = "", false, time.Now()
	k.mu.Unlock()
	k.report()
}

func (k *Desktop) LentTo(run string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.run == run
}

func (k *Desktop) IsDriving() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.driving
}

func (k *Desktop) SetWatch(w *pb.ScreenWatch) {
	k.mu.Lock()
	ch := k.watchCh
	k.watch = w
	k.used = time.Now()
	k.mu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- w:
	default:
	}
}
