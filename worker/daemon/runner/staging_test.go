package runner

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// stagedRoute is the broker's route for staged files: it notes each proposal and answers with code.
type stagedRoute struct {
	mu   sync.Mutex
	got  []url.Values
	code int
}

func (s *stagedRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method != http.MethodPost || r.URL.Path != "/v1/files/r1/staged" {
		http.NotFound(w, r)
		return
	}
	s.got = append(s.got, r.URL.Query())
	if s.code != 0 {
		http.Error(w, "refused", s.code)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Query().Get("path"), "version": 0, "proposed": true, "id": "fp_1"})
}

// proposed are the paths proposed since the last call, with the key, hash and size each named.
func (s *stagedRoute) proposed() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, q := range s.got {
		out = append(out, q.Get("path")+" "+q.Get("key")+" "+q.Get("sha256")+" "+q.Get("size"))
	}
	s.got = nil
	slices.Sort(out)
	return out
}

// bucketStage is this computer's staging folder in the bucket: what it was sent.
type bucketStage struct {
	mu   sync.Mutex
	sent []string
	fail bool
}

func (b *bucketStage) stage(_ context.Context, project, thread, p, path, sum string) (key string, size int64, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail {
		return "", 0, errors.New("the bucket did not answer")
	}
	body, err := os.ReadFile(path)
	if err != nil || sumOf(body) != sum {
		return "", 0, errors.New("the file changed while it was sent")
	}
	b.sent = append(b.sent, p+"="+string(body))
	return "w1/staging/m1/" + project + "/" + thread + "/" + sum + "/" + p, int64(len(body)), nil
}

func (b *bucketStage) took() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.sent
	b.sent = nil
	slices.Sort(out)
	return out
}

func sumOf(b []byte) string { return sum(string(b)) }

// stagingRun is a run in a worktree of a project whose assets are mounted: it has a staging folder, no synced copy.
// The mount is read only and the project has no assets yet, so its folder there is missing.
func stagingRun(t *testing.T, route *stagedRoute, up *bucketStage) *run {
	t.Helper()
	mnt, repo := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(mnt, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(mnt, 0o700) })
	d := newRunner(t, &broker{http: route}, Config{Assets: func(project string) string { return filepath.Join(mnt, project) }, Stage: up.stage})
	a := assigned("r1", "claude-code")
	a.Thread.Project = "prj_1"
	r := newRun(d, a)
	r.cwd = repo
	if r.files = r.projectFiles(); r.files != nil || r.assets != filepath.Join(mnt, "prj_1") {
		t.Fatalf("a run in a worktree got files %v, assets %q", r.files, r.assets)
	}
	if want := filepath.Join(d.cfg.WorkDir, "staging", "prj_1", "th_r1"); r.staging != want || !exists(want) {
		t.Fatalf("its staging folder is %q, want %q made", r.staging, want)
	}
	return r
}

// single-writer: what a run leaves in its staging folder goes up to this computer's staging folder in the bucket
// when its turn ends and is proposed for the project's assets; a file goes up again only when it changed, a refused
// proposal waits for a change too, and an upload that failed is tried again at the next turn end.
func TestStagedFilesGoUpWhenTheyChange(t *testing.T) {
	t.Parallel()
	route, up := &stagedRoute{}, &bucketStage{}
	r := stagingRun(t, route, up)
	write(t, filepath.Join(r.staging, "renders", "frame.png"), "F1")
	write(t, filepath.Join(r.staging, "logo.png"), "L1")
	write(t, filepath.Join(r.staging, "logo.png.part"), "half")
	r.stageUp(t.Context())
	if got := up.took(); !slices.Equal(got, []string{"logo.png=L1", "renders/frame.png=F1"}) {
		t.Fatalf("sent to the bucket %v", got)
	}
	want := []string{
		"logo.png w1/staging/m1/prj_1/th_r1/" + sum("L1") + "/logo.png " + sum("L1") + " 2",
		"renders/frame.png w1/staging/m1/prj_1/th_r1/" + sum("F1") + "/renders/frame.png " + sum("F1") + " 2",
	}
	if got := route.proposed(); !slices.Equal(got, want) {
		t.Fatalf("proposed %v, want %v", got, want)
	}

	r.stageUp(t.Context())
	if got, sent := route.proposed(), up.took(); len(got)+len(sent) != 0 {
		t.Fatalf("unchanged files went up again: %v %v", sent, got)
	}

	write(t, filepath.Join(r.staging, "logo.png"), "L2")
	route.code = http.StatusBadRequest
	r.stageUp(t.Context())
	if got := up.took(); !slices.Equal(got, []string{"logo.png=L2"}) {
		t.Fatalf("after one change sent %v", got)
	}
	route.code = 0
	_ = route.proposed()
	r.stageUp(t.Context())
	if got := up.took(); len(got) != 0 {
		t.Fatalf("a refused proposal went up again unchanged: %v", got)
	}

	write(t, filepath.Join(r.staging, "logo.png"), "L3")
	up.fail = true
	r.stageUp(t.Context())
	if got := route.proposed(); len(got) != 0 {
		t.Fatalf("proposed what never reached the bucket: %v", got)
	}
	up.fail = false
	r.stageUp(t.Context())
	if got := route.proposed(); len(got) != 1 || !strings.HasPrefix(got[0], "logo.png ") || !strings.Contains(got[0], sum("L3")) {
		t.Fatalf("the failed upload was not tried again: %v", got)
	}
}

// A run with no worktree, or on a computer with no bucket, has no staging folder and sends nothing.
func TestOnlyARunInAWorktreeStages(t *testing.T) {
	t.Parallel()
	route, up := &stagedRoute{}, &bucketStage{}
	d := newRunner(t, &broker{http: route}, Config{Assets: func(string) string { return t.TempDir() }, Stage: up.stage})
	a := assigned("r1", "claude-code")
	a.Thread.Project = "prj_1"
	r := newRun(d, a)
	r.cwd = t.TempDir()
	if r.files = r.projectFiles(); r.files == nil || r.staging != "" {
		t.Fatalf("a run with no worktree: files %v, staging %q", r.files, r.staging)
	}
	r.stageUp(t.Context())
	if len(route.proposed())+len(up.took()) != 0 {
		t.Fatal("a run with no staging folder sent something")
	}
}
