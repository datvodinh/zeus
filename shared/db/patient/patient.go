// Package patient reads a database that may be away for a moment: it starts again, or has no connection to give. A read
// that failed is else easily taken for a no, and once the database is back, what follows from that is stored.
package patient

import (
	"context"
	"errors"
	"io"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// most is how long the database may be away before a read says so. Postgres is back from a restart within seconds.
const most = 10 * time.Second

// Reads is a pool whose reads wait until they are answered. What writes does not wait: it may have been done, and what
// follows from a read that waited in vain should not be stored.
type Reads struct {
	*pgxpool.Pool
	gone *gone
}

// New is a pool with patient reads.
func New(pool *pgxpool.Pool) Reads { return Reads{pool, &gone{}} }

// gone is since when the database is away. All reads wait for it together: of many in a row, each would else wait as long.
type gone struct {
	mu          sync.Mutex
	since, last time.Time
}

// tooLong is asked after each read that nobody answered.
func (g *gone) tooLong() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if now.Sub(g.last) > most {
		g.since = now
	}
	g.last = now
	return now.Sub(g.since) > most
}

func (g *gone) over() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.last = time.Time{}
}

var writes = regexp.MustCompile(`\b(INSERT|UPDATE|DELETE)\b`)

// Query comes back with the first row.
func (r Reads) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if writes.MatchString(sql) {
		return r.Pool.Query(ctx, sql, args...)
	}
	var rows pgx.Rows
	err := r.insist(ctx, func() (err error) {
		rows, err = begin(r.Pool.Query(ctx, sql, args...)) //nolint:sqlclosecheck // whoever asked for them closes them
		return err
	})
	return rows, err
}

// QueryRow asks when the row is scanned.
func (r Reads) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if writes.MatchString(sql) {
		return r.Pool.QueryRow(ctx, sql, args...)
	}
	return row(func(dest []any) error {
		return r.insist(ctx, func() error { return r.Pool.QueryRow(ctx, sql, args...).Scan(dest...) })
	})
}

type row func(dest []any) error

func (r row) Scan(dest ...any) error { return r(dest) }

// begun are rows of which the first one was asked for already.
type begun struct {
	pgx.Rows
	first, has bool
}

func begin(rows pgx.Rows, err error) (pgx.Rows, error) {
	if err != nil {
		return rows, err
	}
	b := &begun{Rows: rows, first: true, has: rows.Next()}
	if b.has {
		return b, nil
	}
	return b, rows.Err()
}

func (b *begun) Next() bool {
	if b.first {
		b.first = false
		return b.has
	}
	return b.Rows.Next()
}

func (r Reads) insist(ctx context.Context, read func() error) error {
	until := time.Now().Add(most)
	for pause := 10 * time.Millisecond; ; pause = min(2*pause, time.Second/2) {
		err := read()
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			r.gone.over()
		}
		if !away(err) || r.gone.tooLong() || time.Now().After(until) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(pause):
		}
	}
}

// away says that nobody answered: the line broke, or the database is ending, starting or full.
func away(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if said, is := errors.AsType[*pgconn.PgError](err); is {
		return strings.HasPrefix(said.Code, "57P0") || said.Code == "53300"
	}
	_, line := errors.AsType[net.Error](err)
	return line || errors.Is(err, io.ErrUnexpectedEOF)
}
