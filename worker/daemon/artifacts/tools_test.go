package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"example.com/app/shared/common/artifact"
)

// project is the broker's side of the run's calls: what it got, and what it answers.
type project struct {
	mu     sync.Mutex
	got    []*http.Request
	files  []artifact.File
	status int
	body   string
	header map[string]string
}

func (p *project) serve(t *testing.T) Run {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.got = append(p.got, r)
		if r.Method == http.MethodPut {
			files, err := artifact.ReadTar(r.Body)
			if err != nil {
				t.Errorf("the publish is not a tar: %v", err)
			}
			p.files = files
		}
		for k, v := range p.header {
			w.Header().Set(k, v)
		}
		if p.status != 0 {
			http.Error(w, p.body, p.status)
			return
		}
		_, _ = w.Write([]byte(p.body))
	}))
	t.Cleanup(srv.Close)
	return Run{ID: "r1", Dir: t.TempDir(), Client: srv.Client(), Base: srv.URL + "/"}
}

func args(v map[string]any) json.RawMessage { b, _ := json.Marshal(v); return b }

func TestPublishSendsTheCheckedFolderAsTheNextVersion(t *testing.T) {
	t.Parallel()
	p := &project{body: `{"artifact":"q4-plan","version":3}`}
	r := p.serve(t)
	put(t, r.Dir, map[string]string{"artifacts/q4-plan/index.md": "# Q4", "artifacts/q4-plan/chart.svg": "<svg/>"})
	out, err := r.Publish(context.Background(), args(map[string]any{
		"path": "artifacts/q4-plan", "kind": "doc", "title": " Q4 plan ", "artifact": "q4-plan", "base": "v2", "note": "tighter",
	}))
	if err != nil || out != p.body {
		t.Fatalf("out %q, %v", out, err)
	}
	req := p.got[0]
	q := req.URL.Query()
	if req.Method != http.MethodPut || req.URL.Path != "/v1/artifacts/r1" || req.Header.Get("Content-Type") != "application/x-tar" {
		t.Fatalf("sent %s %s %v", req.Method, req.URL, req.Header)
	}
	if q.Get("kind") != "doc" || q.Get("title") != "Q4 plan" || q.Get("artifact") != "q4-plan" || q.Get("base") != "2" || q.Get("note") != "tighter" || q.Get("folder") != "artifacts/q4-plan" {
		t.Fatalf("query = %v", q)
	}
	if len(p.files) != 2 || p.files[0].Path != "chart.svg" || string(p.files[1].Data) != "# Q4" {
		t.Fatalf("files = %v", p.files)
	}
}

func TestPublishRefusesBeforeAnythingLeavesTheComputer(t *testing.T) {
	t.Parallel()
	p := &project{}
	r := p.serve(t)
	r.Known = [][]byte{[]byte("the-runs-own-token-value")}
	put(t, r.Dir, map[string]string{
		"keys/index.md": "# Keys\n\nghp_" + strings.Repeat("a", 36), "known/index.md": "line\nthe-runs-own-token-value",
		"page/page.html": "<p>", "ok/index.md": "# ok",
	})
	for _, c := range []struct {
		name string
		args map[string]any
		says string
	}{
		{"a key", map[string]any{"path": "keys", "kind": "doc", "title": "x"}, "index.md line 3"},
		{"a value the run was given", map[string]any{"path": "known", "kind": "doc", "title": "x"}, "index.md line 2 holds the value of a connection"},
		{"a page with no index.html", map[string]any{"path": "page", "kind": "html", "title": "x"}, "index.html"},
		{"an unknown kind", map[string]any{"path": "ok", "kind": "pdf", "title": "x"}, "kind is one of doc, html"},
		{"a next version with no base", map[string]any{"path": "ok", "kind": "doc", "artifact": "ok"}, "base is the version"},
		{"a base of zero", map[string]any{"path": "ok", "kind": "doc", "artifact": "ok", "base": 0}, "base is the version"},
	} {
		if _, err := r.Publish(context.Background(), args(c.args)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %q", c.name, err, c.says)
		}
	}
	if _, err := r.Publish(context.Background(), json.RawMessage(`{`)); err == nil {
		t.Error("arguments that are not JSON were taken")
	}
	if len(p.got) != 0 {
		t.Fatalf("%d refused publishes reached the project", len(p.got))
	}
}

func TestPublishGivesTheProjectsReasonForARefusal(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		status    int
		body, say string
	}{
		{http.StatusConflict, "stale_base: live is 4, not 2", "stale_base: live is 4, not 2"},
		{http.StatusNotFound, "404 page not found", "its daemon needs an update"},
	} {
		p := &project{status: c.status, body: c.body}
		r := p.serve(t)
		put(t, r.Dir, map[string]string{"a/index.md": "# A"})
		if _, err := r.Publish(context.Background(), args(map[string]any{"path": "a", "kind": "doc", "title": "A"})); err == nil || !strings.Contains(err.Error(), c.say) {
			t.Errorf("%d: %v, want %q", c.status, err, c.say)
		}
	}
}

func TestGetPutsAVersionInTheRunsFolderAndSaysHowToPublishTheNext(t *testing.T) {
	t.Parallel()
	var tarball bytes.Buffer
	if err := artifact.WriteTar(&tarball, []artifact.File{{Path: "index.md", Data: []byte("# v4")}, {Path: "data/rows.csv", Data: []byte("a,b")}}); err != nil {
		t.Fatal(err)
	}
	p := &project{body: tarball.String(), header: map[string]string{"X-Artifact": `{"artifact":"q4-plan","version":4,"kind":"doc","title":"Q4 plan","entry":"index.md"}`}}
	r := p.serve(t)
	put(t, r.Dir, map[string]string{"artifacts/q4-plan/stale.md": "old"})
	out, err := r.Get(context.Background(), args(map[string]any{"artifact": "q4-plan", "version": 4}))
	if err != nil {
		t.Fatal(err)
	}
	if q := p.got[0].URL; q.Path != "/v1/artifacts/r1/files" || q.Query().Get("artifact") != "q4-plan" || q.Query().Get("version") != "4" {
		t.Fatalf("asked %v", q)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(out), &res); err != nil || res["folder"] != "artifacts/q4-plan" || !strings.Contains(res["next"].(string), "base 4") {
		t.Fatalf("answered %s, %v", out, err)
	}
	if b, _ := os.ReadFile(filepath.Join(r.Dir, "artifacts", "q4-plan", "data", "rows.csv")); string(b) != "a,b" {
		t.Fatalf("rows.csv = %q", b)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, "artifacts", "q4-plan", "stale.md")); !os.IsNotExist(err) {
		t.Fatal("a file of the folder from before is still there")
	}
	for _, name := range []string{"", "../x", "Q4"} {
		if _, err := r.Get(context.Background(), args(map[string]any{"artifact": name})); err == nil {
			t.Errorf("got %q", name)
		}
	}
}

func TestListIsWhatTheProjectAnswers(t *testing.T) {
	t.Parallel()
	p := &project{body: `{"artifacts":[]}`}
	r := p.serve(t)
	if out, err := r.List(context.Background()); err != nil || out != p.body || p.got[0].URL.Path != "/v1/artifacts/r1" {
		t.Fatalf("%q, %v", out, err)
	}
}
