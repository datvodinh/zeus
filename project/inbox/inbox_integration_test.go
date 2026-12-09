//go:build integration

package inbox

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// stack is an inbox on a real database with one project, computer, thread and run.
type stack struct {
	s    *Service
	h    *fakeHost
	q    *store.Queries
	pool *pgxpool.Pool
	mach *computers.Machine
	th   store.Thread
	run  store.Run
}

func newStack(t *testing.T, env string, auth stepUp, cfg Config) *stack {
	t.Helper()
	ctx := context.Background()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	_, err := q.CreateProject(ctx, store.CreateProjectParams{ID: "p1", Name: "Shop"})
	must(err)
	_, err = q.CreateMachine(ctx, store.CreateMachineParams{ID: "m1", Name: "laptop", Role: "worker", Env: env, Os: "linux", Arch: "arm64", Facts: []byte("{}"), PublicKey: []byte("key")})
	must(err)
	th, err := q.CreateThread(ctx, store.CreateThreadParams{ID: "thr_1", ProjectID: "p1", Title: "Ship it", State: "working", Needs: []byte("{}")})
	must(err)
	run, err := q.CreateRun(ctx, store.CreateRunParams{ID: "run_1", ThreadID: th.ID, MachineID: pgval.PText("m1"), State: "running", Harness: "claude"})
	must(err)
	h := newHost()
	h.run = run
	h.setState = func(id, state string) {
		_, _ = pool.Exec(ctx, `UPDATE threads SET state = $2 WHERE id = $1`, id, state)
	}
	if cfg.ApprovalTTL == 0 {
		cfg.ApprovalTTL = time.Minute
	}
	if cfg.QuestionWait == 0 {
		cfg.QuestionWait = time.Minute
	}
	s := New(cfg, pool, q, auth, slog.New(slog.NewTextHandler(io.Discard, nil)), h)
	return &stack{s: s, h: h, q: q, pool: pool, mach: &computers.Machine{ID: "m1"}, th: th, run: run}
}

// eventually polls until ok or five seconds pass.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// card stores a pending approval as Wait would, without a run waiting on it.
func (k *stack) card(t *testing.T, ap *pb.Approval, pattern string, expires time.Time) store.Approval {
	t.Helper()
	ap.Status = "pending"
	b, err := jsonOut.Marshal(ap)
	if err != nil {
		t.Fatal(err)
	}
	row, err := k.q.CreateApproval(context.Background(), store.CreateApprovalParams{
		ID: ap.Id, ThreadID: pgval.PText(ap.Thread), ProjectID: pgval.PText(ap.Project), Pattern: pattern, Body: b, ExpiresAt: pgval.Tsz(expires),
	})
	if err != nil {
		t.Fatalf("card: %v", err)
	}
	return row
}

func (k *stack) approval(t *testing.T, id string) store.Approval {
	t.Helper()
	row, err := k.q.GetApproval(context.Background(), id)
	if err != nil {
		t.Fatalf("approval %s: %v", id, err)
	}
	return row
}

func (k *stack) question(t *testing.T, id string) (store.Question, *pb.Question) {
	t.Helper()
	row, err := k.q.GetQuestion(context.Background(), id)
	if err != nil {
		t.Fatalf("question %s: %v", id, err)
	}
	return row, questionOf(row)
}

func (k *stack) threadState(t *testing.T) string {
	t.Helper()
	th, err := k.q.GetThread(context.Background(), k.th.ID)
	if err != nil {
		t.Fatal(err)
	}
	return th.State
}

// asked is an Ask running in the background.
type asked struct {
	dec *pb.ApprovalDecision
	err error
}

func (k *stack) askAsync(ap *pb.Approval) chan asked {
	ch := make(chan asked, 1)
	go func() {
		d, err := k.s.Ask(context.Background(), k.mach, &pb.ApprovalAsk{Run: k.run.ID, Approval: ap})
		ch <- asked{d, err}
	}()
	return ch
}

func decision(t *testing.T, ch chan asked) *pb.ApprovalDecision {
	t.Helper()
	select {
	case a := <-ch:
		if a.err != nil {
			t.Fatalf("Ask: %v", a.err)
		}
		return a.dec
	case <-time.After(5 * time.Second):
		t.Fatal("Ask did not return in 5s")
		return nil
	}
}

// pending waits for the one pending card and returns it in a list.
func (k *stack) pending(t *testing.T) []*pb.Approval {
	t.Helper()
	var out []*pb.Approval
	eventually(t, "pending approvals", func() bool {
		var err error
		out, err = k.s.Pending(context.Background())
		return err == nil && len(out) == 1
	})
	return out
}
