package spool

import (
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// Spool numbers a run's events (dseq from 1) and keeps them until the broker acknowledges them.
// It survives broker reconnects; a daemon restart ends the harness process anyway, so it lives in memory.
type Spool struct {
	mu    sync.Mutex
	next  uint64
	first uint64 // dseq of evs[0]
	evs   []*pb.StreamEvent
	kick  chan struct{}
}

// New makes an empty spool.
func New() *Spool { return &Spool{next: 1, first: 1, kick: make(chan struct{}, 1)} }

// Add appends an event.
func (s *Spool) Add(ev *pb.StreamEvent) {
	s.mu.Lock()
	s.evs = append(s.evs, ev)
	s.next++
	s.mu.Unlock()
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Kick fires when events are added.
func (s *Spool) Kick() <-chan struct{} { return s.kick }

// Pending returns up to max unacknowledged events and the dseq of the first.
func (s *Spool) Pending(max int) (uint64, []*pb.StreamEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := min(len(s.evs), max)
	return s.first, append([]*pb.StreamEvent(nil), s.evs[:n]...)
}

// Ack drops events up to and including dseq.
func (s *Spool) Ack(upto uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if upto < s.first {
		return
	}
	drop := int(upto - s.first + 1)
	if drop > len(s.evs) {
		drop = len(s.evs)
	}
	s.evs = s.evs[drop:]
	s.first += uint64(drop)
}

// Empty reports whether everything was acknowledged.
func (s *Spool) Empty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.evs) == 0
}

// Drain waits until everything added so far was acknowledged, or the wait ran out. A direct call that must not
// overtake the run's events waits here first.
func (s *Spool) Drain(wait time.Duration) {
	end := time.Now().Add(wait)
	for !s.Empty() && time.Now().Before(end) {
		select {
		case s.kick <- struct{}{}:
		default:
		}
		time.Sleep(5 * time.Millisecond)
	}
}
