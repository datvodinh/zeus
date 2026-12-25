package agents

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/keeper/apart"
)

// life is a stay with a core that has read the journal, until the stay is over or the core cannot go on. What it has done
// for the core (agent.World) goes on beside, and what comes of it is told to the core here, one after another.
type life struct {
	*stay
	ctx   context.Context
	stop  context.CancelFunc
	works sync.WaitGroup
	disk  *disk.Disk
	core  *agent.Agent
	post  *post

	box       *box
	looking   bool               // for what is left of the last box
	preparing context.CancelFunc // another one
	asks      map[string]context.CancelFunc
	keeping   bool          // what its connections give up to date
	saving    bool          // its folder
	fell      bool          // the project side lost lines meanwhile, and maybe the folder
	breakOff  func()        // ends that when it is for the middle of a turn
	mid       midway        // what is known of those
	wanted    try           // the last one at that that there was a reason for
	known     uint64        // the line that the project side has to have first
	over      *pb.RunFinish // what the project side is told last
	finished  bool          // it knows that
	well      bool          // it heard something of its program

	todo sync.Mutex // for next
	next []func() error
	news chan struct{}
}

// coordinatorRoom is agent.Room for a coordinator: 40,000 tokens of four characters each.
const coordinatorRoom = 160_000

// ended is why a program is over when nobody here ended it and it did not end itself.
const ended = "it was ended from outside"

func (y *stay) life() *life {
	l := &life{stay: y, news: make(chan struct{}, 1), asks: map[string]context.CancelFunc{}, breakOff: func() {}, mid: midway{last: time.Now()}}
	l.ctx, l.stop = context.WithCancel(y.ctx)
	l.post = &post{l: l, news: make(chan struct{}, 1)}
	y.mu.Lock()
	y.now = l
	y.mu.Unlock()
	return l
}

// do has something done in the life's own goroutine, after what came before.
func (l *life) do(f func() error) {
	l.todo.Lock()
	l.next = append(l.next, f)
	l.todo.Unlock()
	select {
	case l.news <- struct{}{}:
	default:
	}
}

// run returns when the stay is over, or with why its core cannot go on.
func (l *life) run() error {
	defer l.works.Wait()
	defer l.stop()
	defer func() {
		if l.box != nil {
			l.box.close()
		}
	}()
	err := l.begin()
	if err != nil || l.core == nil {
		return err
	}
	if l.post.has, err = l.disk.Stored(); err != nil {
		return err
	}
	l.works.Go(l.post.run)
	t := time.NewTicker(l.s.cfg.Beat)
	defer t.Stop()
	for last := time.Now(); !l.done(); {
		var heard <-chan keeper.Heard
		if l.box != nil {
			heard = l.box.line.Heard()
		}
		var err error
		select {
		case <-l.ctx.Done():
			return l.ctx.Err()
		case <-l.news:
			err = l.work()
		case h, ok := <-heard:
			if err = l.ctx.Err(); err == nil {
				err = l.hear(h, ok)
			}
		case now := <-t.C:
			// A person who has to sign in takes as long as it takes.
			if l.box == nil || !l.box.waits.Load() {
				err = l.core.Tick(now.Sub(last).Milliseconds())
			}
			last = now
		}
		if err == nil {
			err = l.saves()
		}
		if err != nil {
			return err
		}
		l.stay.works(l.core.State().More())
	}
	return l.disk.Over()
}

// done says that nothing is left to do.
func (l *life) done() bool {
	left := l.core.State().Left != ""
	if left && l.preparing != nil {
		l.preparing()
	}
	_, moved := l.ended()
	return left && l.box == nil && l.preparing == nil && (l.finished || moved)
}

func (l *life) work() error {
	l.todo.Lock()
	next := l.next
	l.next = nil
	l.todo.Unlock()
	if err := l.ctx.Err(); err != nil {
		return err // some of it may have come to nothing only for that
	}
	for _, f := range next {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}

// begin reads the journal, or begins the stay in it. There is no core when the stay has to end before it began.
func (l *life) begin() error {
	db, err := l.s.store()
	if err != nil {
		return err
	}
	l.disk = db.Agent(l.agent)
	here, err := l.disk.Stay()
	if err != nil {
		return err
	}
	opt := &agent.Options{
		Limits: l.s.cfg.Limits, Boot: apart.Boot(), Now: func() int64 { return time.Now().UnixMilli() },
		Reads: l.s.cfg.Reads, Room: agent.Room, File: l.file,
	}
	if after := l.s.cfg.IdleAfter; after != nil {
		opt.Idle = func() int64 { return after().Milliseconds() }
	}
	if l.coordinates() {
		// It reads no file, and what else it has to know of its project comes with its context.
		opt.Coordinates, opt.Room, opt.File = true, coordinatorRoom, func(string) string { return "" }
		if c := l.a.Agent.Context; c != "" {
			opt.Context = "Project context:\n" + c
		}
	}
	if l.a.Run.Harness == "script" {
		// Its harness ends it at its time limit (ten minutes without one) and says so.
		opt.Script, opt.Limits.Step = true, max(opt.Limits.Step, 11*60_000, int64(l.a.TimeoutS+60)*1000)
	}
	if here.Run != l.id {
		return l.first(opt)
	}
	l.begins()
	l.back(&here)
	if l.core, err = agent.Load(l.disk, l, opt); err != nil {
		return err
	}
	l.ran()
	l.post.probe() // what waits, or no program is started for a while
	for _, next := range []func() error{l.look, l.core.Online, l.mail, l.says, l.ends} {
		if err := next(); err != nil {
			return err
		}
	}
	return nil
}

// first begins the stay, with the journal that the project side has.
func (l *life) first(opt *agent.Options) error {
	if _, err := l.only(""); err != nil {
		return err
	}
	past, err := agent.Common(l.disk, l.a.Agent.Lines, l.theirs)
	if lost(err) {
		l.log.Info("an agent went on elsewhere before it was here", "err", err)
		return nil
	}
	if err != nil {
		return err
	}
	row, err := l.row()
	if err != nil || !l.begins() {
		return err
	}
	l.disk.Begins(row)
	st := &agent.Stay{ID: l.id, Computer: l.a.Run.Machine, Harness: l.a.Run.Harness, Model: l.a.Run.Model, Session: l.a.Agent.Session}
	if l.core, err = agent.Begin(l.disk, l, opt, st, past, l.stay.mail()...); err != nil {
		l.core = nil
		return err
	}
	if err := l.core.Online(); err != nil {
		return err
	}
	return l.ends()
}

// theirs are the lines after one that the project side has.
func (l *life) theirs(after uint64) (lines []agent.Line, err error) {
	for more := true; more; {
		get := &pb.JournalGet{Run: l.id, After: after + uint64(len(lines))}
		res, err := l.ask(l.ctx, &pb.Request{Params: &pb.Request_JournalGet{JournalGet: get}})
		if err != nil {
			return nil, fmt.Errorf("its journal: %w", err)
		}
		for _, w := range res.GetAgentLines().GetLines() {
			line, err := agent.Unwire(w)
			if err != nil {
				return nil, fmt.Errorf("line %d of its journal: %w", w.N, err)
			}
			lines = append(lines, line)
		}
		more = res.GetAgentLines().GetMore()
	}
	return lines, nil
}

// mail gives the core what waits for it.
func (l *life) mail() error { return l.core.Take(l.stay.mail()...) }

// says has the core write down what was said here in the agent's name.
func (l *life) says() error {
	for {
		l.mu.Lock()
		said := l.said
		l.mu.Unlock()
		if len(said) == 0 {
			return nil
		}
		if l.core.State().Left == "" {
			if err := l.core.Say(said[0]); err != nil {
				return err
			}
		}
		l.mu.Lock()
		l.said = l.said[1:]
		l.mu.Unlock()
	}
}

// ends tells the core when the project side ended the stay.
func (l *life) ends() error {
	why, moved := l.ended()
	if moved {
		l.post.quit()
	}
	if why == "" {
		return nil
	}
	return l.core.Over(why)
}

// runs says that its program has a session, so that the project side knows that it runs.
func (l *life) runs(session string) {
	if !l.accepted && session != "" {
		l.accepted = true
		l.post.accept(&pb.RunAccept{Run: l.id, NativeSession: session, RestoreError: l.place.RestoreError()})
	}
}

// ran says so when the session was heard before this life.
func (l *life) ran() {
	if p := l.core.State().Program; p.Worked {
		l.runs(p.Session)
	}
}

// look finds out what is left of the box that the journal ends with.
func (l *life) look() error {
	last := l.core.State().Box
	b, err := l.only(last)
	switch {
	case err != nil:
		return err
	case b == nil:
		return l.core.Lost(last, ended)
	case l.breaks >= 3:
		return l.lost(b)
	}
	line, err := b.Open(l.ctx, l.core.After(b.ID))
	switch {
	case errors.Is(err, keeper.ErrGone):
		return l.lost(b)
	case err != nil:
		l.breaks++
		return fmt.Errorf("its keeper: %w", err)
	}
	l.box, l.looking = l.newBox(b, line), true
	return nil
}

// hear is what the keeper says.
func (l *life) hear(h keeper.Heard, ok bool) error {
	switch {
	case !ok:
		return l.broke()
	case h.Question != nil:
		l.question(h.Question)
	case h.Trouble != "":
		l.log.Warn("what its connections give did not reach an agent", "err", h.Trouble)
	case h.Now != nil && l.looking:
		l.looking = false
		if err := l.core.Found(l.box.ID, h.Now.Waits, h.Now.Unread); err != nil {
			return err
		}
		if l.core.State().Program.Open {
			l.keep(true)
		}
	case h.Now == nil:
		if err := l.heard(l.box.ID, h.Records); err != nil {
			return err
		}
		l.well, l.breaks = true, 0
		l.box.line.Have(l.core.After(l.box.ID))
	}
	return nil
}

// heard is what happened in a box.
func (l *life) heard(id string, rs []agent.Record) error {
	for k := range rs {
		r := &rs[k]
		l.runs(r.Session)
		if stop := l.asks[r.Asked]; stop != nil {
			stop()
			delete(l.asks, r.Asked)
		}
		if l.box != nil {
			if why := l.box.refused(r); why != "" {
				if err := l.core.Ready(id, why); err != nil {
					return err
				}
			}
		}
	}
	if err := l.core.Heard(id, rs...); err != nil {
		return err
	}
	l.ran()
	return nil
}

// broke: the line to the keeper is no more. A keeper that is still there is asked again by the next life, which gives it
// the orders again that it did not hear.
func (l *life) broke() error {
	b := l.box
	b.close()
	l.box = nil
	err := b.line.Err()
	l.log.Info("the line to a keeper ended", "box", b.ID, "err", err)
	if !b.shut && !errors.Is(err, keeper.ErrHung) && !errors.Is(err, keeper.ErrGap) {
		for end := time.Now().Add(l.s.beats(2)); time.Now().Before(end); time.Sleep(l.s.cfg.Beat / 10) {
			if !b.Alive() {
				return l.lost(b.Box)
			}
		}
		if l.breaks++; time.Since(b.since) > time.Minute {
			l.breaks = 1
		}
		return fmt.Errorf("the line to its keeper: %w", err)
	}
	return l.lost(b.Box)
}

// lost hears what a keeper has left that is over, or has to be.
func (l *life) lost(b *keeper.Box) error {
	b.End()
	var rs []agent.Record
	some := func(least int) error {
		if len(rs) < least {
			return nil
		}
		err := l.heard(b.ID, rs)
		rs = nil
		return err
	}
	err := b.Rest(l.core.After(b.ID), func(r *agent.Record) error {
		rs = append(rs, *r)
		return some(256)
	})
	if errors.Is(err, keeper.ErrGap) {
		l.log.Error("records of a box are missing", "box", b.ID)
		err = nil
	}
	if err == nil {
		err = some(1)
	}
	if err == nil {
		why := ended
		if b.Boot != apart.Boot() {
			why = "this machine was started again"
		}
		err = l.core.Lost(b.ID, why)
	}
	if err == nil {
		l.s.remove(b)
	}
	return err
}

// file keeps a talk that is too long to be told whole.
func (l *life) file(talk string) string {
	path := filepath.Join(l.s.talks(), l.agent+".md")
	err := os.MkdirAll(l.s.talks(), 0o700)
	if err == nil {
		err = os.WriteFile(path+".new", []byte(talk), 0o600)
	}
	if err == nil {
		err = os.Rename(path+".new", path)
	}
	if err != nil {
		l.log.Warn("a long talk is not kept", "err", err)
		return ""
	}
	return path
}

// Ship sends lines to the project side (agent.World).
func (l *life) Ship(after uint64, lines []agent.Line) { l.post.ship(after, lines) }

// Usage sends what the agent has used (agent.World).
func (l *life) Usage(after uint64, u *pb.Usage) {
	u.Login = l.a.Run.Harness + ":" + l.place.Login()
	l.post.use(used{after, &pb.UsageReport{Run: l.id, Usage: u}})
}

// Left has the project side told that the stay is over, after its folder is saved (agent.World).
func (l *life) Left(s *agent.State) {
	l.over = &pb.RunFinish{Run: l.id, State: "finished", NativeSession: s.Program.Session}
	if s.Left == agent.Failed {
		l.over.State, l.over.Error, l.over.NoLogin = "failed", s.Reason, l.noLogin.Load()
	}
}
