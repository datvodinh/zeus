//go:build integration

package backup

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// A backup of a project gone for 7 days is deleted with its row; one gone for less, one of a project on a computer or
// in the broker's records, and one of a project lost with its computer stay. Since when each was gone outlives the
// service, as it outlives a broker restart.
func TestABackupOfAGoneProjectIsDeleted(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.on(t)
	ctx := t.Context()
	for _, p := range []string{"old", "new", "held", "local", "fresh"} {
		put(t, w.s, p, "sealed")
		if _, err := w.fl.Pool.Exec(ctx, `INSERT INTO project_backups (project_id, machine_id, mark, key_id, bytes) VALUES ($1, 'mac', 'm', 'k', 6)`, p); err != nil {
			t.Fatal(err)
		}
	}
	w.fl.Hold(t, "gone-computer", project("held", "gone-computer"))
	if _, err := w.fl.Pool.Exec(ctx, `INSERT INTO projects (id, name) VALUES ('local', 'Local')`); err != nil {
		t.Fatal(err)
	}
	since, _ := json.Marshal(map[string]int64{
		"old": time.Now().Add(-8 * 24 * time.Hour).UnixMilli(), "new": time.Now().Add(-6 * 24 * time.Hour).UnixMilli(),
		"held": time.Now().Add(-30 * 24 * time.Hour).UnixMilli(),
	})
	if _, err := w.fl.Pool.Exec(ctx, `INSERT INTO settings (key, value) VALUES ('backup.gone', $1)`, since); err != nil {
		t.Fatal(err)
	}

	w.s.Pass(ctx)

	rows, err := w.fl.Pool.Query(ctx, `SELECT project_id FROM project_backups ORDER BY project_id`)
	if err != nil {
		t.Fatal(err)
	}
	left, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"fresh", "held", "local", "new"}; !slices.Equal(left, want) {
		t.Fatalf("backups left %v, want %v", left, want)
	}
	if _, err := w.s.blobs.Size(Name("old")); err == nil {
		t.Fatal("the backup gone for 8 days is still in the store")
	}
	for _, p := range left {
		if _, err := w.s.blobs.Size(Name(p)); err != nil {
			t.Fatalf("%s's backup went from the store", p)
		}
	}

	// A new service reads since when each was gone: fresh counts from the first pass, held is in a place.
	w.s = New(w.fl.Pool, w.fl.Homes, w.s.blobs, time.Hour, 0, w.s.hooks, w.s.logger)
	gone := w.s.goneSince(ctx)
	if _, has := gone["held"]; has || gone["fresh"] == 0 || gone["new"] == 0 || len(gone) != 2 {
		t.Fatalf("since when backups' projects are gone: %v", gone)
	}
	w.s.goneFor = time.Nanosecond
	w.s.Pass(ctx)
	if w.s.Has(ctx, "fresh") || w.s.Has(ctx, "new") || !w.s.Has(ctx, "held") || !w.s.Has(ctx, "local") {
		t.Fatal("past the wait, the backups of the projects that are gone are not the only ones deleted")
	}
}
