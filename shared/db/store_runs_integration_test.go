//go:build integration

package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

var ctx = context.Background()

// seed makes a project with one thread and returns the queries.
func seed(t *testing.T) *store.Queries {
	t.Helper()
	q := store.New(dbtest.Pool(t))
	if _, err := q.CreateProject(ctx, store.CreateProjectParams{ID: "p1", Name: "One"}); err != nil {
		t.Fatal(err)
	}
	thread(t, q, "th_1", "working")
	return q
}

func thread(t *testing.T, q *store.Queries, id, state string) store.Thread {
	t.Helper()
	th, err := q.CreateThread(ctx, store.CreateThreadParams{ID: id, ProjectID: "p1", Title: id, Goal: "g", State: state, Needs: []byte(`{}`), Harness: "codex", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func run(q *store.Queries, id, threadID, state string) (store.Run, error) {
	return q.CreateRun(ctx, store.CreateRunParams{ID: id, ThreadID: threadID, State: state, Harness: "codex", Model: "m"})
}

func uniqueViolation(err error) bool {
	pe, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pe.Code == "23505"
}

func foreignKeyViolation(err error) bool {
	pe, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pe.Code == "23503"
}

func TestAThreadHasOneActiveRunAtATime(t *testing.T) {
	t.Parallel()
	q := seed(t)
	if _, err := run(q, "r_1", "th_1", "queued"); err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"queued", "starting", "running", "handing_off"} {
		if _, err := run(q, "r_2", "th_1", state); !uniqueViolation(err) {
			t.Fatalf("a second %s run: %v, want a unique violation", state, err)
		}
	}
	thread(t, q, "th_2", "working")
	if _, err := run(q, "r_other", "th_2", "running"); err != nil {
		t.Fatalf("another thread's run was refused: %v", err)
	}
	if _, err := q.SetRunState(ctx, store.SetRunStateParams{ID: "r_1", State: "finished"}); err != nil {
		t.Fatal(err)
	}
	if _, err := run(q, "r_2", "th_1", "queued"); err != nil {
		t.Fatalf("a run after the first finished was refused: %v", err)
	}
	active, err := q.ActiveRunForThread(ctx, "th_1")
	if err != nil || active.ID != "r_2" {
		t.Fatalf("active run = %v, %v", active.ID, err)
	}
	runs, err := q.ListRuns(ctx, "th_1")
	if err != nil || len(runs) != 2 || runs[0].ID != "r_1" || runs[1].ID != "r_2" {
		t.Fatalf("ListRuns = %v, %v", runs, err)
	}
}

func TestAFinishedOrFailedRunNeverChangesStateAgain(t *testing.T) {
	t.Parallel()
	q := seed(t)
	if _, err := run(q, "r_1", "th_1", "queued"); err != nil {
		t.Fatal(err)
	}
	r, err := q.SetRunState(ctx, store.SetRunStateParams{ID: "r_1", State: "starting"})
	if err != nil || r.StartedAt.Valid || r.EndedAt.Valid {
		t.Fatalf("starting: %+v, %v", r, err)
	}
	r, err = q.SetRunState(ctx, store.SetRunStateParams{ID: "r_1", State: "running"})
	if err != nil || !r.StartedAt.Valid || r.EndedAt.Valid {
		t.Fatalf("running: %+v, %v", r, err)
	}
	started := r.StartedAt.Time
	if _, err := q.SetRunState(ctx, store.SetRunStateParams{ID: "r_1", State: "handing_off"}); err != nil {
		t.Fatal(err)
	}
	r, err = q.SetRunState(ctx, store.SetRunStateParams{ID: "r_1", State: "running"})
	if err != nil || !r.StartedAt.Time.Equal(started) {
		t.Fatalf("running again moved started_at from %v to %v (%v)", started, r.StartedAt.Time, err)
	}
	for _, end := range []string{"finished", "failed"} {
		id := "r_" + end
		if end == "finished" {
			id = "r_1"
		} else if _, err := run(q, id, "th_1", "running"); err != nil {
			t.Fatal(err)
		}
		r, err = q.SetRunState(ctx, store.SetRunStateParams{ID: id, State: end})
		if err != nil || r.State != end || !r.EndedAt.Valid {
			t.Fatalf("%s: %+v, %v", end, r, err)
		}
		for _, next := range []string{"running", "queued", "failed", "finished"} {
			if _, err := q.SetRunState(ctx, store.SetRunStateParams{ID: id, State: next}); !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("a %s run went to %s: %v", end, next, err)
			}
		}
		got, err := q.GetRun(ctx, id)
		if err != nil || got.State != end {
			t.Fatalf("after the refused changes the run is %s (%v)", got.State, err)
		}
	}
	if _, err := q.SetRunState(ctx, store.SetRunStateParams{ID: "r_none", State: "running"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a run that is not there: %v", err)
	}
}

func TestARunsDseqOnlyMovesForward(t *testing.T) {
	t.Parallel()
	q := seed(t)
	if _, err := run(q, "r_1", "th_1", "running"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		to      int64
		changed int64
		want    int64
	}{{5, 1, 5}, {5, 0, 5}, {3, 0, 5}, {0, 0, 5}, {-1, 0, 5}, {6, 1, 6}} {
		n, err := q.AdvanceRunDseq(ctx, store.AdvanceRunDseqParams{ID: "r_1", LastDseq: step.to})
		if err != nil || n != step.changed {
			t.Fatalf("advance to %d changed %d rows (%v), want %d", step.to, n, err, step.changed)
		}
		r, _ := q.GetRun(ctx, "r_1")
		if r.LastDseq != step.want {
			t.Fatalf("after advance to %d the dseq is %d, want %d", step.to, r.LastDseq, step.want)
		}
	}
	if n, err := q.AdvanceRunDseq(ctx, store.AdvanceRunDseqParams{ID: "r_none", LastDseq: 9}); err != nil || n != 0 {
		t.Fatalf("a run that is not there: %d, %v", n, err)
	}
}

func TestEndTurnLeavesAThreadThatWasPausedOrClosedMeanwhile(t *testing.T) {
	t.Parallel()
	q := seed(t)
	for _, state := range []string{"working", "needs_you", "review_ready"} {
		id := "th_" + state
		thread(t, q, id, state)
		if _, err := q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: id, InTurn: true}); err != nil {
			t.Fatal(err)
		}
		th, err := q.EndTurn(ctx, store.EndTurnParams{ID: id, State: "review_ready"})
		if err != nil || th.State != "review_ready" || th.InTurn {
			t.Fatalf("EndTurn from %s: %+v, %v", state, th.State, err)
		}
	}
	for _, state := range []string{"paused", "done", "failed"} {
		id := "th_" + state
		thread(t, q, id, state)
		if _, err := q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: id, InTurn: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := q.EndTurn(ctx, store.EndTurnParams{ID: id, State: "review_ready"}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("EndTurn from %s: %v, want no row", state, err)
		}
		th, _ := q.GetThread(ctx, id)
		if th.State != state || !th.InTurn {
			t.Fatalf("a %s thread became %s, in turn %v", state, th.State, th.InTurn)
		}
	}
}

func TestSettingAThreadsStateClearsTheSignInItWaitedFor(t *testing.T) {
	t.Parallel()
	q := seed(t)
	if th, err := q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: "th_1", SignIn: "codex"}); err != nil || th.SignIn != "codex" {
		t.Fatalf("SetThreadSignIn: %v, %v", th.SignIn, err)
	}
	th, err := q.SetThreadState(ctx, store.SetThreadStateParams{ID: "th_1", State: "needs_you", Reason: "why", Fix: "how"})
	if err != nil || th.State != "needs_you" || th.Reason != "why" || th.Fix != "how" || th.SignIn != "" {
		t.Fatalf("SetThreadState: %+v, %v", th, err)
	}
}

func TestBusyCountsLeaveOutRunsIdlingBetweenTurns(t *testing.T) {
	t.Parallel()
	q := seed(t)
	thread(t, q, "th_2", "working")
	thread(t, q, "th_3", "working")
	for id, th := range map[string]string{"r_1": "th_1", "r_2": "th_2", "r_3": "th_3"} {
		if _, err := run(q, id, th, "running"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: "th_1", InTurn: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetThreadInTurn(ctx, store.SetThreadInTurnParams{ID: "th_2", InTurn: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: "th_2", SignIn: "codex"}); err != nil {
		t.Fatal(err)
	}
	n, err := q.CountActiveRunsByHarness(ctx, "codex")
	if err != nil || n != 1 {
		t.Fatalf("busy codex runs = %d (%v), want only the one in a turn and signed in", n, err)
	}
	if n, err := q.CountActiveRunsByHarness(ctx, "gemini-cli"); err != nil || n != 0 {
		t.Fatalf("busy gemini runs = %d, %v", n, err)
	}
}

func TestARunNeedsItsThreadAndGoesWithIt(t *testing.T) {
	t.Parallel()
	q := seed(t)
	if _, err := run(q, "r_x", "th_none", "queued"); !foreignKeyViolation(err) {
		t.Fatalf("a run of no thread: %v", err)
	}
	if _, err := run(q, "r_1", "th_1", "queued"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(q, "r_1", "th_1", "finished"); !uniqueViolation(err) {
		t.Fatalf("a run id used twice: %v", err)
	}
	if _, err := q.ActiveRunForThread(ctx, "th_none"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("the active run of no thread: %v", err)
	}
}
