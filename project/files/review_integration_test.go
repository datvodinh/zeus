//go:build integration

package files

import (
	"context"
	"strings"
	"testing"
)

// review runs files_review on p1 and answers its results.
func (w *world) review(action, note string, ids ...string) []map[string]any {
	w.t.Helper()
	out, err := w.s.Tool(context.Background(), "p1", "files_review", map[string]any{"action": action, "note": note, "ids": strings.Join(ids, ", ")})
	if err != nil {
		w.t.Fatalf("files_review %s: %v", action, err)
	}
	return out["results"].([]map[string]any)
}

// single-writer: an accepted proposal lands on the version it was made from, and on no other.
func TestAcceptWritesOnlyOverTheVersionTheProposalWasMadeFrom(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	w.put("gone.md", "G\n")
	ok := a.put("plan.md", 1, "B\n")["id"].(string)
	made := a.put("new.md", 0, "N\n")["id"].(string)
	a.del("gone.md", 1)
	fps, _ := w.q.FileProposals(context.Background(), "p1")
	var del string
	for _, fp := range fps {
		if fp.Deleted {
			del = fp.ID
		}
	}
	res := w.review("accept", "", ok, made, del)
	for i, want := range []string{"accepted", "accepted", "accepted"} {
		if res[i]["status"] != want {
			t.Errorf("result %d: %v", i, res[i])
		}
	}
	if w.content("plan.md") != "B\n" || w.content("new.md") != "N\n" || w.has("gone.md") {
		t.Errorf("after accepting: plan %q, new %q, gone listed %v", w.content("plan.md"), w.content("new.md"), w.has("gone.md"))
	}
	if r := w.row("plan.md"); r.Version != 2 || r.Actor != "thread" || r.ThreadID != "thr_a" {
		t.Errorf("plan.md is %+v", r)
	}
	if again := w.review("accept", "", ok); again[0]["status"] != "accepted" {
		t.Errorf("a decided proposal decided again: %v", again[0])
	}
	if s, _ := a.sees("plan.md"); s != "B\n" {
		t.Errorf("the thread reads %q once its proposal is the file", s)
	}
}

func TestAProposalMadeFromAnOlderVersionIsStaleAndWritesNothing(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	w.put("gone.md", "G\n")
	edit := a.put("plan.md", 1, "B\n")["id"].(string)
	made := a.put("new.md", 0, "N\n")["id"].(string)
	a.del("gone.md", 1)
	w.put("plan.md", "C\n")
	w.put("new.md", "M\n")
	w.put("gone.md", "G2\n")
	fps, _ := w.q.FileProposals(context.Background(), "p1")
	del := ""
	for _, fp := range fps {
		if fp.Deleted {
			del = fp.ID
		}
	}
	res := w.review("accept", "", edit, made, del)
	for i, r := range res {
		if r["status"] != "stale" || !strings.Contains(r["note"].(string), "Nothing was written") {
			t.Errorf("result %d: %v", i, r)
		}
	}
	if res[0]["text"] != "B\n" || res[0]["current_version"] != int32(2) {
		t.Errorf("a stale edit answers %v: the proposed text and the version now", res[0])
	}
	if w.content("plan.md") != "C\n" || w.content("new.md") != "M\n" || w.content("gone.md") != "G2\n" {
		t.Error("a stale proposal wrote over a version it was not made from")
	}
	if st := w.proposal(edit).Status; st != "stale" {
		t.Errorf("proposal is %s", st)
	}
	if s, _ := a.sees("plan.md"); s != "C\n" {
		t.Errorf("the thread still reads %q once its proposal is closed", s)
	}
	w.put("x.md", "X\n")
	gone := a.put("x.md", 1, "Y\n")["id"].(string)
	if err := w.s.trashFile(context.Background(), "p1", "x.md", -1); err != nil {
		t.Fatal(err)
	}
	if r := w.review("accept", "", gone); r[0]["status"] != "stale" || !strings.Contains(r[0]["note"].(string), "is gone") {
		t.Errorf("an edit of a file deleted since: %v", r[0])
	}
}

// Versions start again at 1 when a file is made again: what a proposal was made from is the content, so one made
// from the deleted file is stale over the new one, and one already behind when offered never lands.
func TestAProposalOverAFileMadeAgainIsStale(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	edit := a.put("plan.md", 1, "B\n")["id"].(string)
	if err := w.s.trashFile(context.Background(), "p1", "plan.md", -1); err != nil {
		t.Fatal(err)
	}
	if w.put("plan.md", "C\n").Version != 1 {
		t.Fatal("a file made again does not start at version 1")
	}
	if r := w.review("accept", "", edit); r[0]["status"] != "stale" {
		t.Errorf("accepted over a file the thread never saw: %v", r[0])
	}
	w.put("plan.md", "D\n")
	behind := w.runner("thr_b").put("plan.md", 1, "E\n")["id"].(string)
	if fp := w.proposal(behind); fp.BaseSha256 != "" {
		t.Errorf("a proposal made from a version the project moved on from names its content %q", fp.BaseSha256)
	}
	if r := w.review("accept", "", behind); r[0]["status"] != "stale" || w.content("plan.md") != "D\n" {
		t.Errorf("a proposal behind when offered: %v", r[0])
	}
}

func TestRejectKeepsTheProjectsVersionAndTheNote(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "A\n")
	id := a.put("plan.md", 1, "B\n")["id"].(string)
	if r := w.review("reject", "Not what we decided", id); r[0]["status"] != "rejected" {
		t.Fatalf("reject: %v", r[0])
	}
	if fp := w.proposal(id); fp.Status != "rejected" || fp.Note != "Not what we decided" || !fp.DecidedAt.Valid {
		t.Errorf("proposal %+v", fp)
	}
	if w.content("plan.md") != "A\n" {
		t.Error("a rejected proposal changed the file")
	}
	if s, _ := a.sees("plan.md"); s != "A\n" {
		t.Errorf("the thread reads %q after its proposal was rejected", s)
	}
	if n := w.blobCount(); n != 1 {
		t.Errorf("%d blobs: a rejected proposal keeps no bytes", n)
	}
	if r := w.review("reject", "", "fp_nope"); r[0]["error"] != "no such proposal" {
		t.Errorf("an unknown id: %v", r[0])
	}
}

func TestShowIsWhatTheProposalChanges(t *testing.T) {
	w := newWorld(t)
	a := w.runner("thr_a")
	w.put("plan.md", "one\ntwo\nthree\n")
	edit := a.put("plan.md", 1, "one\nTWO\nthree\n")["id"].(string)
	made := a.put("new.md", 0, "hello\n")["id"].(string)
	pic := a.put("pic.png", 0, "\x89PNG\r\n\x1a\n\xff\x00")["id"].(string)
	res := w.review("show", "", edit, made, pic)
	if d, _ := res[0]["diff"].(string); !strings.Contains(d, "-two\n+TWO\n") || res[0]["current_version"] != int32(1) {
		t.Errorf("edit: %v", res[0])
	}
	if d, _ := res[1]["diff"].(string); !strings.Contains(d, "+hello\n") || res[1]["what"] != "new new.md (6 bytes)" {
		t.Errorf("new file: %v", res[1])
	}
	if res[2]["binary"] != true {
		t.Errorf("binary: %v", res[2])
	}
	if fp := w.proposal(edit); fp.Status != "proposed" {
		t.Errorf("show decided it: %s", fp.Status)
	}
	if _, err := w.s.Tool(context.Background(), "p1", "files_review", map[string]any{"action": "merge", "ids": edit}); err == nil {
		t.Error("an unknown action")
	}
	if _, err := w.s.Tool(context.Background(), "p1", "files_review", map[string]any{"action": "show"}); err == nil {
		t.Error("no ids")
	}
}

// In a project with a repository an accepted proposal is a write of the state writer, still only over its base.
func TestAcceptInAProjectWithARepositoryChecksTheVersionToo(t *testing.T) {
	w := newWorld(t)
	w.exec(`INSERT INTO threads (id, project_id, title, goal, state) VALUES ('thr_g', 'pg', 'Git thread', 'g', 'working')`)
	w.exec(`INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'mac', 'code', 'k', 'approved') ON CONFLICT DO NOTHING`)
	w.exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('run_g', 'thr_g', 'm1', 'running', 'claude', 'm')`)
	ctx := context.Background()
	run, _ := w.q.GetRun(ctx, "run_g")
	th, _ := w.q.GetThread(ctx, "thr_g")
	w.put2("plan.md", "A\n")
	one, err := w.s.propose(ctx, run, th, "plan.md", 1, strings.NewReader("B\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	w.put2("plan.md", "C\n")
	two, err := w.s.propose(ctx, run, th, "other.md", 0, strings.NewReader("O\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	out, err := w.s.Tool(ctx, "pg", "files_review", map[string]any{"action": "accept", "ids": one["id"].(string) + " " + two["id"].(string)})
	if err != nil {
		t.Fatal(err)
	}
	res := out["results"].([]map[string]any)
	if res[0]["status"] != "stale" || res[1]["status"] != "accepted" {
		t.Fatalf("results %v", res)
	}
	if got, _ := w.git.file("plan.md"); got != "C\n" {
		t.Errorf("the branch has %q: a stale proposal reached git", got)
	}
	if got, ok := w.git.file("other.md"); !ok || got != "O\n" {
		t.Errorf("the accepted file is not on the branch: %q", got)
	}
}
