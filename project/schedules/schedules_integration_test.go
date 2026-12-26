//go:build integration

package schedules

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	pool *pgxpool.Pool
	q    *store.Queries
	log  *eventlog.Log
}

// newWorld is schedules kept in the records only, on a real database with project p1.
func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := newHost()
	h.pool = pool
	w := &world{t: t, h: h, pool: pool, q: store.New(pool), log: eventlog.New(pool)}
	w.s = New(Config{RetryBackoff: time.Millisecond}, pool, w.q, w.log, h, nil, quiet())
	w.exec(`INSERT INTO projects (id, name) VALUES ('p1', 'One')`)
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

func script(name string) *pb.Schedule {
	return &pb.Schedule{Project: "p1", Name: name, Kind: "script", Run: "make report", Every: "1h"}
}

func (w *world) set(in *pb.Schedule) *pb.Schedule {
	w.t.Helper()
	sc, err := w.s.Set(context.Background(), "u1", in)
	if err != nil {
		w.t.Fatalf("Set: %v", err)
	}
	return sc
}

func (w *world) row(id string) store.Schedule {
	w.t.Helper()
	r, err := w.q.GetSchedule(context.Background(), id)
	if err != nil {
		w.t.Fatalf("no schedule %s: %v", id, err)
	}
	return r
}

// runs are a schedule's runs as "state/attempt", oldest first.
func (w *world) runs(id string) []string {
	w.t.Helper()
	rows, err := w.pool.Query(context.Background(), `SELECT state || '/' || attempt FROM schedule_runs WHERE schedule_id = $1 ORDER BY created_at, attempt`, id)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// started is the last thread that was to be started.
func (w *world) started() StartArgs {
	w.t.Helper()
	if len(w.h.started) == 0 {
		w.t.Fatal("no thread was started")
	}
	return w.h.started[len(w.h.started)-1]
}

// fire has a schedule run for the time at, and returns the thread of its last run.
func (w *world) fire(sc *pb.Schedule, at time.Time) store.Thread {
	w.t.Helper()
	if err := w.s.fire(context.Background(), sc, []store.ScheduleRun{{ForAt: pgval.Tsz(at)}}, func(*store.Queries) error { return nil }); err != nil {
		w.t.Fatal(err)
	}
	w.s.GoOn(context.Background())
	a := w.started()
	return store.Thread{ID: "thr_for_" + a.ScheduleRun, ProjectID: "p1", Harness: a.Harness}
}

// kinds is the kinds of the events on a stream, in order.
func (h *fakeHost) kinds(stream string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events {
		if e.stream == stream {
			out = append(out, e.ev.Kind)
		}
	}
	return out
}

func (h *fakeHost) on(stream string) []*pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*pb.StreamEvent
	for _, e := range h.events {
		if e.stream == stream {
			out = append(out, e.ev)
		}
	}
	return out
}

func TestSetRefusesAnUnknownProjectOrSchedule(t *testing.T) {
	w := newWorld(t)
	in := script("Report")
	in.Project = "nope"
	_, err := w.s.Set(context.Background(), "u1", in)
	wantCode(t, err, "not_found")
	in = script("Report")
	in.Id = "sch_nope"
	_, err = w.s.Set(context.Background(), "u1", in)
	wantCode(t, err, "not_found")
	if rows, _ := w.q.ListAllSchedules(context.Background()); len(rows) != 0 {
		t.Fatalf("%d schedules were stored", len(rows))
	}
}

func TestActRefusals(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	sc := w.set(script("Report"))
	_, err := w.s.Act(ctx, "u1", "sch_nope", "pause", true)
	wantCode(t, err, "not_found")
	_, err = w.s.Act(ctx, "u1", sc.Id, "explode", true)
	wantCode(t, err, "bad_request")
	_, err = w.s.Act(ctx, "coordinator", sc.Id, "delete", false)
	wantCode(t, err, "forbidden")
	w.exec(`UPDATE schedules SET state = 'pending_approval' WHERE id = $1`, sc.Id)
	for _, action := range []string{"run_now", "resume"} {
		_, err = w.s.Act(ctx, "u1", sc.Id, action, true)
		wantCode(t, err, "conflict")
	}
	if w.row(sc.Id).State != "pending_approval" || len(w.h.audits) != 0 || len(w.runs(sc.Id)) != 0 {
		t.Errorf("a refused action changed something: %+v, %v", w.row(sc.Id), w.h.audits)
	}
	got, err := w.s.Act(ctx, "u1", sc.Id, "delete", true)
	if err != nil || got.State != "deleted" {
		t.Fatalf("delete = %v, %v", got, err)
	}
	if _, err := w.q.GetSchedule(ctx, sc.Id); err == nil {
		t.Error("the schedule is still stored after its delete")
	}
}

func TestAnAgentScheduleStartsAVisibleThreadWithItsGoal(t *testing.T) {
	w := newWorld(t)
	sc := w.set(&pb.Schedule{Project: "p1", Name: "Triage", Kind: "agent", Goal: "Triage new issues", Cron: "0 8 * * 1-5"})
	w.fire(sc, time.Now())
	if a := w.started(); a.Goal != "Triage new issues" || a.Harness != "" || a.Hidden || a.Label != "Scheduled · Weekdays 08:00" {
		t.Fatalf("thread started with %+v", a)
	}
}

func TestARunThatCannotStart(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	sc := w.set(script("Report"))
	w.h.startErr = errors.New("the database is away")
	w.fire(sc, time.Now())
	if got := w.runs(sc.Id); !slices.Equal(got, []string{"running/1"}) {
		t.Fatalf("while something is wrong its runs are %v", got)
	}
	w.h.startErr = wire.Errf("bad_request", "not in this repository")
	w.s.GoOn(ctx)
	runs, err := w.s.Runs(ctx, sc.Id)
	if err != nil || len(runs) != 1 || runs[0].State != "failed" || runs[0].ExitCode != 1 || !strings.Contains(runs[0].Log, "not in this repository") || runs[0].EndedMs == 0 {
		t.Fatalf("refused, its runs are %v, %v", runs, err)
	}
	if chat := w.h.on(eventlog.ChatStream("p1")); len(chat) != 1 || chat[0].GetChatMessage().GetText() != "Report failed (exit 1)." {
		t.Errorf("the chat hears %v", chat)
	}
}

// A script that the coordinator changed waits for a person, and so does a run that was to begin with it.
func TestAChangedScheduleRunsNothingBeforeYouAllowIt(t *testing.T) {
	w := newWorld(t)
	in := script("Report")
	in.Overlap = "queue"
	sc := w.set(in)
	first := w.fire(sc, time.Now().Add(-time.Minute))
	w.fire(sc, time.Now())
	sc.Run = "make something else"
	if _, err := w.s.Set(context.Background(), "coordinator", sc); err != nil {
		t.Fatal(err)
	}
	w.rests(first.ID, "done")
	if got := w.runs(sc.Id); !slices.Equal(got, []string{"succeeded/1", "skipped/1"}) || len(w.h.started) != 1 {
		t.Errorf("its runs are %v, and %d threads were started", got, len(w.h.started))
	}
}

// rests has a thread come to rest, and the schedules see that.
func (w *world) rests(thread, state string) {
	w.t.Helper()
	w.exec(`UPDATE threads SET state = $2, in_turn = false WHERE id = $1`, thread, state)
	w.s.GoOn(context.Background())
}

func TestOverlapPolicies(t *testing.T) {
	cases := []struct {
		overlap string
		want    []string
		starts  int
	}{
		{"skip", []string{"running/1", "skipped/1"}, 1},
		{"", []string{"running/1", "skipped/1"}, 1},
		{"allow", []string{"running/1", "running/1"}, 2},
		{"queue", []string{"running/1", "queued/1", "skipped/1"}, 1},
		{"replace", []string{"failed/1", "running/1"}, 2},
	}
	for _, c := range cases {
		t.Run("overlap "+c.overlap, func(t *testing.T) {
			w := newWorld(t)
			in := script("Report")
			in.Overlap = c.overlap
			sc := w.set(in)
			at := time.Now().Truncate(time.Second)
			for i := range 3 {
				if i == 2 && c.overlap != "queue" {
					break
				}
				w.fire(sc, at.Add(time.Duration(i)*time.Second))
			}
			if got := w.runs(sc.Id); !slices.Equal(got, c.want) {
				t.Errorf("runs = %v, want %v", got, c.want)
			}
			if got := len(w.h.started); got != c.starts {
				t.Errorf("%d threads started, want %d", got, c.starts)
			}
		})
	}
}

func TestReplaceEndsTheOlderRun(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	in := script("Report")
	in.Overlap = "replace"
	sc := w.set(in)
	first := w.fire(sc, time.Now().Add(-time.Minute))
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r1', $1, 'm1', 'running', 'script', '')`, first.ID)
	w.fire(sc, time.Now())
	if th, err := w.q.GetThread(ctx, first.ID); err != nil || th.InTurn || th.Reason != "replaced by a newer run" {
		t.Errorf("its thread is %+v, %v", th, err)
	}
	runs, _ := w.s.Runs(ctx, sc.Id)
	if len(runs) != 2 || runs[1].State != "failed" || runs[1].Log != "replaced by a newer run" || runs[1].MachineName != "mac" {
		t.Errorf("the replaced run = %v", runs)
	}
}
