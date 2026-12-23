// Package alive has the broker watch itself. A broker that is stuck (a lock nobody gives back, a database pool with no
// connection left) answers nobody and does not end, so whatever runs it has no reason to start it again.
package alive

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tries is how many looks in a row have to fail: one that fails alone is a slow moment.
const tries = 6

// Need is one thing requests need. Get may hang: that is what is looked for.
type Need struct {
	What string
	Get  func(ctx context.Context) error
}

// MissingError names the needs that did not come, or came with an error.
type MissingError struct {
	What []string
	errs []string
}

func (e *MissingError) Error() string { return strings.Join(e.errs, "; ") }

// Check gets every need at once and says which did not come before ctx ended. What hangs stays behind with its goroutine.
func Check(ctx context.Context, needs ...Need) error {
	came := make([]chan error, len(needs))
	for i, n := range needs {
		came[i] = make(chan error, 1)
		go func() { came[i] <- n.Get(ctx) }()
	}
	missing := &MissingError{}
	for i, n := range needs {
		var err error
		select {
		case err = <-came[i]:
		case <-ctx.Done():
			select {
			case err = <-came[i]:
			default:
				err = errors.New("no answer")
			}
		}
		if err != nil {
			missing.What = append(missing.What, n.What)
			missing.errs = append(missing.errs, fmt.Sprintf("%s: %v", n.What, err))
		}
	}
	if len(missing.What) == 0 {
		return nil
	}
	return missing
}

// Database is a connection of the pool that answers. One that does not come counts only while Postgres takes new
// connections: a database that is away comes back by itself, and a broker that starts over does not help it.
func Database(what string, pool *pgxpool.Pool) Need {
	return Need{what, func(ctx context.Context) error {
		half, cancel := context.WithCancel(ctx)
		if at, ok := ctx.Deadline(); ok {
			half, cancel = context.WithTimeout(ctx, time.Until(at)/2)
		}
		err := pool.Ping(half)
		cancel()
		if err == nil {
			return nil
		}
		c, away := pgx.ConnectConfig(ctx, pool.Config().ConnConfig)
		if away != nil {
			return nil // Postgres is away, which is not the broker being stuck
		}
		defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()
		if away = c.Ping(ctx); away != nil {
			return nil
		}
		return fmt.Errorf("Postgres answers and the pool has no connection to give: %w", err) //nolint:staticcheck // ST1005: a name
	}}
}

// Watch looks at the broker again and again.
type Watch struct {
	limit time.Duration
	look  func(ctx context.Context) error
	stuck func(why error)

	mu  sync.Mutex
	why error
}

// New is a watch that calls stuck, once, when every look failed for the whole of limit.
func New(limit time.Duration, look func(ctx context.Context) error, stuck func(why error)) *Watch {
	return &Watch{limit: limit, look: look, stuck: stuck}
}

// Err is what the last look missed, nil while everything comes and on a broker that is not watched.
func (w *Watch) Err() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.why
}

// Run looks until ctx ends or the broker is stuck.
func (w *Watch) Run(ctx context.Context) {
	if w == nil || w.limit <= 0 {
		return
	}
	every := w.limit / tries
	t := time.NewTicker(every)
	defer t.Stop()
	for failed := 0; ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		within, cancel := context.WithTimeout(ctx, every)
		why := Check(within, Need{"a look at itself", w.look})
		cancel()
		if ctx.Err() != nil {
			return
		}
		w.mu.Lock()
		w.why = why
		w.mu.Unlock()
		if failed++; why == nil {
			failed = 0
		}
		if failed == tries {
			w.stuck(why)
			return
		}
	}
}
