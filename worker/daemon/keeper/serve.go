package keeper

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"sync"
)

// ear is a connection of a daemon.
type ear struct {
	c    net.Conn
	n    int // it is the n-th that came
	gone chan struct{}

	mu sync.Mutex
	w  *bufio.Writer
}

func (k *keeper) accept(l net.Listener) {
	for n := 1; ; n++ {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go k.serve(&ear{c: c, n: n, gone: make(chan struct{}), w: bufio.NewWriterSize(c, 64<<10)})
	}
}

// serve hears one connection. A program that finds the socket has nothing to say here.
func (k *keeper) serve(e *ear) {
	defer func() { _ = e.c.Close() }()
	if k.den != nil && !k.den.Outside(e.c) {
		k.log.Warn("a process of the box itself, or one that is gone, wanted to give orders")
		return
	}
	defer func() {
		close(e.gone)
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.ear == e {
			k.ear = nil
		}
	}()
	for r := bufio.NewReaderSize(e.c, 64<<10); ; {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var t told
		if err := json.Unmarshal(line, &t); err != nil {
			k.log.Warn("a line that is not understood", "err", err)
			continue
		}
		if t.From == nil {
			k.hear(e, &t)
			continue
		}
		if !k.newest(e) {
			return
		}
		go k.tell(e, *t.From)
	}
}

// newest makes a daemon the one that counts, unless one that came after it does already: a daemon that is gone by now
// can be heard late.
func (k *keeper) newest(e *ear) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	before := k.ear
	if k.deaf || before != nil && before.n > e.n {
		return false
	}
	if k.ear = e; before != nil {
		_ = before.c.Close()
	}
	return true
}

func (k *keeper) hear(e *ear, t *told) {
	switch {
	case t.Order != nil:
		k.take(t.Order, t.Opening)
	case t.Let != nil:
		if err := k.let(t.Let); err != nil {
			e.say(true, &says{Trouble: err.Error()})
		}
	case t.Have > 0:
		k.recs.have(t.Have)
	case t.Ping:
		k.mu.Lock()
		k.mu.Unlock() //nolint:gocritic // to have had the lock is the point: a keeper that is stuck does not answer
		e.say(true, &says{Pong: true})
	}
}

// say writes lines, and with last everything that was written before.
func (e *ear) say(last bool, lines ...*says) (ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var err error
	for _, s := range lines {
		b, merr := json.Marshal(s)
		_, err = e.w.Write(append(b, '\n'))
		if err = errors.Join(merr, err); err != nil {
			break
		}
	}
	if err == nil && last {
		err = e.w.Flush()
	}
	if err != nil {
		_ = e.c.Close()
	}
	return err == nil
}

// tell sends a daemon the records after one, as they come. When it knows them all it hears what is open: what each
// question that waits asks, and once which calls and questions wait and which texts nobody has read.
func (k *keeper) tell(e *ear, from uint64) {
	r := &reader{dir: k.b.Dir(), n: from}
	defer r.close()
	sent := map[string]bool{}
	for first := true; ; {
		_, more := k.recs.last()
		for {
			line, err := r.next()
			if err != nil {
				k.log.Error("the records cannot be read", "err", err)
				e.say(true, &says{Gap: true})
				_ = e.c.Close()
				return
			}
			if line == nil {
				break
			}
			if !e.say(false, &says{Record: line}) {
				return
			}
		}
		news, all := k.open(r.n, first, sent)
		first = first && !all
		e.say(true, news...)
		select {
		case <-more:
		case <-e.gone:
			return
		}
	}
}

// open is what is open, for a daemon that has heard all records up to one, if that is all of them.
func (k *keeper) open(heard uint64, first bool, sent map[string]bool) (news []*says, all bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if last, _ := k.recs.last(); last != heard {
		return nil, false
	}
	now := &Now{}
	for id, w := range k.waits {
		now.Waits = append(now.Waits, id)
		if w.q != nil && !sent[id] {
			sent[id] = true
			news = append(news, &says{Question: w.q})
		}
	}
	if first {
		slices.Sort(now.Waits)
		if k.program != nil {
			now.Unread = slices.Clone(k.program.unread)
		}
		news = append(news, &says{Now: now})
	}
	return news, true
}
