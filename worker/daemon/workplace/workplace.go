// Package workplace is what an agent has on the computer it is on: its folder, the project's files, what its connections
// give it, its sign-in, its desktop and our tools.
package workplace

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/shared/common/modelkeys"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/logins"
	"example.com/app/worker/daemon/runenv"
	"example.com/app/worker/daemon/utils/again"
)

// Config is what this computer has for its agents.
type Config struct {
	// Dir is the daemon's state folder.
	Dir string
	// WorkDir holds one folder per thread when the thread has no repo.
	WorkDir string
	// Repos are the named checkouts code threads may work in now; nil for none. A thread in a repository not named
	// there works in this computer's own clone of it, under WorkDir/repos.
	Repos func() map[string]string
	// HarnessBins overrides harness executables.
	HarnessBins map[string]string
	// Self is the daemon executable, used for the hook and MCP helper subcommands.
	Self string
	// Sandboxes says this computer boots sandbox desktops now; nil is never. HostScreen says that agents may be lent
	// its real screen.
	Sandboxes  func() bool
	HostScreen bool
	// Assets is a project's folder in the mounted bucket, "" while there is none.
	Assets func(project string) string
	// Stage puts a file an agent left in its staging folder, whose SHA-256 is sum, in this computer's staging folder in
	// the bucket as p of project for thread: its name there and its size.
	Stage func(ctx context.Context, project, thread string, dir *os.Root, p, sum string) (key string, size int64, err error)
	// Coordinator has what a project's coordinator needs here (coordinator.go).
	Coordinator *coordinator.Service
	// Beat is another in tests (again.Beat).
	Beat time.Duration
}

// Places are those of the agents that are here.
type Places struct {
	cfg    Config
	log    *slog.Logger
	logins *logins.Service
	desks  *desktops.Set
	link   *link.Link

	mu   sync.Mutex
	here []*Place
	// clones holds the clones that this computer keeps, by their folders (gitclone.Shared).
	clones sync.Map
}

// New has none yet.
func New(cfg Config, log *slog.Logger, signIns *logins.Service, desks *desktops.Set, l *link.Link) *Places {
	if cfg.Beat == 0 {
		cfg.Beat = again.Beat
	}
	return &Places{cfg: cfg, log: log, logins: signIns, desks: desks, link: l}
}

// repos are the checkouts threads may work in now.
func (d *Places) repos() map[string]string {
	if d.cfg.Repos == nil {
		return nil
	}
	return d.cfg.Repos()
}

func (d *Places) call(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return d.link.Call(ctx, req)
}

func (d *Places) httpClient() (*http.Client, string, error) { return d.link.HTTPClient() }

// Stream is where an agent's work is shown.
type Stream struct {
	// There asks the project side for a word about the run: what it answers over the link says that it is there.
	There func(ctx context.Context) error
	// Tell adds something to it that is done here, as a step on the agent's desktop.
	Tell func(ev *pb.StreamEvent)
	// Settle waits a moment until the broker has what is in it: what a tool then posts comes after.
	Settle func()
}

// Place is that of one agent, for one stay here. To start its program: Folder, SyncDown and Lease, or Ready for all of
// them at once, then Doors, FromBase and Program.
type Place struct {
	d      *Places
	a      *pb.RunAssigned
	id     string
	stream Stream

	cwd string
	// src is the checkout the thread's worktree comes from (a -repo one or this computer's own clone); "" without one.
	src string
	// making is the thread's worktree while it is made here: it is whole once it is moved to its base branch. based: it
	// starts there.
	making     *checkpoint.Making
	based      bool
	restoreErr string

	files *projFiles // the agent's copy of the project's files; nil for scripts and agents that use the mount
	// assets is the project's folder in the mounted bucket, for an agent in a worktree; "" otherwise. It is read only:
	// the agent leaves a new or changed asset in staging, sent when its turn ends.
	assets, staging string

	// desk is the agent's own sandbox desktop (nil where the computer has none); a computer thread boots it at the
	// start, any other agent at its first computer_* call. host: desk is the computer's real screen, lent to this
	// agent because you let agents use it.
	desk *desktops.Desktop
	host bool

	mu    sync.Mutex
	lease *pb.Lease
	given doors.Given
	hide  *runenv.Redactor
	known [][]byte // secret values the agent was given; checkpoints leave out files holding them
	login string
	early memory

	ckMu sync.Mutex
	sent atomic.Value // what the folder was like when it was sent last (checkpoint.Meta.Same)
}

// Open is the place for an assigned stay. Nothing is made yet.
func (d *Places) Open(a *pb.RunAssigned, s Stream) *Place {
	p := &Place{d: d, a: a, id: a.Run.Id, stream: s, login: "subscription"}
	switch {
	case a.Run.Harness == "script" || p.coordinates():
	case strings.HasPrefix(a.Desktop, "host:") && d.cfg.HostScreen:
		p.desk, p.host = d.desks.Get(a.Desktop, ""), true
		p.desk.Lend(p.id)
	case d.cfg.Sandboxes != nil && d.cfg.Sandboxes():
		p.desk = d.desks.Get("run:"+p.id, p.id)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.here = append(d.here, p)
	return p
}

// Ready does all at once that has to be asked for before a program can start: the folder, what the agent's connections
// give, the project's files, and what the project remembers. try does what is not to fail, again if it has to.
func (p *Place) Ready(ctx context.Context, try func(ctx context.Context, do func() error) error) (err error) {
	began := time.Now()
	if p.coordinates() {
		p.SyncDown(ctx, began)
		p.cwd, err = p.d.cfg.Coordinator.Office()
		return err
	}
	var beside sync.WaitGroup
	defer beside.Wait()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	if p.copies() {
		p.files = p.copyOfFiles()
		beside.Go(func() { p.SyncDown(ctx, began) })
	}
	beside.Go(func() { p.remember(ctx) })
	leased := make(chan error, 1)
	beside.Go(func() { leased <- try(ctx, func() error { return p.Lease(ctx) }) })
	if err := try(ctx, func() error { return p.Folder(ctx) }); err != nil {
		return err
	}
	if err := <-leased; err != nil {
		return err
	}
	p.SyncDown(ctx, began)
	beside.Wait()
	return nil
}

// Close ends the stay: the desktop goes, the folder stays. Closed again it does nothing.
func (p *Place) Close() { p.leave((*desktops.Set).Drop) }

// Leave is Close for a stay that goes on with the next daemon: its desktop stays as it is.
func (p *Place) Leave() { p.leave((*desktops.Set).Leave) }

func (p *Place) leave(desk func(d *desktops.Set, k *desktops.Desktop)) {
	p.d.mu.Lock()
	n := len(p.d.here)
	p.d.here = slices.DeleteFunc(p.d.here, func(o *Place) bool { return o == p })
	closed := len(p.d.here) == n
	p.d.mu.Unlock()
	if closed {
		return
	}
	p.making.Leave()
	if p.host {
		p.desk.Release(p.id)
	} else if p.desk != nil {
		desk(p.d.desks, p.desk)
	}
}

// Kept is what a daemon has to know of a place that an earlier one made ready for the same stay.
type Kept struct {
	Cwd     string `json:"cwd"`
	Src     string `json:"src,omitempty"`
	Restore string `json:"restore,omitempty"`
	// Files: the agent has a copy of the project's files, and otherwise the project's assets, if anything.
	Files   bool   `json:"files,omitempty"`
	Assets  string `json:"assets,omitempty"`
	Staging string `json:"staging,omitempty"`
	Login   string `json:"login,omitempty"`
}

// Kept is that of this place, after Folder and again after Program.
func (p *Place) Kept() *Kept {
	return &Kept{Cwd: p.cwd, Src: p.src, Restore: p.restoreErr, Files: p.files != nil, Assets: p.assets, Staging: p.staging, Login: p.Login()}
}

// Back goes on in the place that an earlier daemon made ready.
func (p *Place) Back(k *Kept) {
	p.cwd, p.src, p.restoreErr, p.assets, p.staging = k.Cwd, k.Src, k.Restore, k.Assets, k.Staging
	if k.Files {
		p.files = p.copyOfFiles()
	}
	p.on(k.Login)
	if k.Login == "api_key" {
		for _, name := range modelkeys.ByHarness[p.a.Run.Harness] {
			if key := os.Getenv(name); key != "" {
				p.knows(key)
			}
		}
	}
}

// Cwd is the folder the agent works in, after Folder.
func (p *Place) Cwd() string { return p.cwd }

// RestoreError is why the thread's work from the last computer is not in the folder, if it is not.
func (p *Place) RestoreError() string { return p.restoreErr }

// Login is what the agent runs on, after Program: "subscription", or "api_key".
func (p *Place) Login() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.login
}

// Desk says that the agent can have a desktop.
func (p *Place) Desk() bool { return p.desk != nil }

func (p *Place) script() bool { return p.a.Run.Harness == "script" }
