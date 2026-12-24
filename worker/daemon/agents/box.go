package agents

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/keeper"
)

// box is a keeper's, with the line to it. What the core orders goes over it one after another, each once what it needs
// is there.
type box struct {
	*keeper.Box
	line  *keeper.Line
	since time.Time
	shut  bool        // it was told to end
	waits atomic.Bool // a program was ordered, for what it is started with: that can be a person
	ctx   context.Context
	stop  context.CancelFunc

	mu     sync.Mutex
	orders []agent.Order
	news   chan struct{}
	hurry  context.CancelFunc // ends the wait of the order that is next
	why    string             // there cannot be the program that is next
}

func (l *life) newBox(b *keeper.Box, line *keeper.Line) *box {
	x := &box{Box: b, line: line, since: time.Now(), news: make(chan struct{}, 1)}
	x.ctx, x.stop = context.WithCancel(l.ctx)
	l.works.Go(func() { l.carry(x) })
	return x
}

func (b *box) close() {
	b.stop()
	b.line.Close()
}

// Order is for the keeper (agent.World). Without a line there is none: the next one is given again what still counts.
func (l *life) Order(o agent.Order) {
	b := l.box
	if b == nil {
		return
	}
	switch o.Do {
	case agent.Reply:
		b.line.Order(o, nil)
		return
	case agent.Shut:
		b.shut = true
		time.AfterFunc(l.s.beats(shutWait), b.line.Close)
	case agent.Start:
		b.waits.Store(true)
	case agent.Send, agent.Interrupt, agent.Kill:
	}
	b.mu.Lock()
	b.orders = append(b.orders, o)
	if urgent(o) && b.hurry != nil {
		b.hurry()
	}
	b.mu.Unlock()
	select {
	case b.news <- struct{}{}:
	default:
	}
}

// urgent: no order before it waits any longer.
func urgent(o agent.Order) bool {
	return o.Do == agent.Interrupt || o.Do == agent.Kill || o.Do == agent.Shut
}

// next is the order that is to be carried out now, and the time it may take until then.
func (b *box) next() (o agent.Order, ctx context.Context, ok bool) {
	for {
		b.mu.Lock()
		if len(b.orders) > 0 {
			o, b.orders = b.orders[0], b.orders[1:]
			ctx, b.hurry = context.WithCancel(b.ctx)
			if slices.ContainsFunc(b.orders, urgent) {
				b.hurry()
			}
			b.mu.Unlock()
			return o, ctx, true
		}
		b.mu.Unlock()
		select {
		case <-b.news:
		case <-b.ctx.Done():
			return o, nil, false
		}
	}
}

// carry takes the orders over the line.
func (l *life) carry(b *box) {
	for {
		o, ctx, ok := b.next()
		if !ok {
			return
		}
		var op *keeper.Opening
		switch o.Do {
		case agent.Start:
			op = l.opening(ctx, b, &o)
		case agent.Send:
			if ctx.Err() == nil && l.s.link.Up() {
				l.place.SyncDown(ctx)
			}
		case agent.Interrupt, agent.Reply, agent.Kill, agent.Shut:
		}
		if b.ctx.Err() != nil {
			return
		}
		b.line.Order(o, op)
		if op != nil {
			b.waits.Store(false)
			l.give() // more than when it was made ready
		}
	}
}

// refuse says that there cannot be the program that is next, and why.
func (b *box) refuse(why string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.why = why
}

// refused is why there cannot be the program whose end a record is. One that the keeper started for an order that came
// before this daemon is there all the same.
func (b *box) refused(r *agent.Record) (why string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !r.Ended && r.Did == "" {
		return ""
	}
	if r.Ended {
		why = b.why
	}
	b.why = ""
	return why
}
