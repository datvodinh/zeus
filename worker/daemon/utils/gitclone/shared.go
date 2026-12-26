package gitclone

import (
	"context"
	"time"
)

// Shared is a clone that several need at the same time.
type Shared struct {
	free chan struct{}
	last time.Time // when the last fetch began that came to its end
}

// NewShared was never fetched.
func NewShared() *Shared { return &Shared{free: make(chan struct{}, 1)} }

// Fresh has fetch run, unless one that began after since has come to its end. One runs at a time, so those who come while
// one does share the next.
func (s *Shared) Fresh(ctx context.Context, since time.Time, fetch func() error) error {
	select {
	case s.free <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.free }()
	if s.last.After(since) {
		return nil
	}
	from := time.Now()
	err := fetch()
	if err == nil {
		s.last = from
	}
	return err
}
