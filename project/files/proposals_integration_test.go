//go:build integration

package files

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

// runner is a run of one thread on machine m1, reaching the files the way its daemon does.
type runner struct {
	w   *world
	run store.Run
	th  store.Thread
}

func (w *world) runner(thread string) *runner { return w.runnerIn("p1", thread) }

func (w *world) runnerIn(project, thread string) *runner {
	w.t.Helper()
	ctx := context.Background()
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved') ON CONFLICT DO NOTHING`)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ($1, $2, $3, 'g', 'working')`, thread, project, "Thread "+thread)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ($1, $2, 'm1', 'running', 'claude', 'm')`, "run_"+thread, thread)
	w.h.machine = "m1"
	run, err := w.q.GetRun(ctx, "run_"+thread)
	if err != nil {
		w.t.Fatal(err)
	}
	th, err := w.q.GetThread(ctx, thread)
	if err != nil {
		w.t.Fatal(err)
	}
	return &runner{w: w, run: run, th: th}
}

// send is the daemon's PUT (a body) or DELETE (none) of path, with query added; it answers the status and body.
func (r *runner) send(method, path, query string, body *string) (int, string) {
	var rd *strings.Reader
	if body != nil {
		rd = strings.NewReader(*body)
	} else {
		rd = strings.NewReader("")
	}
	req := httptest.NewRequest(method, "/v1/files/"+r.run.ID+"/raw?path="+url.QueryEscape(path)+query, rd)
	req.SetPathValue("run", r.run.ID)
	rec := httptest.NewRecorder()
	if method == http.MethodPut {
		r.w.s.RunPut(rec, req)
	} else {
		r.w.s.RunDelete(rec, req)
	}
	return rec.Code, rec.Body.String()
}

// put proposes body at path made from version base, and answers what the broker said.
func (r *runner) put(path string, base int, body string) map[string]any {
	r.w.t.Helper()
	code, out := r.send(http.MethodPut, path, "&base="+itoa(base), &body)
	if code != http.StatusOK {
		r.w.t.Fatalf("PUT %s: %d %s", path, code, out)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		r.w.t.Fatal(err)
	}
	return m
}

func (r *runner) del(path string, base int) {
	r.w.t.Helper()
	if code, out := r.send(http.MethodDelete, path, "&base="+itoa(base), nil); code != http.StatusNoContent {
		r.w.t.Fatalf("DELETE %s: %d %s", path, code, out)
	}
}

// sees is what the thread reads at path, and whether it has the file.
func (r *runner) sees(path string) (string, bool) {
	var buf bytes.Buffer
	if err := r.w.s.readFile(context.Background(), r.th.ProjectID, &r.th, path, &buf); err != nil {
		return "", false
	}
	return buf.String(), true
}

// lists is the thread's listing entry for path.
func (r *runner) lists(path string) (fileRef, bool) {
	r.w.t.Helper()
	refs, _, err := r.w.s.listFiles(context.Background(), r.th.ProjectID, &r.th)
	if err != nil {
		r.w.t.Fatal(err)
	}
	for _, f := range refs {
		if f.Path == path {
			return f, true
		}
	}
	return fileRef{}, false
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func (w *world) proposal(id string) store.FileProposal {
	w.t.Helper()
	fp, err := w.q.GetFileProposal(context.Background(), id)
	if err != nil {
		w.t.Fatalf("proposal %s: %v", id, err)
	}
	return fp
}

// single-writer: what a run changes is its thread's proposal; the project's files and every other thread keep the
// version they had until the coordinator accepts it.
func TestARunsChangeIsAProposalOnlyItsThreadSees(t *testing.T) {
	w := newWorld(t)
	a, b := w.runner("thr_a"), w.runner("thr_b")
	w.put("notes/plan.md", "A\n")
	got := a.put("notes/plan.md", 1, "B\n")
	if got["proposed"] != true || got["version"] != float64(0) || got["id"] == "" {
		t.Fatalf("answer %v", got)
	}
	if w.content("notes/plan.md") != "A\n" || w.row("notes/plan.md").Version != 1 {
		t.Fatal("a proposal changed the project's file")
	}
	if s, _ := a.sees("notes/plan.md"); s != "B\n" {
		t.Errorf("the thread reads %q, want its proposal", s)
	}
	if f, _ := a.lists("notes/plan.md"); f.Version != 1 || f.Sha256 != shaHex([]byte("B\n")) {
		t.Errorf("the thread lists %+v: its proposal at the version it was made from", f)
	}
	if s, _ := b.sees("notes/plan.md"); s != "A\n" {
		t.Errorf("another thread reads %q", s)
	}
	a.put("notes/new.md", 0, "N\n")
	if _, ok := b.lists("notes/new.md"); ok || w.has("notes/new.md") {
		t.Error("a proposed new file is listed outside its thread")
	}
	if f, ok := a.lists("notes/new.md"); !ok || f.Version != 0 {
		t.Errorf("the thread lists its new file as %+v (%v)", f, ok)
	}
	a.del("notes/plan.md", 1)
	if _, ok := a.sees("notes/plan.md"); ok {
		t.Error("the thread still reads a file it proposed to delete")
	}
	if _, ok := a.lists("notes/plan.md"); ok {
		t.Error("the thread still lists a file it proposed to delete")
	}
	fps, _ := w.q.FileProposals(context.Background(), "p1")
	if len(fps) != 2 {
		t.Fatalf("%d open proposals, want one a path", len(fps))
	}
	id := fps[0].ID
	a.del("notes/new.md", 0)
	if _, ok := a.lists("notes/new.md"); ok {
		t.Error("deleting its proposed new file left it listed")
	}
	back := a.put("notes/plan.md", 1, "A\n")
	if back["proposed"] != nil || back["version"] != float64(1) {
		t.Errorf("offering what the project has answered %v", back)
	}
	if fps, _ := w.q.FileProposals(context.Background(), "p1"); len(fps) != 0 {
		t.Errorf("%d proposals open after both were taken back", len(fps))
	}
	if st := w.proposal(id).Status; st != "withdrawn" {
		t.Errorf("a proposal taken back is %s", st)
	}
	if n := w.blobCount(); n != 1 {
		t.Errorf("%d blobs, want only the file's: withdrawn proposals keep no bytes", n)
	}
}

// A thread's later offer replaces its open proposal under an id of its own, so a decision on the first id never
// takes content the coordinator was not shown, and keeps the version the first was made from: its copy has shown
// the proposal since, never the version the project moved on to.
func TestAReplacedProposalKeepsTheVersionItWasMadeFrom(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	first := a.put("plan.md", 1, "B\n")["id"].(string)
	w.put("plan.md", "C\n")
	again := a.put("plan.md", 2, "D\n")["id"].(string)
	if again == first {
		t.Fatalf("the second offer took over %s", first)
	}
	if fp := w.proposal(first); fp.Status != "replaced" || fp.Note != "replaced by "+again || fp.Sha256 != shaHex([]byte("B\n")) {
		t.Errorf("the first proposal is %+v", fp)
	}
	if fp := w.proposal(again); fp.BaseVersion != 1 || fp.Sha256 != shaHex([]byte("D\n")) {
		t.Errorf("the second proposal is %+v", fp)
	}
	if same := a.put("plan.md", 2, "D\n"); same["id"] != again {
		t.Errorf("the same offer again answered %v", same)
	}
	if got := w.review("accept", "", first)[0]; got["status"] != "replaced" {
		t.Errorf("accepting the replaced id answered %v", got)
	}
	if body, _ := a.sees("plan.md"); body != "D\n" {
		t.Errorf("the thread sees %q", body)
	}
}

// base_sha256 is a worktree's file_propose: the content its branch started from names the version, or the file
// moved on since and the offer is refused before anything is kept.
func TestABaseByContentIsTheVersionOrARefusal(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	body := "B\n"
	code, out := a.send(http.MethodPut, "plan.md", "&base_sha256="+shaHex([]byte("A\n")), &body)
	if code != http.StatusOK || !strings.Contains(out, `"proposed":true`) {
		t.Fatalf("%d %s", code, out)
	}
	fps, _ := w.q.FileProposals(context.Background(), "p1")
	if len(fps) != 1 || fps[0].BaseVersion != 1 {
		t.Fatalf("proposals %+v", fps)
	}
	for _, c := range []struct{ path, sum string }{{"plan.md", shaHex([]byte("old\n"))}, {"plan.md", "none"}, {"other.md", shaHex([]byte("A\n"))}} {
		if code, out := a.send(http.MethodPut, c.path, "&base_sha256="+c.sum, &body); code != http.StatusConflict || !strings.Contains(out, "rebase") {
			t.Errorf("%s from %s: %d %s", c.path, c.sum, code, out)
		}
	}
	if code, _ := a.send(http.MethodPut, "new.md", "&base_sha256=none", &body); code != http.StatusOK {
		t.Errorf("a new file from a branch without it: %d", code)
	}
	if code, _ := a.send(http.MethodPut, "x.md", "&base=-1", &body); code != http.StatusBadRequest {
		t.Errorf("a run's write with no version check: %d", code)
	}
	if code, _ := a.send(http.MethodPut, ".trash/x.md", "&base=0", &body); code != http.StatusBadRequest {
		t.Errorf("a proposal into Recently Deleted: %d", code)
	}
}

func TestTheProjectHoldsAtMostSoManyProposals(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.exec(`INSERT INTO file_proposals (id, project_id, thread_id, path) SELECT 'fp_' || i, 'p1', 'thr_x', 'f' || i FROM generate_series(1, $1) i`, proposalsMax)
	body := "B\n"
	if code, out := a.send(http.MethodPut, "plan.md", "&base=0", &body); code != http.StatusRequestEntityTooLarge || !strings.Contains(out, "decided") {
		t.Errorf("%d %s", code, out)
	}
}

func TestTheCoordinatorSeesWhatWaitsAndEachRunWhatItMade(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, b := w.runner("thr_a"), w.runner("thr_b")
	w.put("plan.md", "A\n")
	w.put("old.md", "O\n")
	edit := a.put("plan.md", 1, "B\n")["id"].(string)
	a.del("old.md", 1)
	b.put("new.md", 0, "N\n")
	w.put("plan.md", "C\n")
	brief := w.s.ProposalsBrief(ctx, "p1")
	for _, want := range []string{"files_review", edit + ` from "Thread thr_a": edit plan.md (2 bytes, from version 1), stale: the file is at version 2 now`, "delete old.md (version 1)", `from "Thread thr_b": new new.md (2 bytes)`} {
		if !strings.Contains(brief, want) {
			t.Errorf("brief lacks %q:\n%s", want, brief)
		}
	}
	if got := w.s.RunProposals(ctx, "p1", a.run.ID); len(got) != 2 {
		t.Errorf("run a made %v", got)
	}
	if got := w.s.RunProposals(ctx, "p1", b.run.ID); len(got) != 1 {
		t.Errorf("run b made %v", got)
	}
	if w.s.ProposalsBrief(ctx, "p2") != "" {
		t.Error("a project with nothing waiting has a brief")
	}
}
