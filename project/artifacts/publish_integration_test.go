//go:build integration

package artifacts

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const dir = ".zeus/artifacts/q4-plan/"

// T1.1: a thread publishes a doc, then its next version on the live one: every version kept, the apps told in the
// project's chat and the thread, the source in git with only what changed.
func TestAThreadPublishesADocThenItsNextVersion(t *testing.T) {
	w := newWorld(t)
	out := w.published("r1", "kind=doc&title=Q4+plan&folder=artifacts/q4-plan&note=first", map[string]string{
		"index.md": "# Q4 plan\n\nShip it.", "chart.svg": "<svg/>",
	})
	if out["artifact"] != "q4-plan" || out["version"] != float64(1) || out["kind"] != "doc" || out["files"] != float64(2) {
		t.Fatalf("answered %v", out)
	}
	if got := w.git.take(); !slices.Equal(got, []string{"+" + dir + "artifact.yaml", "+" + dir + "chart.svg", "+" + dir + "index.md"}) {
		t.Fatalf("git = %v", got)
	}
	if m := string(w.git.files[dir+"artifact.yaml"]); !strings.Contains(m, "version: 1\n") || !strings.Contains(m, "thread: th_1\n") {
		t.Fatalf("manifest = %q", m)
	}

	out = w.published("r1", "kind=doc&artifact=q4-plan&base=1&note=tighter", map[string]string{"index.md": "# Q4 plan\n\nShip it now."})
	if out["version"] != float64(2) || out["title"] != "Q4 plan" {
		t.Fatalf("the next version answered %v", out)
	}
	if got := w.git.take(); !slices.Equal(got, []string{"+" + dir + "artifact.yaml", "+" + dir + "index.md", "-" + dir + "chart.svg"}) {
		t.Fatalf("git for v2 = %v, want the manifest, the changed page and the file it no longer has", got)
	}
	live := w.live()
	if live.Version != 2 || live.Note != "tighter" || live.ThreadID != "th_1" || live.RunID != "r1" || live.Actor != "m1" || live.Excerpt != "# Q4 plan\n\nShip it now." {
		t.Fatalf("live = %+v", live)
	}
	first, err := w.s.Version(context.Background(), "p1", "q4-plan", 1)
	if err != nil {
		t.Fatal(err)
	}
	if files, err := w.s.Files("p1", first); err != nil || len(files) != 2 {
		t.Fatalf("v1 kept %d files, %v", len(files), err)
	}

	var ids []string
	for _, e := range w.h.emits {
		a := e.ev.GetArtifactChanged().GetArtifact()
		if a == nil || a.Name != "q4-plan" || a.ThreadTitle != "Plan Q4" {
			t.Fatalf("emitted %v on %s", e.ev, e.stream)
		}
		ids = append(ids, e.stream+" "+e.ev.Id)
	}
	want := []string{"chat:p1 art:q4-plan", "thread:th_1 art:q4-plan@1", "chat:p1 art:q4-plan", "thread:th_1 art:q4-plan@2"}
	if !slices.Equal(ids, want) {
		t.Fatalf("emitted %v, want %v", ids, want)
	}
	if !slices.Equal(w.h.audits, []string{"m1 artifact.publish", "m1 artifact.publish"}) {
		t.Fatalf("audit = %v", w.h.audits)
	}
}

// T1.2: what the intake refuses, with the status the daemon turns into the agent's next step.
func TestTheIntakeRefusesWithWhatToDoNext(t *testing.T) {
	w := newWorld(t)
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "a"})
	w.published("r1", "kind=doc&artifact=q4-plan&base=1&note=tighter", map[string]string{"index.md": "b"})
	for _, c := range []struct {
		name, run, query string
		files            map[string]string
		code             int
		says             string
	}{
		{"a stale base", "r1", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "c"}, http.StatusConflict, "live is 2 (tighter), not 1"},
		{"another thread's artifact", "r2", "kind=doc&artifact=q4-plan&base=2", map[string]string{"index.md": "c"}, http.StatusForbidden, `"Plan Q4" (th_1)`},
		{"an artifact the project does not have", "r1", "kind=doc&artifact=nope&base=1", map[string]string{"index.md": "c"}, http.StatusNotFound, "no artifact nope"},
		{"a next version with no base", "r1", "kind=doc&artifact=q4-plan", map[string]string{"index.md": "c"}, http.StatusBadRequest, "base is the version"},
		{"a new artifact with no title", "r1", "kind=doc", map[string]string{"index.md": "c"}, http.StatusBadRequest, "needs a title"},
		{"a secret's value", "r1", "kind=doc&title=Keys", map[string]string{"index.md": "# Keys\n\nghp_" + strings.Repeat("a", 36)}, http.StatusUnprocessableEntity, "index.md line 3"},
		{"a run that is not there", "r9", "kind=doc&title=x", map[string]string{"index.md": "c"}, http.StatusNotFound, "no such live run"},
	} {
		rec := w.publish(c.run, c.query, c.files)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.says) {
			t.Errorf("%s: %d %q, want %d saying %q", c.name, rec.Code, rec.Body, c.code, c.says)
		}
	}
	if v := w.live(); v.Version != 2 {
		t.Fatalf("a refused publish moved the artifact to v%d", v.Version)
	}
	w.h.machine = "m2"
	if rec := w.publish("r1", "kind=doc&title=x", map[string]string{"index.md": "c"}); rec.Code != http.StatusNotFound {
		t.Fatalf("a run on another machine: %d %s", rec.Code, rec.Body)
	}
	w.exec(`UPDATE runs SET state = 'done' WHERE id = 'r1'`)
	w.h.machine = "m1"
	if rec := w.publish("r1", "kind=doc&title=x", map[string]string{"index.md": "c"}); rec.Code != http.StatusNotFound {
		t.Fatalf("a run that ended: %d %s", rec.Code, rec.Body)
	}
}

// An artifact takes at most 30 versions an hour.
func TestAnArtifactTakesAtMostThirtyVersionsAnHour(t *testing.T) {
	w := newWorld(t)
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "a"})
	w.exec(`INSERT INTO artifact_versions (project_id, name, version, kind, title, entry, files, size, actor)
		SELECT 'p1', 'q4-plan', n, 'doc', 'Q4 plan', 'index.md', '[]', 1, 'm1' FROM generate_series(2, 30) n`)
	w.exec(`UPDATE artifacts SET version = 30 WHERE name = 'q4-plan'`)
	rec := w.publish("r1", "kind=doc&artifact=q4-plan&base=30", map[string]string{"index.md": "b"})
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "30 versions in the last hour") {
		t.Fatalf("the 31st version: %d %s", rec.Code, rec.Body)
	}
}

// A new artifact takes the first free name; a project with no repository keeps its records only.
func TestANewArtifactTakesTheFirstFreeNameWithOrWithoutARepository(t *testing.T) {
	w := newWorld(t)
	w.git.noRepo = true
	for i, want := range []string{"q4-plan", "q4-plan-2", "q4-plan-3"} {
		run := []string{"r1", "r2", "r1"}[i]
		if out := w.published(run, "kind=html&title=Q4+plan", map[string]string{"index.html": "<p>hi</p>"}); out["artifact"] != want || out["version"] != float64(1) {
			t.Fatalf("publish %d answered %v, want %s", i, out, want)
		}
	}
	if len(w.git.files) != 0 {
		t.Fatalf("a project with no repository kept %v in git", w.git.files)
	}
	all, err := w.s.List(context.Background(), "p1")
	if err != nil || len(all) != 3 || all[0].Name != "q4-plan-3" || all[1].Thread != "th_2" || all[1].ThreadTitle != "Other work" {
		t.Fatalf("list = %v, %v", all, err)
	}
}
