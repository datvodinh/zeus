package keeper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
)

// ErrHung: the keeper lives and does not answer. Only its end helps.
var ErrHung = errors.New("the keeper does not answer")

const (
	// beat is how often a daemon asks whether the keeper is there, and missed how often it gets no answer until the
	// keeper counts as hung. Beats are counted and not timed, so that a computer that slept takes nobody for hung.
	beat   = 3 * time.Second
	missed = 20
)

// Line is a daemon's connection to a keeper. What it is told never waits. When it breaks, the box says whether there is
// still a keeper, and a new line goes on where this one ended.
type Line struct {
	c     net.Conn
	heard chan Heard
	done  chan struct{}

	reading, answered atomic.Bool

	mu   sync.Mutex
	out  []*told
	news chan struct{}
	err  error
}

// Heard is what came over a line: records in their order, or something that belongs after all that came before.
type Heard struct {
	Records  []agent.Record
	Question *Question
	Now      *Now
	Trouble  string
}

// Open connects to the keeper, which then says everything after a record.
func (b *Box) Open(ctx context.Context, after uint64) (*Line, error) { return b.open(ctx, after, beat) }

func (b *Box) open(ctx context.Context, after uint64, beat time.Duration) (*Line, error) {
	c, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", b.Socket)
	if err != nil {
		if !b.Alive() {
			err = ErrGone
		}
		return nil, err
	}
	l := &Line{c: c, heard: make(chan Heard), done: make(chan struct{}), news: make(chan struct{}, 1)}
	l.tell(&told{From: &after})
	go l.read(after)
	go l.write()
	go l.watch(beat)
	return l, nil
}

// Heard gives what the keeper says. It is closed when the line is broken.
func (l *Line) Heard() <-chan Heard { return l.heard }

// Err says why it broke.
func (l *Line) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Order has the keeper do something. A start needs an opening beside it.
func (l *Line) Order(o agent.Order, op *Opening) { l.tell(&told{Order: &o, Opening: op}) }

// Let is what the agent's connections give from now on.
func (l *Line) Let(g doors.Given) { l.tell(&told{Let: &g}) }

// Have says that the journal has the records up to n on its disk, so the keeper does not need them any more.
func (l *Line) Have(n uint64) { l.tell(&told{Have: n}) }

// Close ends the line. The keeper goes on.
func (l *Line) Close() { l.broken(net.ErrClosed) }

func (l *Line) broken(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err == nil {
		l.err = err
		close(l.done)
		_ = l.c.Close()
	}
}

func (l *Line) tell(t *told) {
	l.mu.Lock()
	l.out = append(l.out, t)
	l.mu.Unlock()
	select {
	case l.news <- struct{}{}:
	default:
	}
}

func (l *Line) write() {
	w := bufio.NewWriterSize(l.c, 64<<10)
	enc := json.NewEncoder(w)
	for {
		select {
		case <-l.done:
			return
		case <-l.news:
		}
		l.mu.Lock()
		out := l.out
		l.out = nil
		l.mu.Unlock()
		var err error
		for _, t := range out {
			err = errors.Join(err, enc.Encode(t))
		}
		if errors.Join(err, w.Flush()) != nil {
			return // read hears why: what the keeper said last is still to come
		}
	}
}

func (l *Line) read(n uint64) {
	defer close(l.heard)
	r := bufio.NewReaderSize(l.c, 64<<10)
	var records []agent.Record
	give := func(h Heard) bool {
		select {
		case l.heard <- h:
			return true
		case <-l.done:
			return false
		}
	}
	for {
		if len(records) > 0 && (r.Buffered() == 0 || len(records) >= 256) {
			if !give(Heard{Records: records}) {
				return
			}
			records = nil
		}
		l.reading.Store(true)
		b, err := r.ReadBytes('\n')
		l.reading.Store(false)
		l.answered.Store(true)
		if err != nil {
			l.broken(err)
			return
		}
		var s says
		if err := json.Unmarshal(b, &s); err != nil {
			l.broken(err)
			return
		}
		if s.Record != nil {
			rec, err := decode(s.Record)
			if err == nil && rec.N != n+1 {
				err = fmt.Errorf("%w: %d after %d", ErrGap, rec.N, n)
			}
			if err != nil {
				l.broken(err)
				return
			}
			n = rec.N
			records = append(records, *rec)
			continue
		}
		if s.Gap {
			l.broken(ErrGap)
			return
		}
		if s.Pong {
			continue
		}
		if len(records) > 0 && !give(Heard{Records: records}) {
			return
		}
		records = nil
		if !give(Heard{Question: s.Question, Now: s.Now, Trouble: s.Trouble}) {
			return
		}
	}
}

// watch asks now and then whether the keeper is still there. While nobody takes what it said, its silence is ours.
func (l *Line) watch(beat time.Duration) {
	t := time.NewTicker(beat)
	defer t.Stop()
	for silent := 0; ; silent++ {
		select {
		case <-l.done:
			return
		case <-t.C:
		}
		if l.answered.Swap(false) || !l.reading.Load() {
			silent = 0
		}
		if silent >= missed {
			l.broken(ErrHung)
			return
		}
		l.tell(&told{Ping: true})
	}
}
