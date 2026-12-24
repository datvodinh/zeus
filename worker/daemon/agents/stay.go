package agents

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/workplace"
)

// stay is one agent on this computer, from its assignment until there is nothing left to do for it here. It has one life
// after another: one ends when its core cannot go on, as when the disk is full, and the next reads the journal again.
type stay struct {
	s         *Service
	a         *pb.RunAssigned
	id, agent string // the run and its thread
	log       *slog.Logger
	before    []*stay       // of the same agent: they are gone first
	gone      chan struct{} // closed when the next one of the same agent can begin
	ctx       context.Context
	end       context.CancelFunc
	busy      atomic.Bool

	// These are for its own goroutine, and for the one that prepares.
	place    *workplace.Place
	setUp    func(context.Context) error // makes its place ready
	early    func()                      // ends what is done of that before it is known what is there
	ready    bool                        // its folder is
	accepted bool                        // the project side knows that its program runs
	breaks   int                         // so many lines to its keeper broke without a word
	// leased is closed when it is known what its connections give it, or that nobody gives it anything any more.
	leased  chan struct{}
	refused error
	saves   chan struct{} // its work folder is to be saved

	mu    sync.Mutex
	items []agent.Item      // all that the project side said last that waits
	said  []*pb.StreamEvent // in its name, and in no line yet
	begun bool
	why   string // the project side ended it
	moved bool   // another run has the agent: its lines are for nobody
	now   *life
}

func (s *Service) stay(a *pb.RunAssigned) *stay {
	y := &stay{
		s: s, a: a, id: a.Run.Id, agent: a.Thread.Id, log: s.log.With("run", a.Run.Id),
		gone: make(chan struct{}), leased: make(chan struct{}), saves: make(chan struct{}, 1), early: func() {},
	}
	y.ctx, y.end = context.WithCancel(s.life)
	y.busy.Store(true) // until it is known
	return y
}

func (y *stay) giveUp() time.Duration {
	y.mu.Lock()
	defer y.mu.Unlock()
	if y.begun {
		return y.s.beats(tries)
	}
	return y.s.beats(triesNew)
}

// live is all of it.
func (y *stay) live() {
	defer y.end()
	y.turned()
	for _, o := range y.before {
		select {
		case <-o.gone:
		case <-y.ctx.Done():
			y.leave()
			return
		}
	}
	y.before = nil
	y.place = y.s.places.Open(y.a, workplace.Stream{Tell: y.say, Settle: func() {}})
	saved := make(chan struct{})
	y.s.works.Go(func() { defer close(saved); y.saver() })
	defer func() { close(y.saves); <-saved; y.place.Close() }()
	defer y.leave()
	y.setUp = y.makeReady
	if !y.begun {
		y.setUpEarly()
	}
	defer func() { y.early() }()
	var since time.Time // the first in a row that came to nothing
	for pause := time.Duration(0); ; pause = min(2*pause+y.s.beats(2), time.Minute) {
		select {
		case <-time.After(pause):
		case <-y.ctx.Done():
			return
		}
		last := y.life()
		err := last.run()
		if err == nil || y.ctx.Err() != nil {
			return
		}
		if last.well {
			pause, since = 0, time.Time{}
		}
		if since.IsZero() {
			since = time.Now()
		}
		y.log.Error("an agent has to begin again", "err", err)
		_, no := errors.AsType[refusal](err)
		switch {
		case errors.Is(err, agent.ErrBehind):
			// The project side finds that nobody has this run, and makes a new one.
			y.clear(last)
			return
		case no:
			// Nor would it take those lines from the next stay.
			if n, err := last.disk.Stored(); err == nil {
				_ = last.disk.Replace(n, nil)
			}
			fallthrough
		case time.Since(since) > y.giveUp():
			y.clear(last)
			y.fail(err)
			return
		}
	}
}

// refusal is why the project side does not take the lines of a journal. Sent again they would be the same.
type refusal string

func (r refusal) Error() string { return "the project does not take its journal: " + string(r) }

// leave: nothing of it is here any more, and another stay of the same agent can begin.
func (y *stay) leave() {
	if y.s.life.Err() == nil {
		y.s.mu.Lock()
		delete(y.s.stays, y.id)
		y.s.mu.Unlock()
		y.works(false)
	}
	close(y.gone)
}

// works says whether the agent works now.
func (y *stay) works(yes bool) {
	if y.busy.Swap(yes) != yes {
		y.turned()
	}
}

func (y *stay) turned() {
	if y.s.cfg.OnTurn != nil {
		y.s.cfg.OnTurn(y.agent)
	}
}

// clear ends the stay without its core.
func (y *stay) clear(last *life) {
	_, err := y.only("")
	if last.disk != nil {
		err = errors.Join(err, last.disk.Over())
	}
	if err != nil {
		y.log.Warn("what an agent leaves here", "err", err)
	}
}

// only ends every box of the agent but one, and returns that one if it is there. A daemon that ended while it made a box
// left one that no journal knows.
func (y *stay) only(box string) (last *keeper.Box, err error) {
	all, err := keeper.Boxes(y.s.boxes())
	for _, b := range all {
		switch {
		case b.Agent != y.agent:
		case b.ID == box:
			last = b
		default:
			y.s.remove(b)
		}
	}
	return last, err
}

// fail tells the project side that the stay came to nothing, and why.
func (y *stay) fail(err error) {
	why := "could not start " + y.a.Run.Harness + ": " + err.Error()
	if y.accepted {
		why = y.a.Run.Harness + " cannot go on: " + err.Error()
	}
	_, _ = y.ask(y.ctx, &pb.Request{Params: &pb.Request_RunFinish{RunFinish: &pb.RunFinish{Run: y.id, State: "failed", Error: why}}})
}

// ask is for what the project side has to answer. An error is its own.
func (y *stay) ask(ctx context.Context, req *pb.Request) (res *pb.Response, err error) {
	err = y.insist(ctx, 0, func() error {
		res, err = y.s.link.Call(ctx, req)
		return err
	})
	return res, err
}

// insist does something again for as long as the project side is away. One that is there and cannot do it has so long,
// unless that is 0.
func (y *stay) insist(ctx context.Context, most time.Duration, do func() error) error {
	var since time.Time
	for pause := time.Duration(0); ; {
		err := do()
		switch {
		case err == nil || !away(err):
			return err
		case absent(err):
			since = time.Time{}
		case since.IsZero():
			since = time.Now()
		case most > 0 && time.Since(since) > most:
			return err
		}
		pause = y.s.later(pause, err)
		select {
		case <-time.After(pause):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// later is how long to wait before the next try. A project side that is away is asked more often than one that cannot do
// it: once it is back, people look at what comes.
func (s *Service) later(pause time.Duration, err error) time.Duration {
	most := 30 * time.Second
	if absent(err) {
		most = s.beats(10)
	}
	return min(2*pause+s.cfg.Beat/2, most)
}

// away says that the project side was not reached, or could not do it right then.
func away(err error) bool {
	e, is := errors.AsType[*wire.Error](err)
	return is && (e.Code == "unavailable" || e.Code == "internal")
}

// absent says that it was not reached. Until it is, nobody sees its threads, and nobody could be told why one fails.
func absent(err error) bool {
	e, is := errors.AsType[*wire.Error](err)
	return is && e.Code == "unavailable" && slices.Contains([]string{"away", "timeout", "moving"}, e.Reason)
}

// lost says that the project side knows nothing of the run, or gave the agent to another one.
func lost(err error) bool {
	e, is := errors.AsType[*wire.Error](err)
	return is && (e.Code == "conflict" || e.Code == "not_found" || e.Code == "forbidden")
}

// do has something done by the life it has now, in order.
func (y *stay) do(f func(l *life) error) {
	y.mu.Lock()
	l := y.now
	y.mu.Unlock()
	if l != nil {
		l.do(func() error { return f(l) })
	}
}

// take is what waits for the agent at the project side.
func (y *stay) take(all []*pb.AgentItem) {
	y.mu.Lock()
	y.items = items(all)
	y.mu.Unlock()
	y.do((*life).mail)
}

func items(all []*pb.AgentItem) []agent.Item {
	out := make([]agent.Item, len(all))
	for k, i := range all {
		out[k] = agent.Item{ID: i.Id, Do: agent.Do(i.Do), From: agent.From(i.From), Text: i.Text, Now: i.Now, Model: i.Model}
	}
	return out
}

// cancel: the project side ended it. One that has not begun is gone without a word.
func (y *stay) cancel(why string) {
	y.mu.Lock()
	y.why = why
	begun := y.begun
	y.mu.Unlock()
	if !begun {
		y.end()
		return
	}
	y.do((*life).ends)
}

// replaced: another run has the agent, or its project is gone.
func (y *stay) replaced() {
	y.mu.Lock()
	y.moved = true
	y.mu.Unlock()
	y.cancel("it goes on elsewhere")
}

// begins says that it may, and that it has from now on.
func (y *stay) begins() bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.begun = y.begun || y.why == ""
	return y.begun
}

// ended says whether it has to end, and whether anybody takes its lines.
func (y *stay) ended() (why string, moved bool) {
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.why, y.moved
}

func (y *stay) mail() []agent.Item {
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.items
}

// say adds to the agent's stream what is done here in its name.
func (y *stay) say(ev *pb.StreamEvent) {
	y.mu.Lock()
	y.said = append(y.said, ev)
	y.mu.Unlock()
	y.do((*life).says)
}

// row is what the next daemon needs of it.
func (y *stay) row() (*disk.Stay, error) {
	a, err := proto.Marshal(y.a)
	return &disk.Stay{Agent: y.agent, Project: y.a.Thread.Project, Run: y.id, Assigned: a}, err
}

// save has the work folder saved, after what is being saved now.
func (y *stay) save() {
	select {
	case y.saves <- struct{}{}:
	default:
	}
}

func (y *stay) saver() {
	for range y.saves {
		if y.lease(y.ctx) == nil {
			y.place.SaveCheckpoint(y.ctx)
		}
	}
}

// lease waits until it is known what the agent's connections give it. An error is that nobody says so any more.
func (y *stay) lease(ctx context.Context) error {
	select {
	case <-y.leased:
		return y.refused
	case <-ctx.Done():
		return ctx.Err()
	}
}

// push pushes its work as a branch, through doors of its own.
func (y *stay) push(ctx context.Context, b *pb.RunPushBranch) {
	if y.lease(y.ctx) != nil {
		return
	}
	d, err := doors.Open(ctx, y.place.Doors(y.id+".push"))
	if err != nil {
		y.log.Warn("push the work branch", "err", err)
		return
	}
	defer d.Close()
	y.place.PushBranch(ctx, b, d)
}
