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

func count(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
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

// export is all that a project's records have of p1.
func export(t *testing.T, pool *pgxpool.Pool) []batch {
	t.Helper()
	var out []batch
	err := inTx(t, pool, func(tx pgx.Tx) error {
		return Export(context.Background(), tx, "p1", func(table string, rows []byte) error {
			out = append(out, batch{table, slices.Clone(rows)})
			return nil
		})
	})
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	return out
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
	for _, b := range export(t, pool) {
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
	lock := func() error {
		return inTx(t, pool, func(tx pgx.Tx) error {
			err := Lock(ctx, tx, "p1")
			if errors.Is(err, ErrBusy) {
				// Its agents go on writing, so it holds none of its rows.
				if _, held := pool.Exec(ctx, `SELECT 1 FROM projects WHERE id = 'p1' FOR UPDATE NOWAIT`); held != nil {
					t.Errorf("a project with work in flight is held: %v", held)
				}
			}
			return err
		})
	}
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
