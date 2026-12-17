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
