//go:build integration

package carry

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// seed fills a database with project p1 (a thread with a finished run, a chat and a thread stream, a file, a
// schedule) and project p2, whose rows must never travel with p1.
func seed(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	exec(t, pool, `INSERT INTO projects (id, name) VALUES ('p1', 'One'), ('p2', 'Two')`)
	exec(t, pool, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	exec(t, pool, `INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', 'p1', 'Fix', 'g', 'done'), ('t2', 'p2', 'Other', 'g', 'done')`)
	exec(t, pool, `INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r1', 't1', 'm1', 'done', 'codex', 'm'), ('r2', 't2', 'm1', 'done', 'codex', 'm')`)
	exec(t, pool, `INSERT INTO project_files (project_id, path, blob, size, sha256, actor) VALUES ('p1', 'notes.md', 'f-notes', 3, 'a', 'human'), ('p2', 'other.md', 'f-other', 3, 'b', 'human')`)
	log := eventlog.New(pool)
	for stream, text := range map[string]string{"chat:p1": "hello", "thread:t1": "working", "chat:p2": "elsewhere", "thread:t2": "elsewhere"} {
		for range 3 {
			if _, err := log.Append(context.Background(), stream, &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: "human", Text: text}}}); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func count(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func inTx(t *testing.T, pool *pgxpool.Pool, f func(tx pgx.Tx) error) error {
	t.Helper()
	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := f(tx); err != nil {
		_ = tx.Rollback(context.Background())
		return err
	}
	return tx.Commit(context.Background())
}

type batch struct {
	table string
	rows  []byte
}

func export(t *testing.T, pool *pgxpool.Pool, project string) []batch {
	t.Helper()
	var out []batch
	err := inTx(t, pool, func(tx pgx.Tx) error {
		return Export(context.Background(), tx, project, func(table string, rows []byte) error {
			out = append(out, batch{table, slices.Clone(rows)})
			return nil
		})
	})
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	return out
}

func TestExportThenImportCarriesTheProjectAndOnlyIt(t *testing.T) {
	from, to := dbtest.Pool(t), dbtest.Pool(t)
	seed(t, from)
	// The run points at a computer, which is the control side's and is at the other end already.
	exec(t, to, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	before, err := Mark(context.Background(), from, "p1")
	if err != nil {
		t.Fatal(err)
	}

	batches := export(t, from, "p1")
	var order []string
	for _, b := range batches {
		if !json.Valid(b.rows) || b.rows[0] != '[' {
			t.Fatalf("the %s batch is not a JSON array", b.table)
		}
		if strings.Contains(string(b.rows), "elsewhere") || strings.Contains(string(b.rows), `"p2"`) {
			t.Fatalf("the %s batch holds another project's rows", b.table)
		}
		order = append(order, b.table)
	}
	if !slices.Equal(order, []string{"projects", "threads", "project_files", "runs", "events", "stream_heads"}) {
		t.Fatalf("tables exported, in order: %v", order)
	}

	for range 2 {
		err = inTx(t, to, func(tx pgx.Tx) error {
			for _, b := range batches {
				if err := Import(context.Background(), tx, b.table, b.rows); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Import: %v", err)
		}
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM projects`:                           1,
		`SELECT count(*) FROM threads`:                            1,
		`SELECT count(*) FROM runs WHERE id = 'r1'`:               1,
		`SELECT count(*) FROM project_files`:                      1,
		`SELECT count(*) FROM events`:                             6,
		`SELECT count(*) FROM events WHERE stream = 'chat:p1'`:    3,
		`SELECT seq FROM stream_heads WHERE stream = 'thread:t1'`: 3,
	} {
		if got := count(t, to, sql); got != want {
			t.Errorf("at the other end, %s = %d, want %d (importing twice changes nothing)", sql, got, want)
		}
	}
	after, err := Mark(context.Background(), to, "p1")
	if err != nil || after != before {
		t.Errorf("the mark at the other end is %q (%v), want the same %q", after, err, before)
	}
	next, err := eventlog.New(to).Append(context.Background(), "chat:p1", &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: "after"}}})
	if err != nil || next.Seq != 4 {
		t.Errorf("the next event at the other end is seq %d (%v), want 4", next.GetSeq(), err)
	}
}

func TestExportSplitsLargeTablesIntoPieces(t *testing.T) {
	pool := dbtest.Pool(t)
	exec(t, pool, `INSERT INTO projects (id, name) VALUES ('p1', 'One')`)
	big := strings.Repeat("x", 100<<10)
	for i := range 7 {
		exec(t, pool, `INSERT INTO threads (id, project_id, title, goal, state, created_at) VALUES ($1, 'p1', 't', $2, 'done', now() + $3 * interval '1 second')`, "t"+string(rune('0'+i)), big, i)
	}
	exec(t, pool, `INSERT INTO threads (id, project_id, title, goal, state, created_at) VALUES ('huge', 'p1', 't', $1, 'done', now() + interval '1 minute')`, strings.Repeat("y", 2*Piece))
	var ids []string
	pieces := 0
	for _, b := range export(t, pool, "p1") {
		if b.table != "threads" {
			continue
		}
		pieces++
		var rows []struct{ ID string }
		if err := json.Unmarshal(b.rows, &rows); err != nil {
			t.Fatal(err)
		}
		if len(b.rows) > Piece+110<<10 && len(rows) > 1 {
			t.Errorf("a batch of %d rows is %d bytes, far over a piece", len(rows), len(b.rows))
		}
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
	}
	if pieces < 4 {
		t.Errorf("700 KiB of rows and one oversized row went in %d batches", pieces)
	}
	if !slices.Equal(ids, []string{"t0", "t1", "t2", "t3", "t4", "t5", "t6", "huge"}) {
		t.Errorf("rows arrived as %v, want every thread once in creation order", ids)
	}
}

func TestExportStopsWhenSendFails(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	broke := errors.New("the other end went away")
	calls := 0
	err := inTx(t, pool, func(tx pgx.Tx) error {
		return Export(context.Background(), tx, "p1", func(string, []byte) error {
			calls++
			return broke
		})
	})
	if !errors.Is(err, broke) || calls != 1 {
		t.Fatalf("Export = %v after %d sends, want it to stop at the first failure", err, calls)
	}
}

func TestImportRefusesWhatIsNotAProjectsTable(t *testing.T) {
	pool := dbtest.Pool(t)
	for _, table := range []string{"machines", "settings", "", "projects; DROP TABLE projects", "PROJECTS"} {
		err := inTx(t, pool, func(tx pgx.Tx) error { return Import(context.Background(), tx, table, []byte(`[]`)) })
		if err == nil || !strings.Contains(err.Error(), "holds no project") {
			t.Errorf("Import into %q: %v, want a refusal", table, err)
		}
	}
	for _, rows := range []string{``, `{`, `{"id":"p9"}`, `[{"id":"p9"}`, `"text"`} {
		err := inTx(t, pool, func(tx pgx.Tx) error { return Import(context.Background(), tx, "projects", []byte(rows)) })
		if err == nil || !strings.Contains(err.Error(), "write projects") {
			t.Errorf("Import of %q: %v, want an error naming the table", rows, err)
		}
	}
	if n := count(t, pool, `SELECT count(*) FROM projects`); n != 0 {
		t.Errorf("%d projects were written by refused imports", n)
	}
}

func TestBusyAndLockSeeWorkInFlight(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	ctx := context.Background()
	lock := func() error { return inTx(t, pool, func(tx pgx.Tx) error { return Lock(ctx, tx, "p1") }) }
	if busy, err := Busy(ctx, pool, "p1"); busy || err != nil {
		t.Fatalf("Busy on a quiet project = %v, %v", busy, err)
	}
	if err := lock(); err != nil {
		t.Fatalf("Lock on a quiet project: %v", err)
	}
	cases := []struct{ name, start, stop string }{
		{"a queued run", `INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r9', 't1', 'm1', 'queued', 'codex', 'm')`, `DELETE FROM runs WHERE id = 'r9'`},
		{"a running run", `UPDATE runs SET state = 'running' WHERE id = 'r1'`, `UPDATE runs SET state = 'done' WHERE id = 'r1'`},
		{"a coordinator turn", `INSERT INTO wakes (id, project_id, kind, envelope, state) VALUES ('w1', 'p1', 'message', '', 'running')`, `DELETE FROM wakes WHERE id = 'w1'`},
	}
	for _, c := range cases {
		exec(t, pool, c.start)
		if busy, err := Busy(ctx, pool, "p1"); !busy || err != nil {
			t.Errorf("%s: Busy = %v, %v", c.name, busy, err)
		}
		if err := lock(); !errors.Is(err, ErrBusy) {
			t.Errorf("%s: Lock = %v, want ErrBusy", c.name, err)
		}
		if busy, _ := Busy(ctx, pool, "p2"); busy {
			t.Errorf("%s in p1 makes p2 busy", c.name)
		}
		exec(t, pool, c.stop)
	}
	exec(t, pool, `INSERT INTO wakes (id, project_id, kind, envelope, state) VALUES ('w2', 'p1', 'message', '', 'queued')`)
	if busy, _ := Busy(ctx, pool, "p1"); busy {
		t.Error("a turn that has not started makes the project busy")
	}
}

func TestLockHoldsTheProjectsRowsUntilTheTransactionEnds(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := Lock(ctx, tx, "p1"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `SET lock_timeout = '200ms'; UPDATE threads SET title = 'changed' WHERE id = 't1'`); err == nil {
		t.Error("a held thread was changed by someone else")
	}
	if _, err := pool.Exec(ctx, `UPDATE threads SET title = 'changed' WHERE id = 't2'`); err != nil {
		t.Errorf("another project's thread could not be changed: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE threads SET title = 'changed' WHERE id = 't1'`); err != nil {
		t.Errorf("the thread stayed held after the transaction: %v", err)
	}
}

func TestDeleteRemovesEveryRowOfTheProjectAndNoOther(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	if err := inTx(t, pool, func(tx pgx.Tx) error { return Delete(context.Background(), tx, "p1") }); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if left := export(t, pool, "p1"); len(left) != 0 {
		t.Errorf("rows of p1 are left in %d batches", len(left))
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM projects WHERE id = 'p2'`:                                    1,
		`SELECT count(*) FROM threads`:                                                     1,
		`SELECT count(*) FROM runs`:                                                        1,
		`SELECT count(*) FROM project_files`:                                               1,
		`SELECT count(*) FROM events`:                                                      6,
		`SELECT count(*) FROM stream_heads WHERE stream IN ('chat:p2', 'thread:t2')`:       2,
		`SELECT count(*) FROM machines`:                                                    1,
		`SELECT count(*) FROM stream_heads WHERE stream IN ('chat:p1', 'thread:t1')`:       0,
		`SELECT count(*) FROM events WHERE stream IN ('chat:p1', 'thread:t1', 'files:p1')`: 0,
	} {
		if got := count(t, pool, sql); got != want {
			t.Errorf("%s = %d, want %d", sql, got, want)
		}
	}
}

func TestMarkMovesWithTheProjectAndItsStreams(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	ctx := context.Background()
	mark := func() string {
		t.Helper()
		m, err := Mark(ctx, pool, "p1")
		if err != nil || m == "" {
			t.Fatalf("Mark = %q, %v", m, err)
		}
		return m
	}
	first := mark()
	if mark() != first {
		t.Fatal("the mark changed though nothing did")
	}
	log := eventlog.New(pool)
	say := func(stream string) {
		t.Helper()
		if _, err := log.Append(ctx, stream, &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: "x"}}}); err != nil {
			t.Fatal(err)
		}
	}
	say("chat:p2")
	say("thread:t2")
	exec(t, pool, `UPDATE projects SET name = 'Other' WHERE id = 'p2'`)
	if mark() != first {
		t.Fatal("the mark changed with another project")
	}
	last := first
	for _, change := range []func(){
		func() { say("chat:p1") },
		func() { say("thread:t1") },
		func() { say("files:p1") },
		func() { say("schedules:p1") },
		func() { exec(t, pool, `UPDATE projects SET name = 'Renamed' WHERE id = 'p1'`) },
	} {
		change()
		now := mark()
		if now == last {
			t.Errorf("the mark did not move with a change to the project")
		}
		last = now
	}
}

func TestBlobsNamesWhatTheProjectKeepsInTheStore(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	store, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"f-notes", "f-other", "cover-t1", "cover-t2", "step-t1-1", "step-t1-2", "step-t2-1", "unrelated"} {
		if _, err := store.Put("p1", name, strings.NewReader("x"), 0); err != nil {
			t.Fatal(err)
		}
	}
	exec(t, pool, `INSERT INTO project_files (project_id, path, blob, size, sha256, actor) VALUES ('p1', 'gone.md', 'f-gone', 1, 'c', 'human')`)
	var got []string
	err = inTx(t, pool, func(tx pgx.Tx) error {
		var err error
		got, err = Blobs(context.Background(), tx, "p1", store)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []string{"cover-t1", "f-notes", "step-t1-1", "step-t1-2"}; !slices.Equal(got, want) {
		t.Fatalf("Blobs = %v, want %v", got, want)
	}
}

// Spike S1 (contract-leftovers): deleting a project clears it in one transaction only when every table that names
// a project, a thread or a stream is carried, cascades from a carried row, or belongs to the control side.
func TestEveryTableThatNamesAProjectIsCarried(t *testing.T) {
	pool := dbtest.Pool(t)
	rows, err := pool.Query(context.Background(), `SELECT DISTINCT c.table_name FROM information_schema.columns c
		WHERE c.table_schema = 'public' AND c.column_name IN ('project_id', 'thread_id', 'stream', 'run_id')
		AND NOT EXISTS (SELECT 1 FROM information_schema.referential_constraints rc
			JOIN information_schema.key_column_usage k ON k.constraint_name = rc.constraint_name
			WHERE k.table_name = c.table_name AND k.column_name = c.column_name AND rc.delete_rule = 'CASCADE')
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	named, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	// The broker's own tables of where projects are, of the shared streams it orders and of where a connection is
	// allowed, and a lease, which ends with its run.
	control := []string{"connection_uses", "leases", "project_homes", "project_asides", "project_backups", "project_drops", "shared_kept", "shared_marks"}
	for _, name := range named {
		if !slices.ContainsFunc(tables, func(c table) bool { return c.name == name }) && !slices.Contains(control, name) {
			t.Errorf("%s names a project, a thread or a stream and is neither carried nor the control side's", name)
		}
	}
}

// T3.6: the messages held for a run and the messages waiting for another project go with the project, in their
// order, and only its own. A schema before they were added has neither table, and carries what it has.
func TestCarryTakesHeldAndOutbox(t *testing.T) {
	from, to := dbtest.Pool(t), dbtest.Pool(t)
	seed(t, from)
	exec(t, from, `INSERT INTO held_inputs (run_id, n, text, trust) VALUES ('r1', 2, 'second', 'human'), ('r1', 1, 'first', 'peer'), ('r2', 1, 'elsewhere', 'human')`)
	exec(t, from, `INSERT INTO project_outbox (project_id, n, to_project, text) VALUES ('p1', 1, 'p2', 'one'), ('p1', 2, 'p9', 'two'), ('p2', 1, 'p1', 'elsewhere')`)
	exec(t, to, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	batches := export(t, from, "p1")
	var order []string
	for _, b := range batches {
		order = append(order, b.table)
		if strings.Contains(string(b.rows), "elsewhere") {
			t.Fatalf("the %s batch holds another project's rows", b.table)
		}
	}
	if !slices.Equal(order, []string{"projects", "threads", "project_outbox", "project_files", "runs", "held_inputs", "events", "stream_heads"}) {
		t.Fatalf("tables exported, in order: %v", order)
	}
	err := inTx(t, to, func(tx pgx.Tx) error {
		for _, b := range batches {
			if err := Import(context.Background(), tx, b.table, b.rows); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	for sql, want := range map[string]string{
		`SELECT string_agg(n || ':' || text || ':' || trust, ',' ORDER BY n) FROM held_inputs WHERE run_id = 'r1'`: "1:first:peer,2:second:human",
		`SELECT string_agg(n || ':' || to_project || ':' || text, ',' ORDER BY n) FROM project_outbox`:             "1:p2:one,2:p9:two",
	} {
		var got string
		if err := to.QueryRow(context.Background(), sql).Scan(&got); err != nil || got != want {
			t.Errorf("at the other end, %s = %q (%v), want %q", sql, got, err, want)
		}
	}
	if err := inTx(t, from, func(tx pgx.Tx) error { return Delete(context.Background(), tx, "p1") }); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if n := count(t, from, `SELECT (SELECT count(*) FROM held_inputs) + (SELECT count(*) FROM project_outbox WHERE project_id = $1)`, "p2"); n != 2 {
		t.Errorf("after the delete %d held and outbox rows are left, want p2's 2", n)
	}
	var theirs []string
	for _, b := range export(t, from, "p2") {
		if b.table == "held_inputs" || b.table == "project_outbox" {
			theirs = append(theirs, b.table)
		}
	}
	if !slices.Equal(theirs, []string{"project_outbox", "held_inputs"}) {
		t.Errorf("p2 exports its own held and outbox rows in %v", theirs)
	}

	old := dbtest.Pool(t)
	seed(t, old)
	exec(t, old, `DROP TABLE held_inputs; DROP TABLE project_outbox`)
	if got := export(t, old, "p1"); len(got) != 6 {
		t.Errorf("a schema without the two tables exported %d batches, want the 6 of the tables it has", len(got))
	}
	if err := inTx(t, old, func(tx pgx.Tx) error {
		if err := Lock(context.Background(), tx, "p1"); err != nil {
			return err
		}
		return Delete(context.Background(), tx, "p1")
	}); err != nil {
		t.Errorf("Lock and Delete on a schema without the two tables: %v", err)
	}
}
