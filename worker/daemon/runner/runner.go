// Package runner runs the agents on this computer for the daemon: one run per assigned session, its harness
// process, working folder, tools, sign-ins, project files and checkpoints.
package runner

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/logins"
)

// Config is what runs need to know about this computer.
type Config struct {
	// Dir is the daemon's state folder.
	Dir string
	// WorkDir holds one folder per thread when the run has no repo.
	WorkDir string
	// Repos are named checkouts the broker can place code threads in. A thread in a repository not named here
	// works in this computer's own clone of it, under WorkDir/repos.
	Repos map[string]string
	// HarnessBins overrides harness executables.
	HarnessBins map[string]string
	// Self is the daemon executable, used for the hook and MCP helper subcommands.
	Self string
	// IdleAfter closes a session's process after its last turn (a later message resumes it).
	IdleAfter time.Duration
	// Sandboxes says this computer can boot sandbox desktops, HostScreen that agents may be lent its real screen.
	Sandboxes, HostScreen bool
	// OnTurn is told a thread's agent started or ended a turn here (Busy says which).
	OnTurn func(thread string)
	// Assets is a project's folder in the mounted bucket, "" while there is none.
	Assets func(project string) string
	// Stage puts a file a run left in its staging folder, whose SHA-256 is sum, in this computer's staging folder in
	// the bucket as p of project for thread: its name there and its size.
	Stage func(ctx context.Context, project, thread, p, path, sum string) (key string, size int64, err error)
}

// Runner holds this computer's runs by id.
type Runner struct {
	cfg    Config
	log    *slog.Logger
	logins *logins.Service
	desks  *desktops.Set
	link   *link.Link

	mu   sync.Mutex
	runs map[string]*run
	// clones holds a lock per clone this computer keeps, by its folder: one clone or fetch of it at a time.
	clones sync.Map
}

// New makes the runner.
func New(cfg Config, log *slog.Logger, signIns *logins.Service, desks *desktops.Set, l *link.Link) *Runner {
	return &Runner{cfg: cfg, log: log, logins: signIns, desks: desks, link: l, runs: map[string]*run{}}
}

func (d *Runner) call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return d.link.Call(ctx, req)
}

func (d *Runner) httpClient() (*http.Client, string, error) { return d.link.HTTPClient() }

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
			d.log.Error("run failed to start", "run", a.Run.Id, "err", err)
			r.finish(ctx, "failed", fmt.Sprintf("could not start %s: %v", a.Run.Harness, err))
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
	if r := d.run(b.Run); r != nil {
		r.pushBranch(ctx, b)
	}
}
