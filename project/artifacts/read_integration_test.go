//go:build integration

package artifacts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/shared/common/artifact"
)

// T1.3: a person's change to an artifact's folder, kept on the branch, is its next version, made by that person;
// a folder the project has no artifact for stays a file in git.
func TestAPersonsEditOnTheBranchIsTheNextVersion(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=doc&title=Q4+plan&folder=artifacts/q4-plan", map[string]string{"index.md": "# Q4", "chart.svg": "<svg/>"})
	w.git.take()

	if err := w.s.Import(ctx, "p1", dir+"index.md", []byte("# Q4, edited"), true, "ada"); err != nil {
		t.Fatal(err)
	}
	v := w.live()
	if v.Version != 2 || v.Actor != "ada" || v.Note != "Edited on the branch: index.md" || v.ThreadID != "th_1" || v.Excerpt != "# Q4, edited" {
		t.Fatalf("after the edit: %+v", v)
	}
	if err := w.s.Import(ctx, "p1", dir+"chart.svg", nil, false, "ada"); err != nil {
		t.Fatal(err)
	}
	if v := w.live(); v.Version != 3 || len(entries(v.Files)) != 1 {
		t.Fatalf("after the delete: v%d with %d files", v.Version, len(entries(v.Files)))
	}
	for _, p := range []string{dir + "artifact.yaml", dir + "chart.svg.ref.yaml", ".zeus/artifacts/someone-else/index.md", ".zeus/artifacts/Bad_Name/index.md"} {
		if err := w.s.Import(ctx, "p1", p, []byte("x"), true, "ada"); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	if v := w.live(); v.Version != 3 {
		t.Fatalf("a manifest or a reference made v%d", v.Version)
	}
	if all, _ := w.s.List(ctx, "p1"); len(all) != 1 {
		t.Fatalf("a folder no thread published became an artifact: %v", all)
	}
}

// T1.4: the apps read one file of a version: never a page on the app's origin, kept by the browser once named,
// in ranges for a video or a sound.
func TestRawServesOneFileOfAVersion(t *testing.T) {
	w := newWorld(t)
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "# v1", "chart.svg": "<svg/>"})
	w.published("r1", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "# v2", "chart.svg": "<svg/>"})

	rec := w.get("q4-plan", "", nil)
	h := rec.Header()
	if rec.Code != http.StatusOK || rec.Body.String() != "# v2" || h.Get("Content-Type") != "text/markdown; charset=utf-8" || h.Get("X-Artifact-Version") != "2" {
		t.Fatalf("live: %d %q %v", rec.Code, rec.Body, h)
	}
	if !strings.HasPrefix(h.Get("Content-Security-Policy"), "sandbox;") || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("live headers: %v", h)
	}
	rec = w.get("q4-plan", "version=1", nil)
	if rec.Body.String() != "# v1" || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("v1: %q %v", rec.Body, rec.Header())
	}
	etag := rec.Header().Get("ETag")
	if rec := w.get("q4-plan", "version=1", http.Header{"If-None-Match": {etag}}); rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("a version the browser has: %d %q", rec.Code, rec.Body)
	}
	if rec := w.get("q4-plan", "path=chart.svg", nil); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("chart: %d %v", rec.Code, rec.Header())
	}
	if rec := w.get("q4-plan", "path=chart.svg", http.Header{"Range": {"bytes=1-3"}}); rec.Code != http.StatusPartialContent || rec.Body.String() != "svg" {
		t.Fatalf("a range, which a video or a sound plays from: %d %q", rec.Code, rec.Body)
	}
	for q, code := range map[string]int{"path=nope.png": http.StatusNotFound, "version=7": http.StatusNotFound} {
		if rec := w.get("q4-plan", q, nil); rec.Code != code {
			t.Errorf("%s: %d, want %d", q, rec.Code, code)
		}
	}
	if rec := w.get("nope", "", nil); rec.Code != http.StatusNotFound {
		t.Errorf("an artifact the project does not have: %d", rec.Code)
	}
}

// T1.5: a run lists the project's artifacts, which are its own, and fetches a version's files to change them.
func TestARunListsAndFetchesTheProjectsArtifacts(t *testing.T) {
	w := newWorld(t)
	w.published("r1", "kind=doc&title=Q4+plan&note=first", map[string]string{"index.md": "# Q4", "data/rows.csv": "a,b"})

	list := func(run string) []map[string]any {
		r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/"+run, nil)
		r.SetPathValue("run", run)
		rec := httptest.NewRecorder()
		w.s.RunList(rec, r)
		var out struct{ Artifacts []map[string]any }
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.Artifacts) != 1 {
			t.Fatalf("%s lists %s, %v", run, rec.Body, err)
		}
		return out.Artifacts
	}
	if a := list("r1")[0]; a["artifact"] != "q4-plan" || a["yours"] != true || a["note"] != "first" || a["thread"] != "Plan Q4" {
		t.Fatalf("its own thread sees %v", a)
	}
	if a := list("r2")[0]; a["yours"] != false {
		t.Fatalf("another thread sees %v", a)
	}

	r := httptest.NewRequest(http.MethodGet, "/v1/artifacts/r2/files?artifact=q4-plan", nil)
	r.SetPathValue("run", "r2")
	rec := httptest.NewRecorder()
	w.s.RunGet(rec, r)
	var meta map[string]any
	if err := json.Unmarshal([]byte(rec.Header().Get("X-Artifact")), &meta); err != nil || meta["version"] != float64(1) || meta["entry"] != "index.md" {
		t.Fatalf("X-Artifact = %q, %v", rec.Header().Get("X-Artifact"), err)
	}
	files, err := artifact.ReadTar(rec.Body)
	if err != nil || len(files) != 2 || files[0].Path != "data/rows.csv" || string(files[1].Data) != "# Q4" {
		t.Fatalf("files = %v, %v", files, err)
	}
}
