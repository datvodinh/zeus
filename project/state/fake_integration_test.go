//go:build integration

package state

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

type commit struct {
	branch, message string
	changes         []seam.FileChange
}

// fakeRepo is a repository kept in memory: one branch's files, the bytes of every version it ever had, and the
// commits made to it. A change that names a base is refused as stale when the file is not at that version, as the
// broker refuses it.
type fakeRepo struct {
	seam.Repo
	mu       sync.Mutex
	files    map[string][]byte
	blobs    map[string][]byte
	commits  []commit
	moved    int
	lose     int
	failWith error
}

func newRepo() *fakeRepo { return &fakeRepo{files: map[string][]byte{}, blobs: map[string][]byte{}} }

// put is a commit someone else made: a person on GitHub, a push.
func (r *fakeRepo) put(path, body string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.files[path] = []byte(body)
	r.blobs[BlobSHA([]byte(body))] = []byte(body)
}

func (r *fakeRepo) remove(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.files, path)
}

func (r *fakeRepo) file(path string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.files[path]
	return string(b), ok
}

func (r *fakeRepo) ReadFile(_ context.Context, _, path string) ([]byte, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.files[path]
	return b, ok, nil
}

func (r *fakeRepo) Commit(_ context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failWith != nil {
		return "", r.failWith
	}
	if r.moved > 0 {
		r.moved--
		return "", seam.ErrMoved
	}
	for _, c := range changes {
		now := seam.NoFile
		if b, ok := r.files[c.Path]; ok {
			now = BlobSHA(b)
		}
		if c.Base != "" && c.Base != now {
			return "", fmt.Errorf("%w: %s", seam.ErrStale, c.Path)
		}
	}
	for _, c := range changes {
		if c.Delete {
			delete(r.files, c.Path)
			continue
		}
		r.files[c.Path] = c.Body
		r.blobs[BlobSHA(c.Body)] = c.Body
	}
	r.commits = append(r.commits, commit{branch, message, changes})
	if r.lose > 0 {
		r.lose--
		return "", errors.New("the git host's answer was lost")
	}
	return "sha1", nil
}

func (r *fakeRepo) Blob(_ context.Context, sha string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.blobs[sha]
	if !ok {
		return nil, fmt.Errorf("no blob %s", sha)
	}
	return b, nil
}

func (r *fakeRepo) ListFiles(_ context.Context, _, prefix string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]string{}
	for p, b := range r.files {
		if strings.HasPrefix(p, prefix) {
			out[p] = BlobSHA(b)
		}
	}
	return out, nil
}

func (r *fakeRepo) made() []commit {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.commits)
}

type fakeHost struct {
	repo    *fakeRepo
	repoErr error
	mu      sync.Mutex
	changed []string
	asked   []string
	held    [][]string
}

func (h *fakeHost) Repo(_ context.Context, repo string) (seam.Repo, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked = append(h.asked, repo)
	return h.repo, h.repoErr
}

func (h *fakeHost) Changed(_ context.Context, project string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.changed = append(h.changed, project)
}

func (h *fakeHost) Hold(_ context.Context, _ string, holds []store.StateHold) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var paths []string
	for _, x := range holds {
		paths = append(paths, x.Path)
	}
	h.held = append(h.held, paths)
	return fmt.Sprintf("ap_%d", len(h.held)), nil
}

func (h *fakeHost) cards() [][]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.held)
}

type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	pool *pgxpool.Pool
	q    *store.Queries
}

// newWorld is the writer on a real database with p1 (repository acme/web) and p2 (no repository).
func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := &fakeHost{repo: newRepo()}
	w := &world{t: t, h: h, pool: pool, q: store.New(pool)}
	w.s = New(w.q, slog.New(slog.NewTextHandler(io.Discard, nil)), h)
	for _, sql := range []string{
		`INSERT INTO projects (id, name, repository, instructions) VALUES ('p1', 'One', 'acme/web', 'from the records')`,
		`INSERT INTO projects (id, name) VALUES ('p2', 'Two')`,
	} {
		if _, err := pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func (w *world) must(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) waiting(project string) map[string]store.StateChange {
	w.t.Helper()
	rows, err := w.q.PendingStateChanges(context.Background(), project)
	w.must(err)
	out := map[string]store.StateChange{}
	for _, r := range rows {
		out[r.Path] = r
	}
	return out
}

func (w *world) known() map[string]string {
	w.t.Helper()
	rows, err := w.q.KnownStateFiles(context.Background(), "p1")
	w.must(err)
	out := map[string]string{}
	for _, r := range rows {
		out[r.Path] = r.Sha
	}
	return out
}

// holds is the status of each hold of p1, by path.
func (w *world) holds() map[string]string {
	w.t.Helper()
	rows, err := w.pool.Query(context.Background(), `SELECT path, status FROM state_holds WHERE project_id = 'p1'`)
	w.must(err)
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var p, st string
		w.must(rows.Scan(&p, &st))
		out[p] = st
	}
	return out
}

// write keeps a change and commits it.
func (w *world) write(p, body string) {
	w.t.Helper()
	w.must(w.s.Write(context.Background(), "p1", p, []byte(body), "Write "+p))
	w.must(w.s.push(context.Background(), "p1"))
}
