//go:build integration

package files

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

// world is the files service on a real database, a blob store on disk and a fake integration branch, with project
// p1 (no repository) and pg (one) in it.
type world struct {
	t     *testing.T
	s     *Service
	h     *fakeHost
	pool  *pgxpool.Pool
	q     *store.Queries
	blobs *blob.Store
	git   *fakeGit
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	blobs, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := &fakeHost{}
	w := &world{t: t, h: h, pool: pool, q: store.New(pool), blobs: blobs}
	w.git = newFakeGit()
	w.s = New(w.q, blobs, h, w.git)
	w.exec(`INSERT INTO projects (id, name) VALUES ('p1', 'One')`)
	w.exec(`INSERT INTO projects (id, name, repository) VALUES ('pg', 'Git', 'acme/git')`)
	return w
}

func (w *world) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatalf("%s: %v", sql, err)
	}
}

// put stores body at path as the person, with no version check.
func (w *world) put(path, body string) store.ProjectFile {
	w.t.Helper()
	f, conflict, err := w.s.putFile(context.Background(), "p1", path, -1, strings.NewReader(body), "human", "", "you")
	if err != nil || conflict {
		w.t.Fatalf("put %s: conflict %v, err %v", path, conflict, err)
	}
	return f
}

// paths lists the stored paths of p1 in order.
func (w *world) paths() []string {
	w.t.Helper()
	fs, err := w.q.ListFiles(context.Background(), "p1")
	if err != nil {
		w.t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		out = append(out, f.Path)
	}
	return out
}

func (w *world) row(path string) store.ProjectFile {
	w.t.Helper()
	f, err := w.q.GetFile(context.Background(), store.GetFileParams{ProjectID: "p1", Path: path})
	if err != nil {
		w.t.Fatalf("no row for %s: %v", path, err)
	}
	return f
}

func (w *world) has(path string) bool { return slices.Contains(w.paths(), path) }

// content reads path back through the service.
func (w *world) content(path string) string {
	w.t.Helper()
	var buf bytes.Buffer
	if err := w.s.readFile(context.Background(), "p1", nil, path, &buf); err != nil {
		w.t.Fatalf("read %s: %v", path, err)
	}
	return buf.String()
}

// blobCount is how many sealed blobs the store holds.
func (w *world) blobCount() int {
	w.t.Helper()
	names, err := w.blobs.Names("")
	if err != nil {
		w.t.Fatal(err)
	}
	return len(names)
}
