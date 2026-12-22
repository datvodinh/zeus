package homes

import (
	"context"
	"time"
)

// mirrorWait is how long a computer's request waits for the computer that holds what it is about to take its first
// mirror. After a broker restart an agent's next command, or a turn, can come before that computer took it.
const mirrorWait = 30 * time.Second

// readyHome is the home of a computer whose project side runs, or nil. One that is connected and has not said hello
// or taken the mirror yet is waited for, until it does, goes, mirrorWait passes or ctx ends.
func (s *Service) readyHome(ctx context.Context, machine string) *home {
	timer := time.NewTimer(mirrorWait)
	defer timer.Stop()
	for {
		s.mu.Lock()
		h, readied := s.homes[machine], s.readied
		ready, greeted := h != nil && h.ready, h != nil && h.greeted
		s.mu.Unlock()
		if ready {
			return h
		}
		if !greeted && s.online.Get(machine) == nil {
			return nil
		}
		select {
		case <-readied:
		case <-timer.C:
			return nil
		case <-ctx.Done():
			return nil
		}
	}
}

// tookMirror records the mirror a computer took, and says whether it was the first on its session.
func (s *Service) tookMirror(h *home, sum [32]byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := !h.ready
	h.sent, h.ready = sum, true
	if first {
		s.homesChanged()
	}
	return first
}

// homesChanged wakes whoever waits for a home; s.mu is held.
func (s *Service) homesChanged() {
	close(s.readied)
	s.readied = make(chan struct{})
}
