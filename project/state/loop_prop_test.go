package state

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
)

// Bug: every copy of the settings that reached a machine told the loop its pace once more, and its wait began anew. Where
// something changed more often than that, nobody looked at the branch, and what could not be pushed was not tried again.
// Property: the branch is looked at once in each pace, however often the loop is told it.
func TestTheBranchIsLookedAtHoweverOftenThePaceIsTold(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		pauses := rapid.SliceOfN(rapid.IntRange(1, 100), 1, 40).Draw(rt, "seconds until it is told again")
		pace := time.Duration(rapid.IntRange(20, 90).Draw(rt, "pace")) * time.Second
		took, looks := time.Duration(0), records{}
		synctest.Test(t, func(t *testing.T) {
			s := New(store.New(&looks), slog.New(slog.DiscardHandler), nil)
			ctx, cancel := context.WithCancel(t.Context())
			go s.Loop(ctx, time.Hour)
			for _, p := range pauses {
				s.SetRetry(pace)
				time.Sleep(time.Duration(p) * time.Second)
				took += time.Duration(p) * time.Second
			}
			synctest.Wait()
			cancel()
		})
		if want := int(took / pace); looks.n != want {
			rt.Fatalf("%d looks in %v, and not %d", looks.n, took, want)
		}
	})
}

// records counts the looks for commits that the writer did not make, and has nothing to say.
type records struct{ n int }

var errNothing = errors.New("nothing here")

func (r *records) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errNothing
}

func (r *records) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "name: MemoryProjects") {
		r.n++
	}
	return nil, errNothing
}

func (r *records) QueryRow(context.Context, string, ...any) pgx.Row { return nil }
