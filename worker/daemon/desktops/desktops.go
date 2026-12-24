// Package desktops runs this computer's screens, one sidecar each: an agent run's (run:<run>) and the real screen
// (host:<machine>). Only the real screen takes a person's input, since an agent's desktop is its working state; it is
// lent to one computer thread at a time and never torn down with it. An agent's desktop outlives this daemon.
package desktops

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops/holder"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/sidecar"
	"example.com/app/worker/daemon/utils/again"
)

// standingIdle is how long the real screen's sidecar stays up after its last use.
var standingIdle = 30 * time.Minute

// Config is what this computer has for desktops.
type Config struct {
	// Dir has the boxes of the runs' desktops, and Keep is the command that has one of them, up to its box.
	Dir  string
	Keep []string
	// Sandbox says what starts a run's desktop now, and a desktop keeps the one it was made with; Host starts the one on
	// the computer's real screen. An empty command means it has none of that kind.
	Sandbox func() []string
	Host    []string
	// Beat is another in tests (again.Beat).
	Beat time.Duration
}

// Set holds this computer's desktops by id.
type Set struct {
	cfg  Config
	log  *slog.Logger
	link *link.Link

	mu    sync.Mutex
	desks map[string]*Desktop
}

// New makes the set.
func New(cfg Config, log *slog.Logger, l *link.Link) *Set {
	if cfg.Beat == 0 {
		cfg.Beat = again.Beat
	}
	return &Set{cfg: cfg, log: log, link: l}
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
	box     *holder.Box // of a run's
	err     error
	ready   chan struct{}
	stop    context.CancelFunc
	driving bool
	watch   *pb.ScreenWatch
	look    chan struct{} // watch is another
	used    time.Time
	frame   uint64
	// reports go to the broker in order, off the event loop that boots and closes desktops.
	reports []*pb.Desktop
	news    chan struct{}
	gone    chan struct{}
}

// Get returns the desktop with this id, making it on first use. One that an earlier daemon left is there as it was.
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
		d: d, id: id, run: run, kind: "sandbox", state: "off", cover: run != "",
		look: make(chan struct{}, 1), news: make(chan struct{}, 1), gone: make(chan struct{}),
	}
	if strings.HasPrefix(id, "host:") {
		k.kind, k.standing, k.cmd = "host", true, d.cfg.Host
	} else if d.cfg.Sandbox != nil {
		k.cmd = d.cfg.Sandbox()
	}
	d.desks[id] = k
	go k.sendReports()
	if box := d.left(id); box != nil {
		k.boot(box)
	}
	return k
}

// Drop closes a run's desktop for good once its run ends.
func (d *Set) Drop(k *Desktop) {
	k.Close()
	d.forget(k)
}

func (d *Set) forget(k *Desktop) {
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

// Boot starts the desktop once; it is ready when Client returns.
func (k *Desktop) Boot() { k.boot(nil) }

// boot has one that an earlier daemon left, or a new one.
func (k *Desktop) boot(left *holder.Box) {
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
	ready := make(chan struct{})
	ctx, stop := context.WithCancel(k.d.link.Life())
	k.ready, k.stop, k.box = ready, stop, left
	k.mu.Unlock()
	k.report()
	go func() {
		c, err := k.start(ctx, left)
		k.mu.Lock()
		if ctx.Err() != nil { // it was closed, or left, or this daemon ends
			k.mu.Unlock()
			if c != nil {
				k.d.stop(c, k.standing)
			}
			close(ready)
			return
		}
		k.sc, k.err, k.state = c, err, "ready"
		var box *holder.Box
		if err != nil {
			_, box = k.off()
		}
		k.mu.Unlock()
		close(ready)
		if err != nil {
			k.d.log.Error("desktop", "desktop", k.id, "err", err)
			k.d.end(box)
		}
		k.report()
		if err == nil {
			go k.frames(ctx)
			go k.lasts(ctx, c)
			if k.standing {
				go k.idle(ctx)
			}
		}
	}()
}

// off has it be off, and returns what it was. k.mu is held.
func (k *Desktop) off() (c *sidecar.Client, box *holder.Box) {
	if k.state == "off" {
		return nil, nil
	}
	c, box = k.sc, k.box
	k.sc, k.box, k.state, k.driving, k.watch = nil, nil, "off", false, nil
	k.stop()
	return c, box
}

// lasts has a desktop that ended by itself be off, so that the next that is asked of it boots another.
func (k *Desktop) lasts(ctx context.Context, c *sidecar.Client) {
	select {
	case <-ctx.Done():
		return
	case <-c.Done():
	}
	k.mu.Lock()
	if k.sc != c {
		k.mu.Unlock()
		return
	}
	_, box := k.off()
	k.mu.Unlock()
	k.d.log.Warn("a desktop ended by itself", "desktop", k.id)
	k.d.stop(c, k.standing)
	k.d.end(box)
	k.report()
}

// stop ends a sidecar that is ours, and otherwise the line to it.
func (*Set) stop(c *sidecar.Client, ours bool) {
	if ours {
		go c.Close()
	} else {
		c.Leave()
	}
}

// Online says that there is a new connection. Nobody at its other end knows of the desktops that were there before.
func (d *Set) Online() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, k := range d.desks {
		k.mu.Lock()
		some := k.state != "off" || k.standing && k.run != ""
		k.mu.Unlock()
		if some {
			k.report()
		}
	}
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

// Close stops the desktop. The real screen also stops being lent to its agent.
func (k *Desktop) Close() {
	k.mu.Lock()
	news := k.state != "off"
	if k.standing && k.run != "" {
		k.run, k.cover, news = "", false, true
	}
	c, box := k.off()
	k.mu.Unlock()
	if c != nil {
		k.d.stop(c, k.standing)
	}
	k.d.end(box)
	if news {
		k.report()
	}
}

// report queues where the desktop stands now for the broker. Two at once would tell it the older one last.
func (k *Desktop) report() {
	k.mu.Lock()
	defer k.mu.Unlock()
	dk := &pb.Desktop{Id: k.id, Kind: k.kind, Standing: k.standing, State: k.state, Run: k.run}
	if k.sc != nil {
		dk.Width, dk.Height = int32(k.sc.W), int32(k.sc.H)
	}
	if k.reports = append(k.reports, dk); len(k.reports) > 32 {
		k.reports = k.reports[1:] // nobody hears them, and the last says how it is
	}
	select {
	case k.news <- struct{}{}:
	default:
	}
}

func (k *Desktop) sendReports() {
	life := k.d.link.Life()
	for over := false; ; {
		k.mu.Lock()
		reports := k.reports
		k.reports = nil
		k.mu.Unlock()
		for _, dk := range reports {
			// While the project of its run is away nobody can say whose desktop it is.
			_ = again.Pace(k.d.cfg.Beat).Insist(life, 0, func() error {
				_, err := k.d.link.Call(life, &pb.Request{Params: &pb.Request_DesktopReport{DesktopReport: &pb.DesktopReport{Desktop: dk}}})
				return err
			})
		}
		if over && len(reports) == 0 {
			return
		}
		select {
		case <-life.Done():
			return
		case <-k.news:
		case <-k.gone:
			over = true
		}
	}
}

// idle stops the real screen's sidecar once nobody has used, watched or driven it for standingIdle.
func (k *Desktop) idle(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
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
	k.watch, k.used = w, time.Now()
	k.mu.Unlock()
	select {
	case k.look <- struct{}{}:
	default:
	}
}
