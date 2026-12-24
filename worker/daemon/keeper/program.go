package keeper

import (
	"context"
	"errors"
	"maps"
	"path"
	"slices"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/keeper/apart"
)

// program is a harness with its session. Texts and interrupts are for it one after another, since it may hold whoever
// writes to it. To end it waits for none of them.
type program struct {
	k      *keeper
	id     string
	ctx    context.Context // ends when it has to end
	end    context.CancelFunc
	dead   context.Context // ends when its process was ended, or ended by itself
	died   context.CancelFunc
	over   chan struct{} // closed when its end is written down
	news   chan struct{} // there are orders
	jailed bool
	proc   harness.Process
	model  string

	// The keeper's lock is for these.
	group    *apart.Group
	doors    *doors.Doors
	given    *doors.Given // the last Let
	orders   []*agent.Order
	unread   []string // orders whose text it has not read
	busy     bool     // with a turn
	cut      bool     // the turn was interrupted
	ended    uint64   // the record with the end of its last turn
	turn     context.Context
	turnOver context.CancelFunc
	asked    int
	steps    *steps // nil when its calls wait for none
	gone     bool
}

func (k *keeper) make(o *agent.Order) *program {
	p := &program{k: k, id: o.Program, model: o.Model, over: make(chan struct{}), news: make(chan struct{}, 1)}
	p.ctx, p.end = context.WithCancel(context.Background())
	p.dead, p.died = context.WithCancel(context.Background())
	p.turn, p.turnOver = context.WithCancel(p.ctx)
	return p
}

// run is its life. The one before it ends first: there are never two.
func (p *program) run(o *agent.Order, op *Opening, before *program) {
	if before != nil {
		<-before.over
	}
	err := p.open(o, op)
	if err == nil {
		p.k.log.Info("a program starts", "program", p.id, "harness", o.Harness)
		p.k.recs.add(&agent.Record{Program: p.id, Did: o.ID})
		go p.work()
		err = p.listen()
	}
	p.close(err)
}

func (p *program) open(o *agent.Order, op *Opening) error {
	switch {
	case op == nil:
		return errors.New("its order came without an opening")
	case op.Refused != "":
		return errors.New(op.Refused)
	}
	a, err := p.k.get(o.Harness)
	if err != nil {
		return err
	}
	environ(op.Environ)
	p.jailed, p.steps = op.Jail.Kind != doors.Free, newSteps(op.Only)
	var group *apart.Group
	if p.k.den != nil {
		if group, err = p.k.den.Group(path.Ext(p.id)[1:]); err != nil {
			return err
		}
	}
	d, err := doors.Open(p.ctx, doors.Config{
		ID: p.id, Harness: o.Harness, Cwd: op.Cwd, Self: op.Self, Jail: op.Jail, Behind: p, Push: pushes(op.Push), Given: op.Given, File: op.File,
		Only: op.Only,
	})
	if err != nil {
		return err
	}
	p.k.mu.Lock()
	p.group, p.doors = group, d
	later := p.given
	p.k.mu.Unlock()
	if later != nil {
		if err := d.Let(*later); err != nil {
			return err
		}
	}
	env := d.Env()
	maps.Copy(env, op.Env)
	spec := harness.Spec{
		Binary: op.Binary, Cwd: op.Cwd, Model: o.Model, Resume: o.Session, SystemPrompt: op.Brief, Env: env, HomeDir: op.Home,
		AllowedTools: op.Tools, Timeout: op.Timeout, Tools: op.Offers, Call: p.call,
	}
	if group != nil {
		spec.Group = group.File()
	}
	d.Give(&spec, op.Computer)
	if ask := spec.Ask; ask != nil {
		spec.Ask = func(ctx context.Context, ap *pb.Approval) (bool, string) {
			ctx, stop := p.inTurn(ctx)
			defer stop()
			return ask(ctx, ap)
		}
	}
	p.proc, err = a.Start(p.ctx, spec)
	return err
}

// inTurn is ctx until the turn ends: then nobody waits for an answer any more.
func (p *program) inTurn(ctx context.Context) (context.Context, func()) {
	p.k.mu.Lock()
	turn := p.turn
	p.k.mu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(turn, cancel)
	return ctx, func() { stop(); cancel() }
}

// listen writes down what it says, until it ends.
func (p *program) listen() error {
	drained := make(chan struct{})
	go p.guard(drained)
	for it := range p.proc.Items() {
		p.said(&it)
		p.k.recs.room(p.ctx.Done())
	}
	close(drained)
	return p.proc.Wait()
}

// guard ends the process when it has to end. What still holds its output after some seconds ends too.
func (p *program) guard(drained <-chan struct{}) {
	select {
	case <-drained:
		return
	case <-p.ctx.Done():
	}
	p.proc.Kill()
	p.died()
	select {
	case <-drained:
	case <-time.After(5 * time.Second):
		p.leave(true)
	}
}

// leave ends the whole group it is in, or leaves what still runs there to itself.
func (p *program) leave(nothing bool) {
	switch {
	case p.group == nil:
	case nothing:
		p.group.End()
	default:
		p.group.Leave()
	}
}

// whole says that nothing it has started may go on without it. A command would be done again by the next program. What
// an agent left running between two turns, a server for its person to look at, stays.
func (p *program) whole() bool {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	return p.busy || p.jailed || p.proc == nil
}

func (p *program) said(it *harness.Item) {
	if it.Event != nil {
		p.doors.Hide(it.Event)
	}
	k := p.k
	k.mu.Lock()
	defer k.mu.Unlock()
	turn := it.Event.GetTurnEnd()
	if turn.GetReason() == "error" && p.cut {
		turn.Reason = "interrupted"
	}
	n := k.recs.add(&agent.Record{Program: p.id, Event: it.Event, Usage: it.Usage, Session: it.Session, Took: it.Took})
	p.steps.hear(it.Event)
	switch {
	case it.Took != "":
		p.read(it.Took)
	case turn != nil:
		p.busy, p.cut, p.ended = false, false, n
		p.turnOver()
		p.turn, p.turnOver = context.WithCancel(p.ctx)
	case it.Event.GetSessionState().GetState() == "running":
		p.busy = true
	}
}

func (p *program) read(order string) {
	p.unread = slices.DeleteFunc(p.unread, func(o string) bool { return o == order })
}

// give adds an order, and a text is unread from then on.
func (p *program) give(o *agent.Order) {
	p.orders = append(p.orders, o)
	if o.Do == agent.Send {
		p.unread = append(p.unread, o.ID)
	}
	select {
	case p.news <- struct{}{}:
	default:
	}
}

func (p *program) work() {
	for {
		p.k.mu.Lock()
		orders := p.orders
		p.orders = nil
		p.k.mu.Unlock()
		for _, o := range orders {
			p.carry(o)
		}
		select {
		case <-p.news:
		case <-p.ctx.Done():
			return
		}
	}
}

// carry does what an order says, and writes down that it did or could not.
func (p *program) carry(o *agent.Order) {
	var reads bool
	var err error
	if o.Do == agent.Send {
		p.k.mu.Lock()
		p.busy = true // not every harness says that a turn begins
		p.k.mu.Unlock()
		reads, err = p.send(o)
	} else {
		err = p.interrupt(o)
	}
	r := &agent.Record{Program: p.id, Did: o.ID}
	if err != nil {
		r.Err = p.doors.Hidden(err.Error())
	}
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	if p.gone {
		return
	}
	p.k.recs.add(r)
	if o.Do == agent.Send && (err != nil || !reads) {
		p.read(o.ID)
	}
}

// send says also whether the program will tell when it has read the text.
func (p *program) send(o *agent.Order) (reads bool, err error) {
	if o.Model != "" && o.Model != p.model && p.proc.SetModel(p.ctx, o.Model) == nil {
		p.model = o.Model
	}
	if r, ok := p.proc.(harness.Reader); ok {
		return true, r.SendAs(p.ctx, o.ID, o.Text)
	}
	return false, p.proc.Send(p.ctx, o.Text)
}

// interrupt is for the turn that ran when it was ordered. When that has ended since, there may be another one already.
func (p *program) interrupt(o *agent.Order) error {
	p.k.mu.Lock()
	late := p.ended > o.Heard
	p.cut = p.cut || !late
	p.k.mu.Unlock()
	if late {
		return nil
	}
	return p.proc.Interrupt(p.ctx)
}

// close is the end of it, and nothing of it comes after.
func (p *program) close(err error) {
	whole := p.whole()
	p.end()
	p.died()
	why := ""
	if err != nil {
		why = err.Error()
	}
	if p.doors != nil {
		why = p.doors.Hidden(why)
		p.doors.Close()
	}
	p.leave(whole)
	k := p.k
	k.log.Info("a program is over", "program", p.id, "whole", whole)
	k.mu.Lock()
	defer k.mu.Unlock()
	maps.DeleteFunc(k.waits, func(_ string, w *wait) bool { return w.p == p })
	p.gone, p.unread = true, nil
	k.recs.add(&agent.Record{Program: p.id, Ended: true, Err: why})
	close(p.over)
}
