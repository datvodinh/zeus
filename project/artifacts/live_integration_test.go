//go:build integration

package artifacts

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// setRows is a run's change to a page's rows, as the daemon's artifact_rows sends it.
func (w *world) setRows(run string, body map[string]any) *httptest.ResponseRecorder {
	w.t.Helper()
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPost, "/v1/artifacts/"+run+"/rows", bytes.NewReader(b))
	r.SetPathValue("run", run)
	rec := httptest.NewRecorder()
	w.s.RunRowsSet(rec, r)
	return rec
}

// record is the last record of name the apps were told of on the project's chat.
func (w *world) record(name string) *pb.Artifact {
	w.h.mu.Lock()
	defer w.h.mu.Unlock()
	var last *pb.Artifact
	for _, e := range w.h.emits {
		if e.stream == "chat:p1" && e.ev.Id == "art:"+name {
			last = e.ev.GetArtifactChanged().GetArtifact()
		}
	}
	return last
}

// T4.1: a page's rows are kept by key with who wrote them, every app hears the record again at the same version with
// when they changed, a key, value or count past its limit is refused saying which, and from a run only the thread
// that made the page changes them.
func TestRowsAreKeptCheckedAndToldToEveryApp(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=html&title=Board", map[string]string{"index.html": "<p>b</p>"})

	row, err := w.s.PutRow(ctx, "Dat", "p1", "board", "ship", `{"done": true}`)
	if err != nil || row.By != "Dat" || row.ValueJson != `{"done": true}` || row.UpdatedMs == 0 {
		t.Fatalf("put = %v, %v", row, err)
	}
	if rec := w.record("board"); rec.GetVersion() != 1 || rec.GetRowsMs() == 0 {
		t.Fatalf("the apps were told %v", rec)
	}

	for name, put := range map[string][2]string{
		"no key":           {"", "1"},
		"a key of 201":     {strings.Repeat("k", 201), "1"},
		"a key of 2 lines": {"a\nb", "1"},
		"text, not JSON":   {"k", "ship it"},
		"9 KB of JSON":     {"k", `"` + strings.Repeat("x", 9<<10) + `"`},
	} {
		if _, err := w.s.PutRow(ctx, "Dat", "p1", "board", put[0], put[1]); err == nil {
			t.Errorf("%s was kept", name)
		}
	}
	w.exec(`INSERT INTO artifact_rows (project_id, name, key, value) SELECT 'p1', 'board', 'k' || i, '1' FROM generate_series(1, 999) i`)
	if _, err := w.s.PutRow(ctx, "Dat", "p1", "board", "one-more", "1"); err == nil || !strings.Contains(err.Error(), "at most 1000 rows") {
		t.Fatalf("the 1001st row: %v", err)
	}
	if _, err := w.s.PutRow(ctx, "Dat", "p1", "board", "ship", "false"); err != nil {
		t.Fatalf("a row in place of its own key at the limit: %v", err)
	}
	if err := w.s.DeleteRow(ctx, "p1", "board", "not-there"); err != nil {
		t.Fatalf("deleting a key that is not there: %v", err)
	}
	if err := w.s.DeleteRow(ctx, "p1", "nothing", "ship"); err == nil {
		t.Fatal("deleted from an artifact that is not there")
	}

	if rec := w.setRows("r2", map[string]any{"artifact": "board", "set": map[string]any{"ship": 1}}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "changed by the thread that made it") {
		t.Fatalf("another thread's change: %d %s", rec.Code, rec.Body)
	}
	rec := w.setRows("r1", map[string]any{"artifact": "board", "set": map[string]any{"ship": map[string]any{"done": false}}, "delete": []string{"k1"}})
	var out struct {
		Rows []struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
			By    string          `json:"by"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != http.StatusOK || err != nil || len(out.Rows) != 999 {
		t.Fatalf("the thread's change: %d %s", rec.Code, rec.Body)
	}
	rows, _ := w.s.Rows(ctx, "p1", "board")
	for _, r := range rows {
		if r.Key == "ship" && (r.By != "Plan Q4" || r.ValueJson != `{"done": false}`) {
			t.Fatalf("the thread's row is %v", r)
		}
	}
}

// T4.4: a schedule's later run publishes the next version of what an earlier run made, with no proposal, and takes
// it on, its rows too; a thread outside the schedule still only proposes.
func TestAScheduleLaterRunTakesItsArtifactOn(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('th_3', 'p1', 'Daily report', 'g', 'working')`)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r3', 'th_3', 'm1', 'running', 'claude-code', 'm')`)
	w.exec(`INSERT INTO schedules (id, project_id, body, state) VALUES ('s1', 'p1', '{}', 'active')`)
	w.exec(`INSERT INTO schedule_runs (id, schedule_id, for_at, state, thread_id) VALUES ('sr1', 's1', now() - interval '1 day', 'done', 'th_1'), ('sr2', 's1', now(), 'running', 'th_3')`)
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "monday"})

	out := w.published("r3", "kind=doc&artifact=q4-plan&base=1&note=tuesday", map[string]string{"index.md": "tuesday"})
	if out["status"] == "proposed" || out["version"] != float64(2) {
		t.Fatalf("the later run's publish answered %v", out)
	}
	if a, _ := w.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: "p1", Name: "q4-plan"}); a.ThreadID != "th_3" {
		t.Fatalf("the later run did not take it on: %+v", a)
	}
	if rec := w.setRows("r3", map[string]any{"artifact": "q4-plan", "set": map[string]any{"day": 2}}); rec.Code != http.StatusOK {
		t.Fatalf("the later run's rows: %d %s", rec.Code, rec.Body)
	}
	if out := w.published("r2", "kind=doc&artifact=q4-plan&base=2", map[string]string{"index.md": "x"}); out["status"] != "proposed" {
		t.Fatalf("a thread outside the schedule: %v", out)
	}
}

// T4.3: your edit of a file in the app is its next version over the one you edited, in your name: the other files
// come with it, the artifact stays its thread's, and the thread's page shows nothing; an edit of a version that is no
// longer live, one that changes nothing and one of media are refused.
func TestAnEditIsTheNextVersionInYourName(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "# Q4\n\nmonday\n", "a.png": "p"})
	before := len(w.h.emits)

	a, err := w.s.Edit(ctx, "Dat", &pb.ArtifactEdit{Project: "p1", Name: "q4-plan", Base: 1, Text: "# Q4\n\ntuesday\n"})
	if err != nil || a.GetVersion() != 2 || a.GetThread() != "th_1" || a.GetNote() != "Edited by Dat" {
		t.Fatalf("edit = %v, %v", a, err)
	}
	live := w.live()
	if live.ThreadID != "" || live.Actor != "Dat" {
		t.Fatalf("the version is %+v", live)
	}
	files, err := w.s.Files("p1", live)
	if err != nil || len(files) != 2 {
		t.Fatalf("its files: %v, %v", files, err)
	}
	for _, e := range w.h.emits[before:] {
		if strings.HasPrefix(e.stream, "thread:") {
			t.Fatalf("the thread's page was told %v", e.ev)
		}
	}
	if len(w.h.delivered) != 0 {
		t.Fatalf("the thread heard %v", w.h.delivered)
	}

	if _, err := w.s.Edit(ctx, "Dat", &pb.ArtifactEdit{Project: "p1", Name: "q4-plan", Base: 1, Text: "x"}); err == nil || !strings.Contains(err.Error(), "v2 of q4-plan came in while you edited v1") {
		t.Fatalf("an edit of v1: %v", err)
	}
	if _, err := w.s.Edit(ctx, "Dat", &pb.ArtifactEdit{Project: "p1", Name: "q4-plan", Base: 2, Text: "# Q4\n\ntuesday\n"}); err == nil {
		t.Fatal("an edit that changes nothing was kept")
	}
	w.published("r1", "kind=media&title=Shots", map[string]string{"shot.png": "p"})
	if _, err := w.s.Edit(ctx, "Dat", &pb.ArtifactEdit{Project: "p1", Name: "shots", Base: 1, Text: "x"}); err == nil {
		t.Fatal("a media artifact was edited")
	}
}
