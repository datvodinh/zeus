//go:build integration

package files

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// stage is the daemon's turn end for the picture its run left at path in its staging folder: the bytes go to the
// computer's staging folder in the bucket, then the proposal names them. It answers the status and body.
func (r *runner) stage(a *fakeAssets, path string, query url.Values) (int, string) {
	key := "w1/staging/m1/" + r.th.ProjectID + "/" + r.th.ID + "/" + shaHex([]byte(picture)) + "/" + path
	a.staged[key] = []byte(picture)
	q := url.Values{"path": {path}, "key": {key}, "sha256": {shaHex([]byte(picture))}, "size": {strconv.Itoa(len(picture))}}
	maps.Copy(q, query)
	req := httptest.NewRequest(http.MethodPost, "/v1/files/"+r.run.ID+"/staged?"+q.Encode(), nil)
	req.SetPathValue("run", r.run.ID)
	rec := httptest.NewRecorder()
	r.w.s.RunStaged(rec, req)
	return rec.Code, rec.Body.String()
}

// staged stages the picture at path and answers the proposal.
func (r *runner) staged(a *fakeAssets, path string) map[string]any {
	r.w.t.Helper()
	code, out := r.stage(a, path, nil)
	if code != http.StatusOK {
		r.w.t.Fatalf("staged %s: %d %s", path, code, out)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		r.w.t.Fatal(err)
	}
	return m
}

// reviewGit runs files_review on pg, the project with a repository.
func (w *world) reviewGit(action string, ids ...string) []map[string]any {
	w.t.Helper()
	out, err := w.s.Tool(context.Background(), "pg", "files_review", map[string]any{"action": action, "ids": strings.Join(ids, ", ")})
	if err != nil {
		w.t.Fatalf("files_review %s: %v", action, err)
	}
	return out["results"].([]map[string]any)
}

// single-writer (phase 3): a file a run staged is its thread's proposal and nothing more; once accepted it is
// copied into the project's folder in the bucket, with its row and reference file, and leaves staging.
func TestAStagedFileLandsOnlyOnceAccepted(t *testing.T) {
	w, a := assetWorld(t)
	r := w.runnerIn("pg", "thr_a")
	out := r.staged(a, "renders/frame.png")
	id, _ := out["id"].(string)
	if out["proposed"] != true || id == "" {
		t.Fatalf("staging answered %v", out)
	}
	if len(a.objs) != 0 || w.row2("renders/frame.png") != "" {
		t.Fatalf("a staged file was written before anyone accepted it: %v", a.objs)
	}
	if f, ok := r.lists("renders/frame.png"); !ok || f.Sha256 != shaHex([]byte(picture)) || f.By != "thread" {
		t.Fatalf("the thread does not see its proposal: %+v %v", f, ok)
	}
	if _, ok := r.sees("renders/frame.png"); ok {
		t.Fatal("a staged file reads as if it were in the project")
	}
	res := w.reviewGit("accept", id)
	if res[0]["status"] != "accepted" {
		t.Fatalf("accept answered %v", res[0])
	}
	if string(a.objs["pg/renders/frame.png"]) != picture || len(a.staged) != 0 {
		t.Fatalf("after accepting: objects %v, still staged %v", a.objs, a.staged)
	}
	if b := w.row2("renders/frame.png"); b != assetBlob+shaHex([]byte(picture)) {
		t.Fatalf("the row's blob is %q", b)
	}
	if ref, ok := w.ref("renders/frame.png"); !ok || ref.SHA256 != shaHex([]byte(picture)) {
		t.Fatalf("reference file %+v (%v)", ref, ok)
	}
	if got := w.read2("renders/frame.png"); got != picture {
		t.Fatalf("reads back %q", got)
	}
}

// A staged file whose bytes changed after it was proposed is stale: nothing is written.
func TestAStagedFileThatChangedIsStale(t *testing.T) {
	w, a := assetWorld(t)
	r := w.runnerIn("pg", "thr_a")
	id := r.staged(a, "renders/frame.png")["id"].(string)
	for k := range a.staged {
		a.staged[k] = []byte("other bytes")
	}
	res := w.reviewGit("accept", id)
	if res[0]["status"] != "stale" || !strings.Contains(res[0]["note"].(string), "staged file") {
		t.Fatalf("accepting changed bytes answered %v", res[0])
	}
	if len(a.objs) != 0 || w.row2("renders/frame.png") != "" {
		t.Fatalf("a stale staged file was written: %v", a.objs)
	}
}

// A proposal made from a version the project moved on from is stale too, even if its staged bytes are intact.
func TestAStagedFileOverAMovedFileIsStale(t *testing.T) {
	w, a := assetWorld(t)
	r := w.runnerIn("pg", "thr_a")
	id := r.staged(a, "renders/frame.png")["id"].(string)
	w.put2("renders/frame.png", picture+"v2")
	if res := w.reviewGit("accept", id); res[0]["status"] != "stale" {
		t.Fatalf("accepting over a moved file answered %v", res[0])
	}
	if string(a.objs["pg/renders/frame.png"]) != picture+"v2" {
		t.Fatal("the moved file was written over")
	}
}

// Rejecting a staged proposal, or staging what the project already has, leaves nothing in staging; the route takes
// only the key this run's computer staged for its own thread and path.
func TestAStagedProposalLeavesNothingStagedOnceDecided(t *testing.T) {
	w, a := assetWorld(t)
	r := w.runnerIn("pg", "thr_a")
	id := r.staged(a, "renders/frame.png")["id"].(string)
	if res := w.reviewGit("reject", id); res[0]["status"] != "rejected" {
		t.Fatalf("reject answered %v", res[0])
	}
	if len(a.staged) != 0 || len(a.objs) != 0 {
		t.Fatalf("after rejecting: staged %v, objects %v", a.staged, a.objs)
	}
	w.put2("logo.png", picture)
	if out := r.staged(a, "logo.png"); out["proposed"] == true || len(a.staged) != 0 {
		t.Fatalf("staging what the project has: %v, staged %v", out, a.staged)
	}
	sum := shaHex([]byte(picture))
	for name, q := range map[string]url.Values{
		"another computer's key": {"key": {"w1/staging/m2/pg/thr_a/" + sum + "/x.png"}},
		"another thread's key":   {"key": {"w1/staging/m1/pg/thr_b/" + sum + "/x.png"}},
		"another path's key":     {"key": {"w1/staging/m1/pg/thr_a/" + sum + "/y.png"}},
		"another file's key":     {"key": {"w1/staging/m1/pg/thr_a/" + shaHex([]byte("other")) + "/x.png"}},
		"no sha256":              {"sha256": {"abc"}},
		"a negative size":        {"size": {"-1"}},
	} {
		if code, out := r.stage(a, "x.png", q); code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, code, out)
		}
	}
	if code, out := r.stage(a, "z.png", url.Values{"base_sha256": {shaHex([]byte("not it"))}}); code != http.StatusConflict {
		t.Errorf("a base the project does not have: %d %s", code, out)
	}
}

// A project with no repository keeps no bucket folder: the route says so and proposes nothing.
func TestStagingNeedsARepository(t *testing.T) {
	w, a := assetWorld(t)
	r := w.runnerIn("p1", "thr_a")
	if code, out := r.stage(a, "frame.png", nil); code != http.StatusServiceUnavailable || !strings.Contains(out, "repository") {
		t.Fatalf("staging for a project with no repository: %d %s", code, out)
	}
}
