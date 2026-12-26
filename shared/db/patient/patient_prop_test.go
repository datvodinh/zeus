//go:build integration

package patient

import (
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
)

// Bug: a setting that could not be read while the database was away for a moment counted as one that nobody had chosen.
// Property: whatever is read while the database goes away, at any point of that, and comes back is what is there. What
// writes is done at most once, and it is done when nobody says that it was not.
func TestWhatIsReadIsWhatIsThere(t *testing.T) {
	ctx, l := t.Context(), &line{}
	pool := l.pool(t)
	if _, err := pool.Exec(ctx, `CREATE TABLE even (n int); INSERT INTO even SELECT 2 * k FROM generate_series(0, 2000) k;
		CREATE TABLE written (n int); INSERT INTO written VALUES (0)`); err != nil {
		t.Fatal(err)
	}
	db, tries, done := New(pool), 0, 0
	rapid.Check(t, func(rt *rapid.T) {
		one := func(of string, n int) int { return rapid.IntRange(0, n-1).Draw(rt, of) }
		for range 1 + one("queries", 6) {
			l.breaks(1+one("after", 4), time.Duration(one("milliseconds", 30))*time.Millisecond, awayAs[one("as", len(awayAs))])
			switch n := one("n", 4000); one("what", 4) {
			case 0:
				var got int
				err := db.QueryRow(ctx, `SELECT n FROM even WHERE n = $1`, n).Scan(&got)
				if there := n%2 == 0; there && (err != nil || got != n) || !there && !errors.Is(err, pgx.ErrNoRows) {
					rt.Fatalf("%d is %d: %v", n, got, err)
				}
			case 1:
				var want []int
				for k := 0; k < n; k += 2 {
					want = append(want, k)
				}
				var got []int
				rows, err := db.Query(ctx, `SELECT n FROM even WHERE n < $1 ORDER BY n`, n)
				for err == nil && rows.Next() {
					got = append(got, 0)
					err = rows.Scan(&got[len(got)-1])
				}
				if err == nil {
					err = rows.Err()
				}
				// Rows that somebody has a part of cannot be begun once more.
				if err != nil && len(got) == 0 || err == nil && !slices.Equal(got, want) {
					rt.Fatalf("those below %d are %v: %v", n, got, err)
				}
			case 2:
				tries++
				if _, err := db.Exec(ctx, `UPDATE written SET n = n + 1`); err == nil {
					done++
				}
			case 3:
				tries++
				var now int
				if err := db.QueryRow(ctx, `UPDATE written SET n = n + 1 RETURNING n`).Scan(&now); err == nil {
					done++
				}
			}
		}
		var n int
		if err := db.QueryRow(ctx, `SELECT n FROM written`).Scan(&n); err != nil || n < done || n > tries {
			rt.Fatalf("it is written %d times, of %d that were done and %d tries: %v", n, done, tries, err)
		}
	})
}

// line is the way to a database. It breaks once, in the middle of what is read, and the database is away for a while.
type line struct {
	mu    sync.Mutex
	left  int // of the reads until it breaks
	away  time.Duration
	as    func() (net.Conn, error)
	until time.Time
	open  []net.Conn
}

func (l *line) pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dbtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.DialFunc = l.dial
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func (l *line) breaks(after int, away time.Duration, as func() (net.Conn, error)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.left, l.away, l.as = after, away, as
}

func (l *line) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if time.Now().Before(l.until) {
		return l.as()
	}
	c, err := (&net.Dialer{}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	l.open = append(l.open, c)
	return &end{Conn: c, l: l}, nil
}

type end struct {
	net.Conn
	l *line
}

func (e *end) Read(b []byte) (int, error) {
	e.l.mu.Lock()
	if e.l.left--; e.l.left == 0 {
		e.l.until = time.Now().Add(e.l.away)
		for _, c := range e.l.open {
			_ = c.Close()
		}
		e.l.open = nil
	}
	e.l.mu.Unlock()
	n, err := e.Conn.Read(b)
	if errors.Is(err, net.ErrClosed) {
		err = io.EOF // the database closed it, and not this side
	}
	return n, err
}

// awayAs are the ways in which a database is not there.
var awayAs = []func() (net.Conn, error){
	func() (net.Conn, error) { return nil, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED} },
	refuses("57P03", "the database system is starting up"),
	refuses("57P01", "terminating connection due to administrator command"),
	refuses("53300", "sorry, too many clients already"),
}

// refuses is a database that takes nobody.
func refuses(code, why string) func() (net.Conn, error) {
	return func() (net.Conn, error) {
		here, there := net.Pipe()
		go func() {
			defer func() { _ = there.Close() }()
			b := pgproto3.NewBackend(there, there)
			if _, err := b.ReceiveStartupMessage(); err == nil {
				b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", SeverityUnlocalized: "FATAL", Code: code, Message: why})
				_ = b.Flush()
			}
		}()
		return here, nil
	}
}
