//go:build integration

package backup

import (
	"context"
	"testing"
)

func TestForgetDeletesOneProjectsBackupAndItsRow(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := context.Background()
	for _, p := range []string{"p1", "p2"} {
		put(t, w.s, p, "sealed")
		if _, err := w.fl.Pool.Exec(ctx, `INSERT INTO project_backups (project_id, machine_id, mark, key_id, bytes) VALUES ($1, 'mac', 'm', 'k', 6)`, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.s.Forget(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Forget(ctx, "p1"); err != nil {
		t.Fatalf("forgetting a backup that is gone: %v", err)
	}
	var n int
	if err := w.fl.Pool.QueryRow(ctx, `SELECT count(*) FROM project_backups WHERE project_id = 'p1'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d rows of p1 left (%v)", n, err)
	}
	if _, err := w.s.blobs.Size(Name("p1")); err == nil {
		t.Fatal("p1's backup is still in the store")
	}
	if _, err := w.s.blobs.Size(Name("p2")); err != nil {
		t.Fatal("p2's backup went")
	}
}
