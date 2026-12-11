//go:build integration

package host

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"pgregory.net/rapid"

	"example.com/app/project/blob"
	"example.com/app/shared/db/dbtest"
)

// Bug H4 (project-host-resilience): a standby took a project over only with a copy on its own schema, so a
// migration that reached it first stranded the copy. Property: a copy made on any older schema, opened forward,
// gives the same rows, blobs and stream heads as a copy of the project brought to the newest schema first.
func TestOpeningForwardEqualsCopyingNew(t *testing.T) {
	// Each case migrates three schemas from empty: 15 cases, not rapid's 100, unless -rapid.checks says otherwise.
	if f := flag.Lookup("rapid.checks"); f != nil && f.Value.String() == f.DefValue {
		_ = f.Value.Set("15")
		defer func() { _ = f.Value.Set(f.DefValue) }()
	}
	src, dsn := dbtest.New(t), dbtest.New(t)
	pool := inSchema(t, dsn, "public")
	if _, err := pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key) VALUES ('mac_a', 'mac-a', 'worker', 'a')`); err != nil {
		t.Fatal(err)
	}
	all := versions(t)
	newest := all[len(all)-1]
	var older []int64
	for _, v := range all {
		if v >= firstCopySchema && v < newest {
			older = append(older, v)
		}
	}
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		p := project{
			id:         fmt.Sprintf("p%d", n),
			repos:      rapid.SampledFrom([]string{"", "acme/one", "acme/one,acme/two"}).Draw(rt, "repos"),
			visibility: rapid.SampledFrom([]string{"tree", "project", "team", "private"}).Draw(rt, "visibility"),
			env:        rapid.SampledFrom([]string{"dev", "staging", "prod"}).Draw(rt, "env"),
			threads:    rapid.SliceOfN(rapid.StringMatching(`[a-z ]{1,12}`), 0, 3).Draw(rt, "threads"),
			runsDone:   rapid.IntRange(0, 2).Draw(rt, "runs"),
			chat:       rapid.SliceOfN(rapid.StringMatching(`[\p{L}\p{N} .,!?"'\\]{0,24}`), 0, 5).Draw(rt, "chat"),
			memory:     rapid.SliceOfN(rapid.StringMatching(`[a-z ]{1,20}`), 0, 3).Draw(rt, "memory"),
			approvals:  rapid.SliceOfN(rapid.SampledFrom([]string{"dev|bash|git push", "prod|*|*", "bash|ls", "*"}), 0, 3).Draw(rt, "approvals"),
			files:      rapid.MapOfN(rapid.StringMatching(`[a-z]{1,8}\.md`), rapid.SliceOfN(rapid.Byte(), 0, 64), 0, 3).Draw(rt, "files"),
		}
		at := rapid.SampledFrom(older).Draw(rt, "schema")
		forward := opened(t, dsn, pool, p.id, at, newest, kept(t, p.id, copyOf(t, src, p, at, false)))
		made := opened(t, dsn, pool, p.id, newest, newest, kept(t, p.id, copyOf(t, src, p, at, true)))
		if forward.err != nil || made.err != nil {
			rt.Fatalf("opened forward from %d: %v; made on the newest: %v", at, forward.err, made.err)
		}
		for table, rows := range made.rows {
			if !slices.Equal(forward.rows[table], rows) {
				rt.Fatalf("%s opened forward from %d:\n%v\nmade on the newest:\n%v", table, at, forward.rows[table], rows)
			}
		}
		if len(forward.rows) != len(made.rows) {
			rt.Fatalf("tables opened forward %v, made on the newest %v", forward.rows, made.rows)
		}
		for name, b := range p.files {
			if got := forward.blob(name); !slices.Equal(got, b) && len(got)+len(b) > 0 {
				rt.Fatalf("blob %s opened forward: %q, want %q", name, got, b)
			}
		}
		if left := scratches(t, pool); len(left) != 0 {
			rt.Fatalf("scratch schemas left: %v", left)
		}
	})
}

// openedCopy is what opening a copy wrote, read back before it was undone.
type openedCopy struct {
	rows    map[string][]string
	blobs   *blob.Store
	project string
	err     error
}

func (o openedCopy) blob(path string) []byte {
	var out bytes.Buffer
	_ = o.blobs.Get(o.project, o.project+"-"+path, &out)
	return out.Bytes()
}

// opened opens the copy in store into the records at dsn in a transaction that is undone after its rows are read.
func opened(t *testing.T, dsn string, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, project string, at, newest int64, store *blob.Store,
) openedCopy {
	t.Helper()
	ctx := context.Background()
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out := openedCopy{blobs: blobs, project: project}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if out.err = openCopy(ctx, dsn, tx, store, blobs, project, at, newest); out.err == nil {
		out.rows, out.err = rowsIn(ctx, tx, project)
	}
	return out
}
