// Package runner runs the agents on this computer for the daemon: one run per assigned session, with its harness's
// process, what it reads and what it tells the broker.
package runner

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/workplace"
)

// Config is what runs need to know.
type Config struct {
	// IdleAfter says how long after its last turn a session's process is closed (a later message resumes it).
	IdleAfter func() time.Duration
	// OnTurn is told a thread's agent started or ended a turn here (Busy says which).
	OnTurn func(thread string)
}

// Runner holds this computer's runs by id.
type Runner struct {
	cfg    Config
	log    *slog.Logger
	places *workplace.Places
	link   *link.Link

	mu   sync.Mutex
	runs map[string]*run
}

// New makes the runner.
func New(cfg Config, log *slog.Logger, places *workplace.Places, l *link.Link) *Runner {
	return &Runner{cfg: cfg, log: log, places: places, link: l, runs: map[string]*run{}}
}

func (d *Runner) call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return d.link.Call(ctx, req)
}

func (d *Runner) run(id string) *run {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.runs[id]
}

// Start runs an assigned session; a run already here is left alone. The run is known here when Start returns, so a
// message that comes right after the assignment finds it and waits for the harness (run.early); the harness itself
// starts beside.
func (d *Runner) Start(ctx context.Context, a *pb.RunAssigned) {
	r := d.take(a)
	if r == nil {
		return
	}
	// A run starts with its first message: a turn.
	r.setTurn(true)
	go func() {
		if err := r.start(ctx); err != nil {
			r.finish(ctx, fmt.Errorf("could not start %s: %w", a.Run.Harness, err))
		}
	}()
}

// take makes the run for an assigned session and keeps it by id; nil when it is here already.
func (d *Runner) take(a *pb.RunAssigned) *run {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.runs[a.Run.Id]; ok {
		return nil
	}
	r := newRun(d, a)
	d.runs[a.Run.Id] = r
	return r
}

func (d *Runner) forget(id string) {
	d.mu.Lock()
	delete(d.runs, id)
	d.mu.Unlock()
}

// Busy says an agent of the thread is running a turn on this computer: its folder is the agent's until the turn ends.
func (d *Runner) Busy(thread string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		if r.a.Thread.GetId() == thread && r.inTurn() {
			return true
		}
	}
	return false
}

func (r *run) inTurn() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.turn
}

// setTurn marks the run's turn started or ended, and says so when that changed.
func (r *run) setTurn(on bool) {
	r.mu.Lock()
	changed := r.turn != on
	r.turn = on
	r.mu.Unlock()
	if changed && r.d.cfg.OnTurn != nil {
		r.d.cfg.OnTurn(r.a.Thread.GetId())
	}
}

// IDs lists the runs here, for the heartbeat.
func (d *Runner) IDs() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	ids := make([]string, 0, len(d.runs))
	for id := range d.runs {
		ids = append(ids, id)
	}
	return ids
}

// Count is how many runs are here.
func (d *Runner) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.runs)
}

// StopAll stops every run, when the daemon stops.
func (d *Runner) StopAll(reason string) {
	d.mu.Lock()
	for _, r := range d.runs {
		r.stop(reason)
	}
	d.mu.Unlock()
}

// Input sends a message to a run.
func (d *Runner) Input(in *pb.RunInput) {
	if r := d.run(in.Run); r != nil {
		r.input(in.Text, in.Trust, in.Steer)
	}
}

// Cancel stops a run.
func (d *Runner) Cancel(id, reason string) {
	if r := d.run(id); r != nil {
		r.stop(reason)
	}
}

// SetModel changes a run's model.
func (d *Runner) SetModel(id, model string) {
	if r := d.run(id); r != nil {
		r.setModel(model)
	}
}

// PushBranch pushes a run's work branch.
func (d *Runner) PushBranch(ctx context.Context, b *pb.RunPushBranch) {
	r := d.run(b.Run)
	if r == nil {
		return
	}
	r.mu.Lock()
	doors := r.doors
	r.mu.Unlock()
	if doors == nil {
		return
	}
	if err := r.place.PushBranch(ctx, b, doors, 0); err != nil {
		d.log.Warn("push the work branch", "run", b.Run, "err", err)
	}
}
