//go:build integration

package carry

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/blob"
	"example.com/app/shared/db/dbtest"
)

// single-writer: a write the writer has not committed yet is part of the project's records. It goes with the project
// in its order, numbered by the database it arrives in, where another project's change may have its old id.
func TestWhatWaitsForTheWritersCommitGoesWithTheProject(t *testing.T) {
	from, to := dbtest.Pool(t), dbtest.Pool(t)
	seed(t, from)
	exec(t, from, `INSERT INTO state_changes (project_id, path, body, message) VALUES ('p2', '.zeus/files/other.md', 'elsewhere', 'm')`)
	exec(t, from, `INSERT INTO state_changes (project_id, path, body, message, pushing) VALUES ('p1', '.zeus/files/b.md', 'bee', 'one', 'sha-b')`)
	exec(t, from, `INSERT INTO state_changes (project_id, path, deleted, message) VALUES ('p1', '.zeus/files/a.md', true, 'two')`)
	exec(t, to, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)
	exec(t, to, `INSERT INTO projects (id, name) VALUES ('p3', 'Three')`)
	exec(t, to, `INSERT INTO state_changes (id, project_id, path, body) VALUES (1, 'p3', '.zeus/files/c.md', 'here'), (2, 'p3', '.zeus/files/d.md', 'here')`)
	exec(t, to, `SELECT setval('state_changes_id_seq', 2)`)

	batches := export(t, from, "p1")
	if err := inTx(t, to, func(tx pgx.Tx) error {
		for _, b := range batches {
			if err := Import(context.Background(), tx, b.table, b.rows); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("Import: %v", err)
	}
	var got string
	if err := to.QueryRow(context.Background(), `SELECT string_agg(path || ':' || encode(body, 'escape') || ':' || deleted || ':' || message || ':' || pushing, ',' ORDER BY id)
		FROM state_changes WHERE project_id = 'p1' AND id > 2`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := ".zeus/files/b.md:bee:false:one:sha-b,.zeus/files/a.md::true:two:"; got != want {
		t.Fatalf("the waiting changes at the other end: %q, want %q", got, want)
	}
	if n := count(t, to, `SELECT count(*) FROM state_changes WHERE project_id = 'p3'`); n != 2 {
		t.Fatalf("the other project's changes: %d", n)
	}
	if err := inTx(t, from, func(tx pgx.Tx) error { return Delete(context.Background(), tx, "p1") }); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if n := count(t, from, `SELECT count(*) FROM state_changes`); n != 1 {
		t.Fatalf("after the delete %d changes are left, want p2's one", n)
	}
}

// A computer on the schema before threads proposed files still names its blobs, to copy and back up its projects.
func TestBlobsOnASchemaBeforeProposals(t *testing.T) {
	pool := dbtest.Pool(t)
	seed(t, pool)
	exec(t, pool, `DROP TABLE file_proposals`)
	store, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put("p1", "f-notes", strings.NewReader("x"), 0); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := inTx(t, pool, func(tx pgx.Tx) error {
		got, err = Blobs(context.Background(), tx, "p1", store)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"f-notes"}) {
		t.Fatalf("Blobs = %v", got)
	}
}
