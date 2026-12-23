package workplace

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
	"example.com/app/worker/daemon/link/linktest"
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

// proposeWorld is an agent in a worktree of a repository whose integration branch has notes/plan.md in its files.
func proposeWorld(t *testing.T) (*Place, *proposals, string) {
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
	route := &proposals{}
	d := newPlaces(t, &linktest.Broker{HTTP: route}, Config{})
	p := d.Open(assigned("r1", "claude-code"), Stream{})
	p.cwd = clone
	return p, route, clone
}

func propose(t *testing.T, p *Place, args string) (map[string]any, string) {
	t.Helper()
	res := p.proposeFile(context.Background(), json.RawMessage(args))
	if res.Error != "" {
		return nil, res.Error
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		t.Fatalf("answer %q: %v", res.Text, err)
	}
	return out, ""
}

// An asset is in the bucket and git keeps its reference file: proposing to remove it, or a new version of it, names
// the content the reference file had on the branch's base.
func TestFileProposeOfAnAssetIsMadeFromItsReference(t *testing.T) {
	t.Parallel()
	p, route, clone := proposeWorld(t)
	if _, err := propose(t, p, `{"path":"renders/frame.png","delete":true}`); err != "" {
		t.Fatal(err)
	}
	if got := route.last(t); got != (sent{http.MethodDelete, "renders/frame.png", sum("FRAME"), ""}) {
		t.Errorf("removing an asset sent %+v", got)
	}
	write(t, filepath.Join(clone, "out", "frame.png"), "FRAME 2")
	if _, err := propose(t, p, `{"path":"renders/frame.png","from":"out/frame.png"}`); err != "" {
		t.Fatal(err)
	}
	if got := route.last(t); got != (sent{http.MethodPut, "renders/frame.png", sum("FRAME"), "FRAME 2"}) {
		t.Errorf("a new version of an asset sent %+v", got)
	}
}

func TestFileProposeRefusesBeforeSendingAnything(t *testing.T) {
	t.Parallel()
	p, route, clone := proposeWorld(t)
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
		if _, err := propose(t, p, args); !strings.Contains(err, want) {
			t.Errorf("%s: error %q, want %q", args, err, want)
		}
	}
	if n := route.count(); n != 0 {
		t.Errorf("the broker got %d requests", n)
	}
	p.cwd = t.TempDir()
	if _, err := propose(t, p, `{"path":"a.md"}`); !strings.Contains(err, "worktree") {
		t.Errorf("outside a worktree: %q", err)
	}
}

func TestFileProposeSaysWhatTheBrokerAnswered(t *testing.T) {
	t.Parallel()
	p, route, clone := proposeWorld(t)
	write(t, filepath.Join(clone, ".zeus", "files", "notes", "plan.md"), "B\n")
	route.code, route.text = http.StatusConflict, "notes/plan.md changed in the project since your branch's base: fetch origin, rebase"
	if _, err := propose(t, p, `{"path":"notes/plan.md"}`); !strings.Contains(err, "rebase") {
		t.Errorf("a refusal: %q", err)
	}
	route.code = 0
	git(t, clone, "checkout", "-q", "--", ".zeus/files/notes/plan.md")
	p.d = newPlaces(t, &linktest.Broker{HTTP: sameAsProject{}}, Config{})
	if out, err := propose(t, p, `{"path":"notes/plan.md"}`); err != "" || !strings.Contains(out["note"].(string), "nothing to propose") {
		t.Errorf("offering what the project has: %v, %s", out, err)
	}
}

// sameAsProject answers as the broker does for a file the project already has.
type sameAsProject struct{}

func (sameAsProject) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Query().Get("path"), "version": 1, "sha256": sum("A\n"), "conflict": false})
}
