package agents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/workplace"
)

// back goes on with what the journal's file says of the stay. An earlier daemon can have made its place ready. What the
// agent's connections give is not kept anywhere, so it is asked for again.
func (y *stay) back(here *disk.Stay) {
	y.accepted = here.Accepted
	if y.ready || here.Place == nil {
		return
	}
	k := &workplace.Kept{}
	if err := json.Unmarshal(here.Place, k); err != nil {
		y.log.Warn("an agent's place is made ready again", "err", err)
		return
	}
	y.early()
	y.place.Back(k)
	y.ready = true
	y.s.works.Go(func() {
		y.refused = y.s.pace().Insist(y.ctx, 0, func() error { return y.place.Lease(y.ctx) })
		close(y.leased)
	})
}

// Prepare makes a box, once there is a place for the agent's work (agent.World).
func (l *life) Prepare(*agent.State) {
	ctx, stop := context.WithCancel(l.ctx)
	l.preparing = stop
	l.works.Go(func() {
		b, line, err := l.prepare(ctx)
		l.do(func() error {
			stop()
			l.preparing = nil
			if err != nil {
				return l.core.Ready("", err.Error())
			}
			l.box = l.newBox(b, line)
			if err := l.lacks(); err != nil {
				return err
			}
			return l.core.Ready(b.ID, "")
		})
	})
}

// prepare has the keeper made while the folder still is.
func (l *life) prepare(ctx context.Context) (*keeper.Box, *keeper.Line, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	ready := make(chan error, 1)
	l.works.Go(func() { ready <- l.folder(ctx) })
	b, line, err := l.keeper(ctx)
	if err != nil {
		stop()
		<-ready
		return nil, nil, err
	}
	if err := <-ready; err != nil {
		line.Close()
		l.s.remove(b)
		return nil, nil, err
	}
	return b, line, nil
}

func (l *life) keeper(ctx context.Context) (b *keeper.Box, line *keeper.Line, err error) {
	for n := range 3 {
		if n > 0 {
			l.log.Warn("no keeper for an agent", "err", err)
			select {
			case <-time.After(l.s.beats(2)):
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			}
		}
		if b, err = l.s.cfg.Keep(ctx, l.s.boxes(), l.agent, l.id); err != nil {
			continue
		}
		if line, err = b.Open(ctx, 0); err == nil {
			context.AfterFunc(l.ctx, line.Close)
			return b, line, nil
		}
		l.s.remove(b)
	}
	return nil, nil, err
}

// folder is what the agent works in, made ready once for the stay.
func (l *life) folder(ctx context.Context) error {
	if l.ready {
		return nil
	}
	if err := l.setUp(ctx); err != nil {
		return err
	}
	if err := l.keepPlace(); err != nil {
		return err
	}
	l.ready = true
	close(l.leased)
	if why := l.place.RestoreError(); why != "" {
		l.tell("The work from the last computer could not be restored (" + why + "), so this folder starts from the base branch. " +
			"Redo what your journal says was done.")
	}
	return nil
}

func (y *stay) makeReady(ctx context.Context) error {
	p := y.place
	insist := func(ctx context.Context, do func() error) error {
		return y.s.pace().Insist(ctx, y.s.beats(patience), do)
	}
	if err := p.Ready(ctx, insist); err != nil {
		return err
	}
	if !p.Behind() {
		return p.FromBase(ctx, nil)
	}
	d, err := doors.Open(ctx, p.Doors(y.id+".base"))
	if err != nil {
		return err
	}
	defer d.Close()
	return p.FromBase(ctx, d)
}

// setUpEarly begins to make a new stay's place ready before its journal is open: an editor can be opened on its folder
// at once, however long the disk takes.
func (y *stay) setUpEarly() {
	ctx, stop := context.WithCancel(y.ctx)
	done := make(chan struct{})
	var err error
	y.s.works.Go(func() { defer close(done); err = y.makeReady(ctx) })
	y.setUp = func(until context.Context) error {
		y.setUp = y.makeReady // the next time from the beginning
		unhook := context.AfterFunc(until, stop)
		defer unhook()
		<-done
		return err
	}
	y.early = func() { stop(); <-done }
}

// bring has the agent's copy of the project's files be as they were after the last thing that was said to it.
func (y *stay) bring(ctx context.Context) {
	if ctx.Err() == nil && y.s.link.Up() {
		y.mu.Lock()
		since := y.latest
		y.mu.Unlock()
		y.place.SyncDown(ctx, since)
	}
}

// keepPlace writes down what the next daemon has to know of the place.
func (l *life) keepPlace() error {
	k, err := json.Marshal(l.place.Kept())
	if err != nil {
		return err
	}
	return l.disk.Place(k)
}

// ours is something that is ours to say to the agent. The same is said once in a stay.
func (l *life) ours(text string) agent.Item {
	sum := sha256.Sum256([]byte(text))
	return agent.Item{ID: fmt.Sprintf("say:%s:%x", l.id, sum[:8]), From: agent.System, Text: text}
}

func (l *life) tell(text string) { l.do(func() error { return l.core.Take(l.ours(text)) }) }

// lacks tells the agent when what it did last is not in its folder: it was done on another computer, and never arrived.
// It is not known of a checkpoint that does not say after which line it was made.
func (l *life) lacks() error {
	if l.coordinates() {
		return nil // it has no folder
	}
	var saved checkpoint.Meta
	if ck := l.a.Checkpoint; ck != nil && (json.Unmarshal([]byte(ck.MetaJson), &saved) != nil || saved.Line == 0) {
		return nil
	}
	if l.place.RestoreError() != "" || !l.core.State().Lacks(saved.Line) {
		return nil
	}
	return l.core.Take(l.ours("What you did last was done on another computer and is lost with it, so the files here are older than your journal. " +
		"Look at them before you rely on what it says was done, and redo what is missing."))
}

// opening is what a program is started with. It can wait for a person who has to sign in.
func (l *life) opening(ctx context.Context, b *box, o *agent.Order) *keeper.Opening {
	op, err := l.program(ctx, o)
	if ctx.Err() != nil {
		return &keeper.Opening{Refused: "it was ended before it began"} // it can still be tried again
	}
	if err != nil {
		_, no := errors.AsType[workplace.NoLoginError](err)
		l.noLogin.Store(no)
		b.refuse(err.Error())
		return &keeper.Opening{Refused: err.Error()}
	}
	l.do(func() error { l.keep(false); return nil })
	return op
}

func (l *life) program(ctx context.Context, o *agent.Order) (*keeper.Opening, error) {
	if err := l.lease(ctx); err != nil {
		return nil, err
	}
	c, file := l.place.Doors(o.Program), ""
	if c.File {
		file = doors.File(o.Program)
	}
	var beside sync.WaitGroup
	beside.Go(func() { l.bring(ctx) })
	p, err := l.place.Program(ctx, o.Model, o.Session, file)
	beside.Wait()
	if err != nil {
		return nil, err
	}
	if err := l.keepPlace(); err != nil {
		return nil, err
	}
	return &keeper.Opening{
		Self: l.s.cfg.Self, Environ: os.Environ(), Binary: p.Binary, Cwd: l.place.Cwd(), Home: p.Home,
		Brief: agent.Standing + "\n\n" + p.Brief, Env: p.Env, Timeout: p.Timeout, Computer: l.place.Desk(),
		Jail: c.Jail, Given: c.Given, File: c.File, Only: c.Only, Tools: p.Allowed, Offers: p.Tools, Push: gatePath(l.s.cfg.Dir),
	}, nil
}

// keep has what the agent's connections give brought to its program for as long as this life lasts. A program that an
// earlier daemon started may have less by now.
func (l *life) keep(earlier bool) {
	if l.keeping {
		return
	}
	l.keeping = true
	l.works.Go(func() {
		if l.lease(l.ctx) != nil || !l.place.File() {
			return
		}
		if earlier {
			l.give()
		}
		l.place.Keep(l.ctx, l.ctx.Done(), func(doors.Given) error { l.give(); return nil }, l.tell)
	})
}

// give has the program that is there find what its connections give by now.
func (l *life) give() {
	l.do(func() error {
		if l.box != nil {
			l.box.line.Let(l.place.Given())
		}
		return nil
	})
}
