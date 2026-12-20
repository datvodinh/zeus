package runner

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestMessagesForARunThatIsNotHereAreDropped(t *testing.T) {
	t.Parallel()
	d := &Runner{runs: map[string]*run{}}
	d.Input(&pb.RunInput{Run: "gone", Text: "hello"})
	d.Cancel("gone", "cancelled")
	d.SetModel("gone", "big")
	d.PushBranch(t.Context(), &pb.RunPushBranch{Run: "gone"})
	if d.Count() != 0 {
		t.Fatal("a message made a run")
	}
}

func TestStoppingARunTwiceKeepsTheFirstReason(t *testing.T) {
	t.Parallel()
	d := &Runner{runs: map[string]*run{}}
	r := d.take(assigned("r1", "codex"))
	d.Cancel("r1", "cancelled")
	d.StopAll("daemon stopping")
	if r.stopped != "cancelled" {
		t.Fatalf("stopped = %q", r.stopped)
	}
	select {
	case <-r.halt:
	default:
		t.Fatal("a stopped run was not told to halt")
	}
}

func TestWorkdirIsAWorktreeOfTheNamedRepositoryOnTheThreadsBranch(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	plain := t.TempDir()
	d := &Runner{runs: map[string]*run{}, cfg: Config{WorkDir: filepath.Join(t.TempDir(), "work"), Repos: map[string]string{"web": repo, "docs": plain}}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	r := newRun(d, a)
	dir, err := r.workdir(t.Context())
	if err != nil || dir != filepath.Join(d.cfg.WorkDir, "th_r1") || !r.fresh {
		t.Fatalf("workdir = %q, %v, fresh %v", dir, err, r.fresh)
	}
	if got := git(t, dir, "rev-parse", "--abbrev-ref", "HEAD"); got != "thread/th_r1" {
		t.Fatalf("the worktree is on %q", got)
	}
	if base := strings.TrimSpace(read(t, dir+".base")); base != git(t, repo, "rev-parse", "HEAD") {
		t.Fatalf("the base file holds %q, want the commit the worktree started on", base)
	}
	write(t, filepath.Join(dir, "work.txt"), "in progress")
	again := newRun(d, a)
	if dir2, err := again.workdir(t.Context()); err != nil || dir2 != dir || again.fresh || read(t, filepath.Join(dir, "work.txt")) != "in progress" {
		t.Fatalf("a second run of the thread: %q, %v, fresh %v", dir2, err, again.fresh)
	}
	b := assigned("r2", "codex")
	b.Thread.Needs = &pb.Needs{Repo: "docs"}
	if dir, err := newRun(d, b).workdir(t.Context()); err != nil || dir != plain {
		t.Fatalf("a checkout that is not git: %q, %v, want the folder itself", dir, err)
	}
}

func TestWorkdirFailsWhenTheWorktreeCannotBeMade(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	work := filepath.Join(t.TempDir(), "work")
	write(t, filepath.Join(work, "th_r1", "in-the-way.txt"), "not a worktree")
	d := &Runner{runs: map[string]*run{}, cfg: Config{WorkDir: work, Repos: map[string]string{"web": repo}}}
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	if dir, err := newRun(d, a).workdir(t.Context()); err == nil || !strings.HasPrefix(err.Error(), "git worktree: ") {
		t.Fatalf("workdir = %q, %v", dir, err)
	}
}

func TestARunWithACheckpointStartsFreshAndSaysWhyWhenTheSavedWorkCannotBeRestored(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"the broker has none", http.StatusNotFound, " no checkpoint \n", "the saved work could not be fetched (no checkpoint)"},
		{"a long refusal is cut", http.StatusBadGateway, strings.Repeat("x", 4096), "the saved work could not be fetched (" + strings.Repeat("x", 512) + ")"},
		{"an archive that is not one", http.StatusOK, "not gzip", "the saved work could not be unpacked: "},
		{"an empty archive", http.StatusOK, "", "the saved work could not be unpacked: "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			asked := make(chan string, 1)
			b := &broker{http: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked <- r.Method + " " + r.URL.Path
				w.WriteHeader(c.status)
				_, _ = io.WriteString(w, c.body)
			})}
			a := assigned("r1", "codex")
			a.Checkpoint = &pb.Checkpoint{}
			r := newRun(newRunner(t, b, Config{}), a)
			dir, err := r.workdir(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(r.restoreErr, c.want) || (c.status != http.StatusOK && r.restoreErr != c.want) {
				t.Fatalf("restoreErr = %.80q, want %.80q", r.restoreErr, c.want)
			}
			if st, err := os.Stat(dir); err != nil || !st.IsDir() {
				t.Fatalf("the run has no folder to start in: %v", err)
			}
			if got := <-asked; got != "GET /v1/checkpoints/r1" {
				t.Fatalf("the broker was asked %q", got)
			}
		})
	}
}

func TestDiffReportsWhatAThreadsWorktreeChanges(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	b := &broker{}
	d := newRunner(t, b, Config{Repos: map[string]string{"web": repo}})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	dir, err := newRun(d, a).workdir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "new.go"), "package x\n")
	write(t, filepath.Join(dir, ".env"), "TOKEN=1\n")
	write(t, filepath.Join(d.cfg.WorkDir, "plain", "a.txt"), "not git")
	report := func(id, thread string) *pb.DiffReport {
		d.Diff(t.Context(), &pb.DiffGet{Id: id, Thread: thread})
		return b.await(t, "the diff report "+id, func(r *pb.Request) bool { return r.GetDiffReport().GetId() == id }).GetDiffReport()
	}
	rep := report("d1", "th_r1")
	if !rep.GetFound() || rep.GetError() != "" {
		t.Fatalf("report = %v", rep)
	}
	var paths []string
	for _, f := range rep.GetChanges().GetFiles() {
		paths = append(paths, f.GetPath()+":"+f.GetStatus())
	}
	if !slices.Contains(paths, "new.go:added") {
		t.Errorf("changes = %v, want new.go added", paths)
	}
	for _, f := range rep.GetChanges().GetFiles() {
		if strings.Contains(f.String(), "TOKEN=1") {
			t.Errorf("the report holds the contents of a file named as a secret: %v", f)
		}
	}
	for id, thread := range map[string]string{"d2": "th_unknown", "d3": "plain", "d4": "../th_r1", "d5": filepath.Join(d.cfg.WorkDir, "th_r1"), "d6": ""} {
		if rep := report(id, thread); rep.GetFound() || rep.GetChanges() != nil {
			t.Errorf("thread %q: report = %v, want not found", thread, rep)
		}
	}
}
