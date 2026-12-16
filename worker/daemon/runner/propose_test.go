package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"example.com/app/project/assets"
	"example.com/app/shared/common/stategit"
)

type sent struct{ method, path, base, body string }

// proposals is the broker's files route as file_propose meets it: it notes each request and answers with code.
type proposals struct {
	mu   sync.Mutex
	got  []sent
	code int
	text string
}

func (p *proposals) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	p.mu.Lock()
	p.got = append(p.got, sent{r.Method, r.URL.Query().Get("path"), r.URL.Query().Get("base_sha256"), string(b)})
	code, text := p.code, p.text
	p.mu.Unlock()
	switch {
	case code != 0:
		http.Error(w, text, code)
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Query().Get("path"), "version": 0, "proposed": true, "id": "fp_1"})
	}
}

func (p *proposals) last(t *testing.T) sent {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.got) == 0 {
		t.Fatal("the broker got no request")
	}
	return p.got[len(p.got)-1]
}

func (p *proposals) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.got)
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// proposeWorld is a run in a worktree of a repository whose integration branch has notes/plan.md in its files.
func proposeWorld(t *testing.T) (*run, *proposals, string) {
	t.Helper()
	origin := gitRepo(t)
	write(t, filepath.Join(origin, ".zeus", "files", "notes", "plan.md"), "A\n")
	frame := assets.Ref{Object: "renders/frame.png", SHA256: sum("FRAME"), Size: 5, Type: "image/png"}
	write(t, filepath.Join(origin, ".zeus", "files", "renders", "frame.png"+assets.RefSuffix), string(frame.Render()))
	git(t, origin, "checkout", "-q", "-b", stategit.IntegrationBranch)
	git(t, origin, "add", ".")
	git(t, origin, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "plan")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.Command("git", "clone", "-q", origin, clone).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v %s", err, out)
	}
	git(t, clone, "checkout", "-q", "-b", "thread/th_1", "origin/"+stategit.IntegrationBranch)
	p := &proposals{}
	d := newRunner(t, &broker{http: p}, Config{})
	r := newRun(d, assigned("r1", "claude-code"))
	r.cwd = clone
	return r, p, clone
}

func propose(t *testing.T, r *run, args string) (map[string]any, string) {
	t.Helper()
	res := r.proposeFile(context.Background(), json.RawMessage(args))
	if res.Error != "" {
		return nil, res.Error
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		t.Fatalf("answer %q: %v", res.Text, err)
	}
	return out, ""
}

// single-writer: file_propose sends a worktree's file with the content its branch started from, so the broker can
// tell the version it was made from.
func TestFileProposeSendsTheFileAndWhatItWasMadeFrom(t *testing.T) {
	t.Parallel()
	r, p, clone := proposeWorld(t)
	write(t, filepath.Join(clone, ".zeus", "files", "notes", "plan.md"), "B\n")
	if out, err := propose(t, r, `{"path":"notes/plan.md"}`); err != "" || out["proposed"] != true || out["id"] != "fp_1" {
		t.Fatalf("answer %v, %s", out, err)
	}
	if got := p.last(t); got != (sent{http.MethodPut, "notes/plan.md", sum("A\n"), "B\n"}) {
		t.Errorf("sent %+v", got)
	}
	write(t, filepath.Join(clone, ".zeus", "files", "notes", "new.md"), "N\n")
	if _, err := propose(t, r, `{"path":"./notes/new.md"}`); err != "" {
		t.Fatal(err)
	}
	if got := p.last(t); got != (sent{http.MethodPut, "notes/new.md", "none", "N\n"}) {
		t.Errorf("a new file sent %+v", got)
	}
	write(t, filepath.Join(clone, "out", "report.md"), "R\n")
	if _, err := propose(t, r, `{"path":"reports/r.md","from":"out/report.md"}`); err != "" {
		t.Fatal(err)
	}
	if got := p.last(t); got != (sent{http.MethodPut, "reports/r.md", "none", "R\n"}) {
		t.Errorf("from another file sent %+v", got)
	}
	out, err := propose(t, r, `{"path":"notes/plan.md","delete":true}`)
	if err != "" || out["delete"] != true || out["proposed"] != true {
		t.Fatalf("delete answered %v, %s", out, err)
	}
	if got := p.last(t); got != (sent{http.MethodDelete, "notes/plan.md", sum("A\n"), ""}) {
		t.Errorf("delete sent %+v", got)
	}
}

// An asset is in the bucket and git keeps its reference file: proposing to remove it, or a new version of it, names
// the content the reference file had on the branch's base.
func TestFileProposeOfAnAssetIsMadeFromItsReference(t *testing.T) {
	t.Parallel()
	r, p, clone := proposeWorld(t)
	if _, err := propose(t, r, `{"path":"renders/frame.png","delete":true}`); err != "" {
		t.Fatal(err)
	}
	if got := p.last(t); got != (sent{http.MethodDelete, "renders/frame.png", sum("FRAME"), ""}) {
		t.Errorf("removing an asset sent %+v", got)
	}
	write(t, filepath.Join(clone, "out", "frame.png"), "FRAME 2")
	if _, err := propose(t, r, `{"path":"renders/frame.png","from":"out/frame.png"}`); err != "" {
		t.Fatal(err)
	}
	if got := p.last(t); got != (sent{http.MethodPut, "renders/frame.png", sum("FRAME"), "FRAME 2"}) {
		t.Errorf("a new version of an asset sent %+v", got)
	}
}

func TestFileProposeRefusesBeforeSendingAnything(t *testing.T) {
	t.Parallel()
	r, p, clone := proposeWorld(t)
	outside := filepath.Join(filepath.Dir(clone), "outside.md")
	write(t, outside, "not the worktree's\n")
	if err := os.Symlink(outside, filepath.Join(clone, "link.md")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(clone, ".zeus", "files", "keys.md"), "aws key AKIAIOSFODNN7EXAMPLE\n")
	for args, want := range map[string]string{
		`{"path":"../x.md"}`:                     "path is where",
		`{"path":""}`:                            "path is where",
		`{"path":"missing.md"}`:                  "no file at",
		`{"path":"x.md","from":"link.md"}`:       "a file of your worktree",
		`{"path":"x.md","from":"../outside.md"}`: "a file of your worktree",
		`{"path":"x.md","from":"out"}`:           "no file at",
		`{"path":"keys.md"}`:                     "secret",
	} {
		if _, err := propose(t, r, args); !strings.Contains(err, want) {
			t.Errorf("%s: error %q, want %q", args, err, want)
		}
	}
	if n := p.count(); n != 0 {
		t.Errorf("the broker got %d requests", n)
	}
	r.cwd = t.TempDir()
	if _, err := propose(t, r, `{"path":"a.md"}`); !strings.Contains(err, "worktree") {
		t.Errorf("outside a worktree: %q", err)
	}
}

func TestFileProposeSaysWhatTheBrokerAnswered(t *testing.T) {
	t.Parallel()
	r, p, clone := proposeWorld(t)
	write(t, filepath.Join(clone, ".zeus", "files", "notes", "plan.md"), "B\n")
	p.code, p.text = http.StatusConflict, "notes/plan.md changed in the project since your branch's base: fetch origin, rebase"
	if _, err := propose(t, r, `{"path":"notes/plan.md"}`); !strings.Contains(err, "rebase") {
		t.Errorf("a refusal: %q", err)
	}
	p.code = 0
	git(t, clone, "checkout", "-q", "--", ".zeus/files/notes/plan.md")
	r.d = newRunner(t, &broker{http: sameAsProject{}}, Config{})
	if out, err := propose(t, r, `{"path":"notes/plan.md"}`); err != "" || !strings.Contains(out["note"].(string), "nothing to propose") {
		t.Errorf("offering what the project has: %v, %s", out, err)
	}
}

// sameAsProject answers as the broker does for a file the project already has.
type sameAsProject struct{}

func (sameAsProject) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Query().Get("path"), "version": 1, "sha256": sum("A\n"), "conflict": false})
}
