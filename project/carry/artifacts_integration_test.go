//go:build integration

package carry

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/shared/common/artifact"
	"example.com/app/shared/db/dbtest"
)

func seedArtifacts(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	exec(t, pool, `INSERT INTO artifacts (project_id, name, kind, title, thread_id, version) VALUES
		('p1', 'plan', 'doc', 'Plan', 't1', 2), ('p2', 'plan', 'doc', 'elsewhere', 't2', 1)`)
	exec(t, pool, `INSERT INTO artifact_versions (project_id, name, version, kind, title, entry, files, thread_id) VALUES
		('p1', 'plan', 1, 'doc', 'Plan', 'index.md', '[{"path":"index.md","sha256":"aa","size":1,"mime":"text/markdown"}]', 't1'),
		('p1', 'plan', 2, 'doc', 'Plan', 'index.md', '[{"path":"index.md","sha256":"bb","size":1,"mime":"text/markdown"},{"path":"a.png","sha256":"aa","size":1,"mime":"image/png"}]', 't1'),
		('p2', 'plan', 1, 'doc', 'elsewhere', 'index.md', '[{"path":"index.md","sha256":"cc","size":1,"mime":"text/markdown"}]', 't2')`)
	exec(t, pool, `INSERT INTO artifact_rows (project_id, name, key, value, by_name) VALUES
		('p1', 'plan', 'ship', '{"done": true}', 'Dana'), ('p2', 'plan', 'ship', '"elsewhere"', 'Lee')`)
}

// artifacts: a project's artifacts, every version of them, each version's files and its pages' rows go with it to
// another computer, its standby's copy and its backup, and only its own.
func TestAProjectsArtifactsGoWithIt(t *testing.T) {
	from, to := dbtest.Pool(t), dbtest.Pool(t)
	seed(t, from)
	seedArtifacts(t, from)
	exec(t, to, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved')`)

	batches := export(t, from, "p1")
	var order []string
	for _, b := range batches {
		order = append(order, b.table)
		if strings.Contains(string(b.rows), "elsewhere") {
			t.Fatalf("the %s batch holds another project's rows", b.table)
		}
	}
	if !slices.Equal(order, []string{"projects", "threads", "project_files", "artifacts", "artifact_versions", "artifact_rows", "runs", "events", "stream_heads"}) {
		t.Fatalf("tables exported, in order: %v", order)
	}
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
	if err := to.QueryRow(context.Background(), `SELECT string_agg(v.name || '@' || v.version || ':' || jsonb_array_length(v.files), ',' ORDER BY v.version)
		FROM artifact_versions v JOIN artifacts a USING (project_id, name) WHERE a.version = 2`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "plan@1:1,plan@2:2" {
		t.Fatalf("the versions at the other end: %q", got)
	}
	if err := to.QueryRow(context.Background(), `SELECT string_agg(key || '=' || value::text || ' by ' || by_name, ',') FROM artifact_rows`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != `ship={"done": true} by Dana` {
		t.Fatalf("the rows at the other end: %q", got)
	}

	store, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{artifact.BlobName("p1", "aa"), artifact.BlobName("p1", "bb"), artifact.BlobName("p2", "cc"), artifact.BlobName("p2", "aa")} {
		if _, err := store.Put("p1", n, strings.NewReader("x"), 0); err != nil {
			t.Fatal(err)
		}
	}
	names := blobsOf(t, from, store)
	if want := []string{artifact.BlobName("p1", "aa"), artifact.BlobName("p1", "bb")}; !slices.Equal(names, sorted(want)) {
		t.Fatalf("Blobs = %v, want each file of p1's versions once: %v", names, want)
	}

	if err := inTx(t, from, func(tx pgx.Tx) error { return Delete(context.Background(), tx, "p1") }); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if n := count(t, from, `SELECT (SELECT count(*) FROM artifacts) + (SELECT count(*) FROM artifact_versions)`); n != 2 {
		t.Fatalf("after the delete %d artifact rows are left, want p2's 2", n)
	}

	old := dbtest.Pool(t)
	seed(t, old)
	exec(t, old, `DROP TABLE artifact_rows; DROP TABLE artifact_proposals; DROP TABLE artifact_comments; DROP TABLE artifact_versions; DROP TABLE artifacts`)
	if got := blobsOf(t, old, store); len(got) != 0 {
		t.Fatalf("a schema before artifacts names %v", got)
	}
}

func blobsOf(t *testing.T, pool *pgxpool.Pool, store *blob.Store) []string {
	t.Helper()
	var got []string
	if err := inTx(t, pool, func(tx pgx.Tx) error {
		var err error
		got, err = Blobs(context.Background(), tx, "p1", store)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func sorted(s []string) []string { slices.Sort(s); return s }
