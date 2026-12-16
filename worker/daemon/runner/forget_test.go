package runner

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Spike S2 (contract-leftovers) found that a thread's folders stay after its run: Forget is what removes them.
func TestForgetRemovesADeletedProjectsThreadFoldersAndNoOther(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	d := &Runner{cfg: Config{WorkDir: work}, log: slog.New(slog.DiscardHandler), runs: map[string]*run{
		"r_live": {a: &pb.RunAssigned{Thread: &pb.Thread{Id: "t_live", Project: "p1"}}},
	}}
	for _, p := range []string{
		"projects/p1/t1/notes.md", "projects/p1/t1.sync.json", "t1/main.go",
		"projects/p1/t_live/notes.md", "t_live/main.go",
		"projects/p2/t2/notes.md", "t2/main.go",
		"staging/p1/t1/frame.png", "staging/p1/t1.json", "staging/p1/t3/frame.png", "t3/main.go",
		"staging/p1/t_live/frame.png", "staging/p2/t2/frame.png",
	} {
		touch(t, filepath.Join(work, p))
	}
	d.Forget("p1")
	for p, want := range map[string]bool{
		"projects/p1/t1": false, "projects/p1/t1.sync.json": false, "t1": false,
		"projects/p1/t_live": true, "t_live": true,
		"projects/p2/t2": true, "t2": true,
		"staging/p1/t1": false, "staging/p1/t1.json": false, "staging/p1/t3": false, "t3": false,
		"staging/p1/t_live": true, "staging/p2/t2": true,
	} {
		if got := exists(filepath.Join(work, p)); got != want {
			t.Errorf("%s there: %v, want %v", p, got, want)
		}
	}
	d.mu.Lock()
	delete(d.runs, "r_live")
	d.mu.Unlock()
	d.Forget("p1")
	if exists(filepath.Join(work, "projects", "p1")) || exists(filepath.Join(work, "t_live")) || exists(filepath.Join(work, "staging", "p1")) {
		t.Fatal("the folders of a run that ended stay after the next Forget")
	}
}

// A project whose runs worked in worktrees has no synced copy here, only staging folders: Forget removes those too.
func TestForgetRemovesTheStagingFoldersOfAProjectWithNoCopy(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	d := &Runner{cfg: Config{WorkDir: work}, log: slog.New(slog.DiscardHandler), runs: map[string]*run{}}
	touch(t, filepath.Join(work, "staging", "p1", "t1", "frame.png"))
	d.Forget("p1")
	if exists(filepath.Join(work, "staging", "p1")) {
		t.Fatal("the staging folders of a deleted project stayed")
	}
}

func TestForgetTakesOnlyAPlainProjectID(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	touch(t, filepath.Join(work, "keep", "x"))
	d := &Runner{cfg: Config{WorkDir: filepath.Join(work, "work")}, log: slog.New(slog.DiscardHandler), runs: map[string]*run{}}
	for _, id := range []string{"", ".", "..", "../../keep", `a\b`} {
		d.Forget(id)
	}
	if !exists(filepath.Join(work, "keep", "x")) {
		t.Fatal("Forget removed a folder outside the work folder")
	}
}
