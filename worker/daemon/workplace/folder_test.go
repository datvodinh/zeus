package workplace

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

func TestTheFolderIsAWorktreeOfTheNamedRepositoryOnTheThreadsBranch(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	plain := t.TempDir()
	d := &Places{cfg: Config{WorkDir: filepath.Join(t.TempDir(), "work"), Repos: fixed(map[string]string{"web": repo, "docs": plain})}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	p := inFolder(t, d.Open(a, Stream{}))
	dir := p.cwd
	if dir != filepath.Join(d.cfg.WorkDir, "th_r1") {
		t.Fatalf("workdir = %q", dir)
	}
	if err := p.FromBase(t.Context(), opened(t, p)); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); got != "thread/th_r1" {
		t.Fatalf("the worktree is on %q", got)
	}
	if base := strings.TrimSpace(read(t, dir+".base")); base != git(t, repo, "rev-parse", "HEAD") {
		t.Fatalf("the base file holds %q, want the commit the worktree started on", base)
	}
	write(t, filepath.Join(dir, "work.txt"), "in progress")
	again := inFolder(t, d.Open(a, Stream{}))
	if again.cwd != dir || again.making != nil || read(t, filepath.Join(dir, "work.txt")) != "in progress" {
		t.Fatalf("a second stay of the thread works in %q, made again: %v", again.cwd, again.making != nil)
	}
	b := assigned("r2", "codex")
	b.Thread.Needs = &pb.Needs{Repo: "docs"}
	if dir, err := d.Open(b, Stream{}).workdir(t.Context()); err != nil || dir != plain {
		t.Fatalf("a checkout that is not git: %q, %v, want the folder itself", dir, err)
	}
}

func TestThereIsNoFolderWhenTheWorktreeCannotBeMade(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	work := filepath.Join(t.TempDir(), "work")
	write(t, filepath.Join(work, "th_r1", "in-the-way.txt"), "not a worktree")
	d := &Places{cfg: Config{WorkDir: work, Repos: fixed(map[string]string{"web": repo})}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	if dir, err := d.Open(a, Stream{}).workdir(t.Context()); err == nil || !strings.HasPrefix(err.Error(), "git worktree: ") {
		t.Fatalf("workdir = %q, %v", dir, err)
	}
}

func TestAThreadWithACheckpointStartsFreshAndSaysWhyWhenTheSavedWorkCannotBeRestored(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"the broker has none", http.StatusNotFound, " no checkpoint \n", "the saved work could not be fetched (no checkpoint)"},
		{"a long refusal is cut", http.StatusForbidden, strings.Repeat("x", 4096), "the saved work could not be fetched (" + strings.Repeat("x", 512) + ")"},
		{"an archive that is not one", http.StatusOK, "not gzip", "the saved work could not be unpacked: "},
		{"an empty archive", http.StatusOK, "", "the saved work could not be unpacked: "},
		{"the broker cannot read it, however often it is asked", http.StatusInternalServerError, "a bad disk", "the saved work could not be fetched (a bad disk)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			asked := make(chan string, 1000)
			b := &linktest.Broker{HTTP: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked <- r.Method + " " + r.URL.Path
				w.WriteHeader(c.status)
				_, _ = io.WriteString(w, c.body)
			})}
			a := assigned("r1", "codex")
			a.Checkpoint = &pb.Checkpoint{}
			p := newPlaces(t, b, Config{Beat: time.Millisecond}).Open(a, Stream{There: here})
			dir, err := p.workdir(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(p.restoreErr, c.want) || (c.status != http.StatusOK && p.restoreErr != c.want) {
				t.Fatalf("restoreErr = %.80q, want %.80q", p.restoreErr, c.want)
			}
			if st, err := os.Stat(dir); err != nil || !st.IsDir() {
				t.Fatalf("there is no folder to start in: %v", err)
			}
			if got := <-asked; got != "GET /v1/checkpoints/r1" || c.status != http.StatusInternalServerError && len(asked) > 0 {
				t.Fatalf("the broker was asked %q, and %d times more", got, len(asked))
			}
		})
	}
}
