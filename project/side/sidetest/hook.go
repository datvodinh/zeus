package sidetest

import (
	"context"
	"regexp"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Hook does something right before one of the project side's queries that are to come, or of those that write. Once the
// project side is stopped, no query comes to anything.
type Hook struct {
	Writes  bool
	left    atomic.Int64
	do      func(*pgx.Conn)
	stopped atomic.Bool
	broke   atomic.Bool
}

var writes = regexp.MustCompile(`(?m)^(INSERT|UPDATE|DELETE|WITH)\b`)

// TraceQueryStart sees each query before it is sent.
func (h *Hook) TraceQueryStart(ctx context.Context, c *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	if (!h.Writes || writes.MatchString(q.SQL)) && h.left.Add(-1) == 0 {
		h.do(c)
	}
	if h.stopped.Load() {
		gone, cancel := context.WithCancel(ctx)
		cancel()
		return gone
	}
	return ctx
}

// TraceQueryEnd does nothing.
func (*Hook) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Pool is one to the same database whose queries the hook sees.
func (h *Hook) Pool(t testing.TB, of *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	pc := of.Config()
	pc.ConnConfig.Tracer = h
	pool, err := pgxpool.NewWithConfig(context.Background(), pc)
	if err != nil {
		t.Fatalf("sidetest: a pool with a hook: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Stopped says that no query comes to anything any more, or that one of them did not (Break).
func (h *Hook) Stopped() bool { return h != nil && (h.stopped.Load() || h.broke.Load()) }

// Break has the line to the database break right before the n-th query of what: neither that one comes to anything nor
// what is in a transaction with it, and all that is after them does. It says whether what has so many.
func (h *Hook) Break(n int, what func()) bool {
	h.do = func(c *pgx.Conn) {
		h.broke.Store(true)
		_ = c.Close(context.Background())
	}
	h.left.Store(int64(n))
	what()
	h.left.Store(0)
	return h.broke.Swap(false)
}

// Stop has no query come to anything from the n-th one of what on, and none after what. It says whether what has so many.
func (h *Hook) Stop(n int, what func()) bool {
	h.do = func(*pgx.Conn) { h.stopped.Store(true) }
	h.left.Store(int64(n))
	what()
	return h.stopped.Swap(true)
}

// Before has do happen right before the n-th query of what, and says whether what has so many. what goes on after a
// while when do needs something that what holds.
func (h *Hook) Before(n int, do, what func()) bool {
	over := make(chan struct{})
	h.do = func(*pgx.Conn) {
		go func() { defer close(over); do() }()
		select {
		case <-over:
		case <-time.After(20 * time.Millisecond):
		}
	}
	h.left.Store(int64(n))
	what()
	if h.left.Swap(0) > 0 {
		return false
	}
	<-over
	return true
}
