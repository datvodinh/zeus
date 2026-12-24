package workplace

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
	"example.com/app/worker/daemon/link/linktest"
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
			p := newPlaces(t, &linktest.Broker{HTTP: s}, Config{}).Open(assigned("r1", c.harness), Stream{})
			p.cwd = c.cwd(t)
			p.SaveCheckpoint(t.Context())
			if n := len(s.all()); n != 0 {
				t.Fatalf("%d uploads", n)
			}
		})
	}
}

func TestACheckpointTheBrokerRefusesIsNotSentAgain(t *testing.T) {
	t.Parallel()
	s := &vault{status: http.StatusRequestEntityTooLarge}
	p := newPlaces(t, &linktest.Broker{HTTP: s}, Config{}).Open(assigned("r1", "codex"), Stream{})
	p.cwd = t.TempDir()
	write(t, filepath.Join(p.cwd, "notes.txt"), "what was done")
	p.SaveCheckpoint(t.Context())
	if n := len(s.all()); n != 1 {
		t.Fatalf("%d uploads, want one", n)
	}
}

// pushing is a run on a worktree of a clone, with work in it, whose broker keeps checkpoints in s.
func pushing(t *testing.T, s *vault) (*Place, string) {
	t.Helper()
	checkout := cloned(t)
	d := newPlaces(t, &linktest.Broker{HTTP: s}, Config{Repos: fixed(map[string]string{"web": checkout})})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	p := d.Open(a, Stream{})
	write(t, filepath.Join(inFolder(t, p).cwd, "work.txt"), "too big to carry")
	return p, git(t, checkout, "remote", "get-url", "origin")
}

func TestPushingABranchPutsTheWorkOnOriginAndUploadsOnlyAPointerToIt(t *testing.T) {
	t.Parallel()
	s := &vault{}
	p, origin := pushing(t, s)
	p.PushBranch(t.Context(), &pb.RunPushBranch{Run: "r1", Branch: "wip/th_r1"}, opened(t, p))
	if got := git(t, origin, "show", "wip/th_r1:work.txt"); got != "too big to carry" {
		t.Fatalf("origin's branch holds %q", got)
	}
	puts := s.all()
	if len(puts) != 1 {
		t.Fatalf("%d uploads, want one", len(puts))
	}
	up := puts[0]
	if up.path != "PUT /v1/checkpoints/r1" || up.meta.Pushed != "wip/th_r1" || up.meta.Repo != "web" || up.meta.Kind != "git" {
		t.Fatalf("upload = %s, meta %+v", up.path, up.meta)
	}
	if bytes.Contains(up.body, []byte("too big to carry")) || len(up.body) > 4096 {
		t.Fatalf("the pointer carries the work: %d bytes", len(up.body))
	}
}

func TestABranchThatCannotBePushedUploadsNothing(t *testing.T) {
	t.Parallel()
	s := &vault{}
	p, _ := pushing(t, s)
	git(t, p.cwd, "config", "remote.origin.pushurl", filepath.Join(t.TempDir(), "nowhere"))
	p.PushBranch(t.Context(), &pb.RunPushBranch{Run: "r1", Branch: "wip/th_r1"}, opened(t, p))
	if n := len(s.all()); n != 0 {
		t.Fatalf("%d uploads for work that is not on origin", n)
	}
}

func TestAPushHasOnlyTheAgentsGitSettingsAndItsProxy(t *testing.T) {
	t.Parallel()
	env := pushEnv(map[string]string{"GIT_CONFIG_COUNT": "0", "HOME": "/not-git", "http_proxy": "http://in-its-jail"}, map[string]string{"http_proxy": "http://here"})
	if slices.Sort(env); !slices.Equal(env, []string{"GIT_CONFIG_COUNT=0", "http_proxy=http://here"}) {
		t.Fatalf("a push has %v", env)
	}
}
