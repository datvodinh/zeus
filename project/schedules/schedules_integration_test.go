//go:build integration

package schedules

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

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

func (w *world) started() StartArgs {
	w.t.Helper()
	select {
	case a := <-w.h.startedCh:
		return a
	case <-time.After(10 * time.Second):
		w.t.Fatal("no thread was started within 10s")
		return StartArgs{}
	}
}

func (w *world) until(what string, ok func() bool) {
	w.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			w.t.Fatalf("never happened within 10s: %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// fire starts one run now and returns the thread that carries it.
func (w *world) fire(sc *pb.Schedule, at time.Time) store.Thread {
	w.t.Helper()
	w.s.fireSchedule(context.Background(), sc, at, 1)
	a := w.started()
	return store.Thread{ID: "thr_for_" + a.ScheduleRun, ProjectID: "p1", Harness: a.Harness}
}

func TestSetStoresAnActiveScheduleWithDefaults(t *testing.T) {
	w := newWorld(t)
	sc := w.set(script("Report"))
	if sc.Id == "" || sc.State != "active" || sc.Label != "Every 1h" || sc.CreatedBy != "u1" || sc.ApprovedBy != "u1" || sc.Tz != "UTC" || sc.Env != "dev" ||
		sc.Overlap != "skip" || sc.Catchup != "latest:1h" || sc.Notify != "on_failure" || sc.TimeoutS != 600 || sc.Retries != 2 {
		t.Fatalf("schedule = %v", sc)
	}
	row := w.row(sc.Id)
	if row.State != "active" || row.ProjectID != "p1" || !row.NextRunAt.Valid {
		t.Fatalf("row = %+v", row)
	}
	if in := time.Until(row.NextRunAt.Time); in < 59*time.Minute || in > 61*time.Minute {
		t.Errorf("the next run is in %v, want an hour", in)
	}
	if got := Of(row); got.Name != "Report" || got.Run != "make report" || got.NextRunMs != sc.NextRunMs {
		t.Errorf("read back = %v", got)
	}
	if got := w.h.kinds(eventlog.SchedulesStream("p1")); !slices.Equal(got, []string{"schedule.created"}) {
		t.Errorf("events on the schedules stream: %v", got)
	}
	if got := w.h.on(eventlog.ChatStream("p1")); len(got) != 0 {
		t.Errorf("your own schedule posted in the chat: %v", got)
	}
	if _, err := w.s.Set(context.Background(), "coordinator", script("By the coordinator")); err != nil {
		t.Fatal(err)
	}
	if got := w.h.kinds(eventlog.ChatStream("p1")); !slices.Equal(got, []string{"schedule.created"}) {
		t.Errorf("the coordinator's schedule in the chat: %v", got)
	}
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

func TestAnUpdateKeepsWhoMadeItItsProjectAndAPause(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	sc := w.set(script("Report"))
	if _, err := w.s.Act(ctx, "u1", sc.Id, "pause", true); err != nil {
		t.Fatal(err)
	}
	paused := w.row(sc.Id)
	if paused.State != "paused" || paused.NextRunAt.Valid || Of(paused).PausedMs == 0 {
		t.Fatalf("paused row = %+v", paused)
	}
	edit := script("Report v2")
	edit.Id, edit.Project, edit.Every = sc.Id, "elsewhere", "30m"
	got, err := w.s.Set(ctx, "u2", edit)
	if err != nil {
		t.Fatal(err)
	}
	if got.Project != "p1" || got.CreatedBy != "u1" || got.State != "paused" || got.Name != "Report v2" || got.NextRunMs != 0 {
		t.Errorf("updated = %v, want it still paused, in p1, made by u1", got)
	}
	resumed, err := w.s.Act(ctx, "u1", sc.Id, "resume", true)
	if err != nil || resumed.State != "active" || resumed.NextRunMs == 0 || resumed.PausedMs != 0 {
		t.Fatalf("resumed = %v, %v", resumed, err)
	}
	if in := time.Until(w.row(sc.Id).NextRunAt.Time); in > 31*time.Minute {
		t.Errorf("after the edit the next run is in %v, want the new half hour", in)
	}
	want := []string{"schedule.created", "schedule.paused", "schedule.updated", "schedule.updated"}
	if got := w.h.kinds(eventlog.SchedulesStream("p1")); !slices.Equal(got, want) {
		t.Errorf("events: %v, want %v", got, want)
	}
	if !slices.Equal(w.h.audits, []string{"u1 schedule.pause", "u1 schedule.resume"}) {
		t.Errorf("audits: %v", w.h.audits)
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

func TestRunNowStartsAThreadAndRecordsTheRun(t *testing.T) {
	w := newWorld(t)
	in := script("Report")
	in.Machine, in.Secrets, in.Runtime, in.Env = "mac", []string{"stripe"}, "sandbox", "staging"
	sc := w.set(in)
	if _, err := w.s.Act(context.Background(), "u1", sc.Id, "run_now", true); err != nil {
		t.Fatal(err)
	}
	a := w.started()
	if a.Project != "p1" || a.Title != "Report" || a.Goal != "make report" || a.Harness != "script" || !a.Hidden || a.Label != "Scheduled · Every 1h" {
		t.Errorf("thread started with %+v", a)
	}
	if n := a.Needs; n.Kind != "code" || n.Env != "staging" || n.Runtime != "sandbox" || !slices.Equal(n.Secrets, []string{"stripe"}) || !slices.Equal(n.Prefer, []string{"mac"}) {
		t.Errorf("needs = %v", n)
	}
	w.until("the run points at its thread", func() bool {
		r, err := w.q.GetScheduleRun(context.Background(), a.ScheduleRun)
		return err == nil && pgval.Text(r.ThreadID) == "thr_for_"+a.ScheduleRun && r.State == "running" && r.StartedAt.Valid
	})
	want := []string{"schedule.created", "schedule.fired", "schedule.run_started"}
	w.until("the run's events", func() bool { return slices.Equal(w.h.kinds(eventlog.SchedulesStream("p1")), want) })
}

func TestAnAgentScheduleStartsAVisibleThreadWithItsGoal(t *testing.T) {
	w := newWorld(t)
	sc := w.set(&pb.Schedule{Project: "p1", Name: "Triage", Kind: "agent", Goal: "Triage new issues", Cron: "0 8 * * 1-5"})
	w.s.fireSchedule(context.Background(), sc, time.Now(), 1)
	if a := w.started(); a.Goal != "Triage new issues" || a.Harness != "" || a.Hidden || a.Label != "Scheduled · Weekdays 08:00" {
		t.Fatalf("thread started with %+v", a)
	}
}

func TestARunThatCannotStartFails(t *testing.T) {
	w := newWorld(t)
	sc := w.set(script("Report"))
	w.h.startErr = errors.New("no computer fits")
	w.s.fireSchedule(context.Background(), sc, time.Now(), 1)
	w.started()
	runs, err := w.s.Runs(context.Background(), sc.Id)
	if err != nil || len(runs) != 1 || runs[0].State != "failed" || runs[0].ExitCode != 1 || runs[0].Log != "no computer fits" || runs[0].EndedMs == 0 {
		t.Fatalf("runs = %v, %v", runs, err)
	}
}

func TestTickFiresADueScheduleOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	due, later := w.set(script("Due")), w.set(script("Later"))
	paused := w.set(script("Paused"))
	w.exec(`UPDATE schedules SET next_run_at = now() - interval '5 seconds' WHERE id IN ($1, $2)`, due.Id, paused.Id)
	w.exec(`UPDATE schedules SET state = 'paused' WHERE id = $1`, paused.Id)
	w.s.Tick(ctx)
	w.s.Tick(ctx)
	if a := w.started(); a.Title != "Due" {
		t.Fatalf("the tick started %q", a.Title)
	}
	w.until("the run is recorded", func() bool { return slices.Equal(w.runs(due.Id), []string{"running/1"}) })
	if in := time.Until(w.row(due.Id).NextRunAt.Time); in < 59*time.Minute {
		t.Errorf("after firing, the next run is in %v", in)
	}
	select {
	case a := <-w.h.startedCh:
		t.Fatalf("a second thread was started: %+v", a)
	case <-time.After(200 * time.Millisecond):
	}
	if len(w.runs(later.Id))+len(w.runs(paused.Id)) != 0 {
		t.Errorf("a schedule that was not due, or was paused, ran")
	}
}

func TestTickRecordsARunThatIsTooOldAsMissed(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	none := script("No catch-up")
	none.Catchup = "none"
	latest := script("Latest")
	latest.Every, latest.Catchup = "10m", "latest:1h"
	a, b := w.set(none), w.set(latest)
	w.exec(`UPDATE schedules SET next_run_at = now() - interval '3 hours' WHERE id IN ($1, $2)`, a.Id, b.Id)
	w.s.Tick(ctx)
	if got := w.started(); got.Title != "Latest" {
		t.Fatalf("the tick started %q, want only the schedule that catches up", got.Title)
	}
	w.until("the caught-up run is recorded", func() bool { return slices.Equal(w.runs(b.Id), []string{"missed/1", "running/1"}) })
	if got := w.runs(a.Id); !slices.Equal(got, []string{"missed/1"}) {
		t.Errorf("with no catch-up the runs are %v", got)
	}
	runs, _ := w.s.Runs(ctx, b.Id)
	if late := time.Since(time.UnixMilli(runs[0].ForMs)); late > 11*time.Minute {
		t.Errorf("the caught-up run is for %v ago, want the most recent time inside the window", late)
	}
	for _, id := range []string{a.Id, b.Id} {
		if next := w.row(id).NextRunAt; !next.Valid || !next.Time.After(time.Now()) {
			t.Errorf("%s: the next run is %v, want a time ahead", id, next.Time)
		}
	}
	if !slices.Contains(w.h.kinds(eventlog.SchedulesStream("p1")), "schedule.missed") {
		t.Error("no schedule.missed event went out")
	}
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
			ctx := context.Background()
			in := script("Report")
			in.Overlap = c.overlap
			sc := w.set(in)
			at := time.Now().Truncate(time.Second)
			for i := range 3 {
				if i == 2 && c.overlap != "queue" {
					break
				}
				w.s.fireSchedule(ctx, sc, at.Add(time.Duration(i)*time.Second), 1)
			}
			if got := w.runs(sc.Id); !slices.Equal(got, c.want) {
				t.Errorf("runs = %v, want %v", got, c.want)
			}
			if got := len(w.h.startedCh); got != c.starts {
				t.Errorf("%d threads started, want %d", got, c.starts)
			}
		})
	}
}

func TestReplaceStopsTheOlderRunOnItsComputer(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	in := script("Report")
	in.Overlap = "replace"
	sc := w.set(in)
	first := w.fire(sc, time.Now().Add(-time.Minute))
	w.exec(`INSERT INTO machines (id, name, role, env, public_key, status) VALUES ('m1', 'mac', 'code', 'dev', 'k', 'approved')`)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ($1, 'p1', 'Report', 'g', 'working')`, first.ID)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r1', $1, 'm1', 'running', 'script', '')`, first.ID)
	w.s.fireSchedule(ctx, sc, time.Now(), 1)
	if !slices.Equal(w.h.canceled, []string{"m1 r1 replaced by a newer run"}) {
		t.Errorf("cancelled: %v", w.h.canceled)
	}
	runs, _ := w.s.Runs(ctx, sc.Id)
	if len(runs) != 2 || runs[1].State != "failed" || runs[1].Log != "replaced by a newer run" || runs[1].MachineName != "mac" {
		t.Errorf("the replaced run = %v", runs)
	}
}
