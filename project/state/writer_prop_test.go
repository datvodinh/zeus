//go:build integration

package state

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

// watchedRepo is fakeRepo that notes every version the writer commits over.
type watchedRepo struct {
	*fakeRepo
	over []string
}

func (r *watchedRepo) Commit(ctx context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	r.mu.Lock()
	var over []string
	for _, c := range changes {
		if b, ok := r.files[c.Path]; ok {
			over = append(over, c.Path+"@"+BlobSHA(b))
		}
	}
	r.mu.Unlock()
	before := len(r.fakeRepo.made())
	sha, err := r.fakeRepo.Commit(ctx, branch, message, changes)
	if len(r.fakeRepo.made()) > before {
		r.over = append(r.over, over...)
	}
	return sha, err
}

// Bug (single-writer H1): the writer committed whole files over the branch, replacing a person's edit on GitHub.
// Property: whatever order writes, outside changes, commits, lost answers and decisions come in, it never commits over
// an outside version nobody decided about, and once every card is answered the branch holds only its own or kept ones.
func TestWriterNeverOverwritesProp(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.Pool(t)
	if _, err := pool.Exec(ctx, `INSERT INTO projects (id, name, repository) VALUES ('p1', 'One', 'acme/web')`); err != nil {
		t.Fatal(err)
	}
	q := store.New(pool)
	paths := []string{".zeus/memory/a.md", ".zeus/memory/b.md", ".zeus/files/c.md"}
	rapid.Check(t, func(t *rapid.T) {
		for _, table := range []string{"state_changes", "state_files", "state_heads", "state_holds"} {
			if _, err := pool.Exec(ctx, `DELETE FROM `+table); err != nil {
				t.Fatal(err)
			}
		}
		repo := &watchedRepo{fakeRepo: newRepo()}
		h := &fakeHost{}
		s := New(q, slog.New(slog.NewTextHandler(io.Discard, nil)), &propHost{fakeHost: h, repo: repo})
		s.Importer(".zeus/", func(context.Context, string, string, []byte, bool, string) error { return nil })
		if err := s.Watch(ctx, "p1"); err != nil {
			t.Fatal(err)
		}
		outside := map[string]bool{}
		decide := func(keep bool) {
			cards := h.cards()
			if len(cards) == 0 {
				return
			}
			card := rapid.IntRange(1, len(cards)).Draw(t, "card")
			s.Decide(ctx, fmt.Sprintf("ap_%d", card), keep, "you")
		}
		for range rapid.IntRange(1, 40).Draw(t, "steps") {
			p := rapid.SampledFrom(paths).Draw(t, "path")
			switch rapid.SampledFrom([]string{"write", "delete", "outside", "outside_remove", "push", "watch", "keep", "put", "pass", "lose"}).Draw(t, "step") {
			case "write":
				_ = s.Write(ctx, "p1", p, []byte(rapid.SampledFrom([]string{"w1", "w2", "w3"}).Draw(t, "body")), "w")
			case "delete":
				_ = s.Delete(ctx, "p1", p, "d")
			case "outside":
				body := rapid.SampledFrom([]string{"o1", "o2", "o3"}).Draw(t, "body")
				repo.put(p, body)
				outside[p+"@"+BlobSHA([]byte(body))] = true
			case "outside_remove":
				repo.remove(p)
			case "push":
				_ = s.push(ctx, "p1")
			case "watch":
				_ = s.Watch(ctx, "p1")
			case "keep":
				decide(true)
			case "put":
				decide(false)
			case "pass":
				s.pass(ctx, false)
			case "lose":
				repo.mu.Lock()
				repo.lose = 1
				repo.mu.Unlock()
			}
		}
		repo.mu.Lock()
		repo.lose = 0
		repo.mu.Unlock()
		for range 8 {
			_ = s.Watch(ctx, "p1")
			for i := range h.cards() {
				s.Decide(ctx, fmt.Sprintf("ap_%d", i+1), rapid.Bool().Draw(t, "keep at the end"), "you")
			}
			s.pass(ctx, false)
			s.pass(ctx, false)
		}
		decided := map[string]bool{}
		kept := map[string]bool{}
		rows, err := pool.Query(ctx, `SELECT path, head_sha, status FROM state_holds WHERE status IN ('kept', 'put_back')`)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var p, sha, status string
			if err := rows.Scan(&p, &sha, &status); err != nil {
				t.Fatal(err)
			}
			decided[p+"@"+sha] = true
			kept[p+"@"+sha] = kept[p+"@"+sha] || status == "kept"
		}
		rows.Close()
		for _, v := range repo.over {
			if outside[v] && !decided[v] {
				t.Fatalf("the writer committed over %s, made outside, which no person decided about", v)
			}
		}
		if open, err := q.OpenStateHolds(ctx, "p1"); err != nil || len(open) > 0 {
			t.Fatalf("holds still open after every card was answered: %v, %v", open, err)
		}
		for p, b := range repo.files {
			v := p + "@" + BlobSHA(b)
			if outside[v] && !kept[v] {
				t.Fatalf("the branch holds %s (%q), made outside and never kept", v, b)
			}
		}
	})
}

// propHost answers the writer with the watched repository.
type propHost struct {
	*fakeHost
	repo *watchedRepo
}

func (h *propHost) Repo(context.Context, string) (seam.Repo, error) { return h.repo, nil }
