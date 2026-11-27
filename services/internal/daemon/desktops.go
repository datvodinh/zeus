package daemon

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/daemon/sidecar"
)

// Desktops are the screens this computer runs, one sidecar each, keyed by desktop id: the standing sandbox
// (sandbox:<machine>, opened from Machines, its home kept between boots), one per agent run (run:<run>), booted at the
// agent's first computer_* call or at the start of a computer thread, and the computer's real screen (host:<machine>)
// where the daemon has a host-screen sidecar. The real screen is lent to one computer thread at a time and never torn
// down with it.

// standingIdle is how long the standing desktop stays up after its last use.
var standingIdle = 30 * time.Minute

type desktop struct {
	d        *Daemon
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

// desktop returns the desktop with this id, making it on first use.
func (d *Daemon) desktop(id, run string) *desktop {
	d.deskMu.Lock()
	defer d.deskMu.Unlock()
	if d.desks == nil {
		d.desks = map[string]*desktop{}
	}
	if k := d.desks[id]; k != nil {
		return k
	}
	k := &desktop{d: d, id: id, run: run, kind: "sandbox", standing: strings.HasPrefix(id, "sandbox:"), cmd: d.cfg.SidecarCmd, state: "off", cover: run != "",
		reports: make(chan *pb.Desktop, 32), gone: make(chan struct{})}
	switch {
	case strings.HasPrefix(id, "host:"):
		k.kind, k.standing, k.cmd = "host", true, d.cfg.HostScreenCmd
	case k.standing:
		k.cmd = append(slices.Clone(d.cfg.SidecarCmd), "--name", "standing-desktop")
	}
	d.desks[id] = k
	go k.sendReports()
	return k
}

// dropDesktop closes a run's desktop for good once its run ends.
func (d *Daemon) dropDesktop(k *desktop) {
	k.close()
	d.deskMu.Lock()
	if d.desks[k.id] == k {
		delete(d.desks, k.id)
	}
	d.deskMu.Unlock()
	close(k.gone)
}

func (d *Daemon) findDesktop(id string) *desktop {
	d.deskMu.Lock()
	defer d.deskMu.Unlock()
	return d.desks[id]
}

func deskKey(desktop, run string) string {
	if desktop != "" {
		return desktop
	}
	return "run:" + run
}

// boot starts the desktop's sidecar once; it is ready when client returns.
func (k *desktop) boot() {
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
		ctx := k.d.lifeCtx()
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

// client boots the desktop if needed and waits for it.
func (k *desktop) client(ctx context.Context) (*sidecar.Client, error) {
	k.boot()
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

// close stops the sidecar; the standing desktop's home stays for its next boot. The real screen also stops being
// lent to its agent.
func (k *desktop) close() {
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
func (k *desktop) report() {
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

func (k *desktop) sendReports() {
	life := k.d.lifeCtx()
	send := func(dk *pb.Desktop) {
		ctx, cancel := context.WithTimeout(life, 30*time.Second)
		defer cancel()
		_, _ = k.d.call(ctx, &pb.Request{Params: &pb.Request_DesktopReport{DesktopReport: &pb.DesktopReport{Desktop: dk}}})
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
func (k *desktop) idle(stop chan struct{}) {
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
			k.close()
			return
		}
	}
}

// lend gives the real screen to a run's computer tools; release takes it back when the run ends or you stop letting
// agents use it.
func (k *desktop) lend(run string) {
	k.mu.Lock()
	k.run, k.cover, k.used = run, true, time.Now()
	k.mu.Unlock()
	k.report()
}

func (k *desktop) release(run string) {
	k.mu.Lock()
	if k.run == "" || (run != "" && k.run != run) {
		k.mu.Unlock()
		return
	}
	k.run, k.cover, k.used = "", false, time.Now()
	k.mu.Unlock()
	k.report()
}

func (k *desktop) lentTo(run string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.run == run
}

func (k *desktop) isDriving() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.driving
}

func (k *desktop) setWatch(w *pb.ScreenWatch) {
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

// coverEvery is how often an agent's desktop sends a still of its screen for the thread's cover.
const coverEvery = 30 * time.Second

// frames carries the screen while someone watches: a LiveKit video track when the broker sends a room token, JPEG
// frames over the socket (about 3 per second) when asked for, with no token, or when publishing fails, and 320 px
// thumbnails once a second for lists. An agent's desktop also sends a still every 30 seconds for its thread's cover.
func (k *desktop) frames(ctx context.Context, stop chan struct{}) {
	k.mu.Lock()
	w := k.watch
	ch := k.watchCh
	k.mu.Unlock()
	if w == nil {
		w = &pb.ScreenWatch{}
	}
	publishing, failed := false, false
	var covered, thumbed time.Time
	t := time.NewTicker(330 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case w = <-ch:
		case <-t.C:
		}
		k.mu.Lock()
		sc, run, cover := k.sc, k.run, k.cover
		k.mu.Unlock()
		if sc == nil {
			continue
		}
		if cover && time.Since(covered) >= coverEvery {
			covered = time.Now()
			if jpg, fw, fh, err := sc.Screenshot(ctx, 55, 640); err == nil {
				_, _ = k.d.call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Cover: true}}})
			}
		}
		if w.Thumb && time.Since(thumbed) >= time.Second {
			thumbed = time.Now()
			if jpg, fw, fh, err := sc.Screenshot(ctx, 55, 320); err == nil {
				_, _ = k.d.call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Thumb: true}}})
			}
		}
		if !w.On {
			if publishing {
				_ = sc.Call(ctx, "unpublish", nil, nil)
			}
			publishing, failed = false, false
			continue
		}
		if w.LivekitToken != "" && !publishing && !failed {
			pctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			err := sc.Call(pctx, "publish", map[string]any{"url": w.LivekitUrl, "token": w.LivekitToken, "fps": 10, "max_width": 1280}, nil)
			cancel()
			if err != nil {
				k.d.log.Warn("live screen: falling back to frames", "desktop", k.id, "err", err)
				failed = true
			} else {
				publishing = true
			}
		}
		if !w.Frames && w.LivekitToken != "" && !failed {
			continue
		}
		jpg, fw, fh, err := sc.Screenshot(ctx, 60, 1280)
		if err != nil {
			continue
		}
		k.frame++
		_, _ = k.d.call(ctx, &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: run, Desktop: k.id, Jpeg: jpg, Width: int32(fw), Height: int32(fh), Frame: k.frame}}})
	}
}

// keyNames maps the apps' key bar and modifier names to the sandbox's.
var keyNames = map[string]string{"esc": "escape", "option": "alt", "cmd": "super", "pageup": "pageup", "pagedown": "pagedown"}

func keyName(k string) string {
	if v, ok := keyNames[strings.ToLower(k)]; ok {
		return v
	}
	return k
}

// input is you driving: take over, hand back, or an input event.
func (k *desktop) input(in *pb.ScreenInput) {
	switch in.Action {
	case "take_over", "hand_back":
		k.mu.Lock()
		k.driving = in.Action == "take_over"
		k.used = time.Now()
		k.mu.Unlock()
		return
	case "release":
		k.release("")
		return
	}
	ctx := context.Background()
	sc, err := k.client(ctx)
	if err != nil {
		return
	}
	btn := in.Button
	if btn == "" {
		btn = "left"
	}
	var mods []string
	for _, m := range in.Mods {
		mods = append(mods, keyName(m))
	}
	held := func(key string) string { return strings.Join(append(slices.Clone(mods), keyName(key)), "+") }
	switch in.Action {
	case "click":
		_ = sc.Call(ctx, "click", map[string]any{"x": in.X, "y": in.Y, "button": btn}, nil)
	case "double":
		_ = sc.Call(ctx, "click", map[string]any{"x": in.X, "y": in.Y, "button": "double"}, nil)
	case "move":
		_ = sc.Call(ctx, "move", map[string]any{"x": in.X, "y": in.Y}, nil)
	case "drag":
		_ = sc.Call(ctx, "drag", map[string]any{"x": in.X, "y": in.Y, "to_x": in.ToX, "to_y": in.ToY, "button": btn}, nil)
	case "type":
		_ = sc.Call(ctx, "type", map[string]any{"text": in.Text}, nil)
	case "paste":
		_ = sc.Call(ctx, "paste", map[string]any{"text": in.Text}, nil)
	case "key":
		_ = sc.Call(ctx, "key", map[string]any{"keys": held(in.Text)}, nil)
	case "scroll":
		_ = sc.Call(ctx, "scroll", map[string]any{"x": in.X, "y": in.Y, "dy": in.Dy}, nil)
	}
}
