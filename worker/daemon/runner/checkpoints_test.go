package runner

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/checkpoint"
)

// put is one checkpoint the broker was sent.
type put struct {
	path, kind string
	meta       checkpoint.Meta
	body       []byte
}

// vault is the broker's checkpoint route: it keeps what it is sent and answers with status.
type vault struct {
	mu     sync.Mutex
	status int
	puts   []put
}

func (s *vault) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	p := put{path: r.Method + " " + r.URL.Path, kind: r.Header.Get("Content-Type"), body: body}
	raw, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-Checkpoint-Meta"))
	_ = json.Unmarshal(raw, &p.meta)
	s.mu.Lock()
	s.puts = append(s.puts, p)
	status := s.status
	s.mu.Unlock()
	if status != 0 {
		w.WriteHeader(status)
	}
}

func (s *vault) all() []put {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.puts)
}

func TestATurnEndUploadsTheWorkFolderWithoutFilesThatHoldASecret(t *testing.T) {
	t.Parallel()
	s := &vault{}
	r := newRun(newRunner(t, &broker{http: s}, Config{}), assigned("r1", "codex"))
	r.cwd = filepath.Join(t.TempDir(), "th_r1")
	write(t, filepath.Join(r.cwd, "notes.txt"), "what was done")
	write(t, filepath.Join(r.cwd, "config.env"), "TOKEN=sk-run-secret-value-1234567890")
	r.known = [][]byte{[]byte("sk-run-secret-value-1234567890")}
	r.saveCheckpoint(t.Context())
	puts := s.all()
	if len(puts) != 1 {
		t.Fatalf("%d uploads, want one", len(puts))
	}
	p := puts[0]
	if p.path != "PUT /v1/checkpoints/r1" || p.kind != "application/gzip" || p.meta.Kind != "files" {
		t.Fatalf("upload = %s %s, meta %+v", p.path, p.kind, p.meta)
	}
	if !slices.Contains(p.meta.Dropped, "config.env") {
		t.Fatalf("dropped = %v, want the file that holds the run's secret", p.meta.Dropped)
	}
	if bytes.Contains(p.body, []byte("sk-run-secret")) {
		t.Fatal("the upload holds the secret")
	}
	back := filepath.Join(t.TempDir(), "back")
	if _, err := checkpoint.Restore(bytes.NewReader(p.body), back, "", "th_r1"); err != nil {
		t.Fatalf("the upload does not restore: %v", err)
	}
	if read(t, filepath.Join(back, "notes.txt")) != "what was done" {
		t.Fatal("the restored folder does not hold the work")
	}
}

func TestNoCheckpointIsUploaded(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		harness string
		cwd     func(t *testing.T) string
	}{
		{"for a script", "script", func(t *testing.T) string { return t.TempDir() }},
		{"for a run with no folder", "codex", func(*testing.T) string { return "" }},
		{"for a folder that is gone", "codex", func(t *testing.T) string { return filepath.Join(t.TempDir(), "gone") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := &vault{}
			r := newRun(newRunner(t, &broker{http: s}, Config{}), assigned("r1", c.harness))
			r.cwd = c.cwd(t)
			r.saveCheckpoint(t.Context())
			if n := len(s.all()); n != 0 {
				t.Fatalf("%d uploads", n)
			}
		})
	}
}

func TestACheckpointTheBrokerRefusesIsNotSentAgain(t *testing.T) {
	t.Parallel()
	s := &vault{status: http.StatusRequestEntityTooLarge}
	r := newRun(newRunner(t, &broker{http: s}, Config{}), assigned("r1", "codex"))
	r.cwd = t.TempDir()
	write(t, filepath.Join(r.cwd, "notes.txt"), "what was done")
	r.saveCheckpoint(t.Context())
	if n := len(s.all()); n != 1 {
		t.Fatalf("%d uploads, want one", n)
	}
}

// pushing is a run on a worktree of a clone, with work in it, whose broker keeps checkpoints in s.
func pushing(t *testing.T, s *vault) (*run, string) {
	t.Helper()
	checkout, _ := cloned(t)
	d := newRunner(t, &broker{http: s}, Config{Repos: map[string]string{"web": checkout}})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	r := newRun(d, a)
	dir, err := r.workdir()
	if err != nil {
		t.Fatal(err)
	}
	r.cwd = dir
	write(t, filepath.Join(dir, "work.txt"), "too big to carry")
	return r, git(t, checkout, "remote", "get-url", "origin")
}

func TestPushingABranchPutsTheWorkOnOriginAndUploadsOnlyAPointerToIt(t *testing.T) {
	t.Parallel()
	s := &vault{}
	r, origin := pushing(t, s)
	r.pushBranch(t.Context(), &pb.RunPushBranch{Run: "r1", Branch: "wip/th_r1"})
	if got := git(t, origin, "show", "wip/th_r1:work.txt"); got != "too big to carry" {
		t.Fatalf("origin's branch holds %q", got)
	}
	puts := s.all()
	if len(puts) != 1 {
		t.Fatalf("%d uploads, want one", len(puts))
	}
	p := puts[0]
	if p.path != "PUT /v1/checkpoints/r1" || p.meta.Pushed != "wip/th_r1" || p.meta.Repo != "web" || p.meta.Kind != "git" {
		t.Fatalf("upload = %s, meta %+v", p.path, p.meta)
	}
	if bytes.Contains(p.body, []byte("too big to carry")) || len(p.body) > 4096 {
		t.Fatalf("the pointer carries the work: %d bytes", len(p.body))
	}
}

func TestABranchThatCannotBePushedUploadsNothing(t *testing.T) {
	t.Parallel()
	s := &vault{}
	r, _ := pushing(t, s)
	r.env = map[string]string{"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "remote.origin.pushurl", "GIT_CONFIG_VALUE_0": filepath.Join(t.TempDir(), "nowhere"), "HOME": "/not-git"}
	r.pushBranch(t.Context(), &pb.RunPushBranch{Run: "r1", Branch: "wip/th_r1"})
	if n := len(s.all()); n != 0 {
		t.Fatalf("%d uploads for work that is not on origin", n)
	}
	if env := r.gitEnv(); len(env) != 3 || slices.Contains(env, "HOME=/not-git") {
		t.Fatalf("git env = %v, want only the run's GIT_ settings", env)
	}
}
