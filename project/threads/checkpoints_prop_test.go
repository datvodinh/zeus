//go:build integration

package threads_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// ask has a computer ask for a run's checkpoint, or bring one that is promised bytes long.
func (w *world) ask(method string, run store.Run, meta, body string, promised int) *httptest.ResponseRecorder {
	w.ctl.mu.Lock()
	w.ctl.cert = run.MachineID.String
	w.ctl.mu.Unlock()
	req, rec := httptest.NewRequest(method, "/v1/checkpoints/"+run.ID, strings.NewReader(body)), httptest.NewRecorder()
	req.SetPathValue("run", run.ID)
	req.Header.Set("X-Checkpoint-Meta", base64.StdEncoding.EncodeToString([]byte(meta)))
	if req.ContentLength = int64(promised); method == http.MethodPut {
		w.side.Checkpoints.Put(rec, req)
	} else {
		w.side.Checkpoints.Get(rec, req)
	}
	return rec
}

// Bug: work that a computer saved late, when its thread had gone on elsewhere, was what the thread went on with next.
// Property: in whatever order work arrives, and also when a part of it does not get through, a thread goes on with what
// its last run did after the last line of the journal, and whoever fetches that knows how much it is.
func TestAThreadGoesOnWithItsNewestWork(t *testing.T) {
	w := newWorld(t)
	w.project()
	for _, id := range []string{"m1", "m2", "m3"} {
		w.machine(id, computers.Facts{})
	}
	threads := 0
	rapid.Check(t, func(rt *rapid.T) {
		threads++
		th, err := w.q.CreateThread(w.ctx, store.CreateThreadParams{ID: fmt.Sprintf("t%d", threads), ProjectID: "p1", Title: "T", Goal: "G", State: "working", Needs: []byte("{}")})
		if err != nil {
			rt.Fatal(err)
		}
		run := func(id, machine, state string) store.Run {
			r, err := w.q.CreateRun(w.ctx, store.CreateRunParams{ID: th.ID + "." + id, ThreadID: th.ID, MachineID: pgval.PText(machine), State: state, Harness: "codex"})
			if err != nil {
				rt.Fatal(err)
			}
			return r
		}
		runs := []store.Run{run("a", "m1", "finished"), run("b", "m2", "finished"), run("c", "m1", "finished")}
		next := run("d", "m3", "running")
		var newest struct{ run, line, work int }
		seen := 0 // the work whose changes the apps show
		for work := 1; work <= rapid.IntRange(1, 6).Draw(rt, "saves"); work++ {
			from, line := rapid.IntRange(0, len(runs)-1).Draw(rt, "run"), rapid.IntRange(0, 3).Draw(rt, "line")
			midway, body := rapid.Bool().Draw(rt, "midway"), "work "+strconv.Itoa(work)
			meta := fmt.Sprintf(`{"kind":"git","changed_files":%d,"midway":%v}`, work, midway)
			if line > 0 {
				meta = fmt.Sprintf(`{"kind":"git","line":%d,"changed_files":%d,"midway":%v}`, line, work, midway)
			}
			if rapid.IntRange(0, 3).Draw(rt, "breaks off") == 0 {
				if got := w.ask(http.MethodPut, runs[from], meta, body, len(body)+1); got.Code != http.StatusInternalServerError {
					rt.Fatalf("a part of it was taken for all: %d %s", got.Code, got.Body)
				}
				continue
			}
			if got := w.ask(http.MethodPut, runs[from], meta, body, len(body)); got.Code != http.StatusOK {
				rt.Fatalf("it is not kept: %d %s", got.Code, got.Body)
			}
			if newest.work == 0 || from > newest.run || from == newest.run && line >= newest.line {
				if newest.run, newest.line, newest.work = from, line, work; !midway {
					seen = work
				}
			}
		}
		if newest.work == 0 {
			if ck, err := w.side.Checkpoints.For(w.ctx, th, next); err != nil || ck != nil || w.ask(http.MethodGet, next, "", "", 0).Code != http.StatusNotFound {
				rt.Fatalf("there is no work, and it goes on with %v, %v", ck, err)
			}
			return
		}
		want := "work " + strconv.Itoa(newest.work)
		got := w.ask(http.MethodGet, next, "", "", 0)
		if got.Code != http.StatusOK || got.Body.String() != want || got.Header().Get("Content-Length") != strconv.Itoa(len(want)) {
			rt.Fatalf("it goes on with %q (%d, %s bytes), and the newest is %q", got.Body, got.Code, got.Header().Get("Content-Length"), want)
		}
		var meta struct{ Line int }
		if ck, err := w.side.Checkpoints.For(w.ctx, th, next); err != nil || json.Unmarshal([]byte(ck.GetMetaJson()), &meta) != nil || meta.Line != newest.line {
			rt.Fatalf("it is told of %v, %v, and the newest is of line %d", ck, err, newest.line)
		}
		shown := &pb.Changes{}
		if err := json.Unmarshal(w.thread(th.ID).Changes, shown); err != nil || int(shown.Files) != seen {
			rt.Fatalf("the apps show the changes %v, and those of the newest turn that is over are %d", shown, seen)
		}
	})
}

// goes is the run of a thread of its own.
func (w *world) goes(thread, run, machine string) store.Run {
	w.t.Helper()
	_, err := w.q.CreateThread(w.ctx, store.CreateThreadParams{ID: thread, ProjectID: "p1", Title: "T", Goal: "G", State: "working", Needs: []byte("{}")})
	if err != nil {
		w.t.Fatal(err)
	}
	r, err := w.q.CreateRun(w.ctx, store.CreateRunParams{ID: run, ThreadID: thread, MachineID: pgval.PText(machine), State: "running", Harness: "codex"})
	if err != nil {
		w.t.Fatal(err)
	}
	return r
}

// Work that is too big is pushed as a branch, and its thread says so, once its turn is over.
func TestWorkMidwayInATurnIsNeverPushed(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.machine("m1", computers.Facts{})
	_, l := w.connect("m1")
	run := w.goes("t1", "r1", "m1")
	w.side.Checkpoints.SetLimits(3, 0)
	for _, midway := range []bool{true, false} {
		if got := w.ask(http.MethodPut, run, fmt.Sprintf(`{"kind":"git","midway":%v}`, midway), "work", 4); got.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("midway %v: %d", midway, got.Code)
		}
		pushes := 0
		for _, ev := range l.events() {
			if ev.GetRunPushBranch() != nil {
				pushes++
			}
		}
		if said := len(w.events("thread:t1")) > 0; said == midway || (pushes > 0) == midway {
			t.Errorf("midway %v: the thread says so %v, %d branches are pushed", midway, said, pushes)
		}
	}
}

func TestACheckpointThatIsGoneIsNotFound(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.machine("m1", computers.Facts{})
	run := w.goes("t1", "r1", "m1")
	for _, meta := range []string{`{"kind":"git","line":-1}`, `{"kind":"git","line":1.5}`, `{"kind":"git","line":"1"}`, `{"kind":"all"}`, `{`} {
		if got := w.ask(http.MethodPut, run, meta, "work", 4); got.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", meta, got.Code)
		}
	}
	if got := w.ask(http.MethodPut, run, `{"kind":"git"}`, "work", 4); got.Code != http.StatusOK {
		t.Fatalf("it is not kept: %d %s", got.Code, got.Body)
	}
	names, err := w.blobs.Names("")
	if err != nil || len(names) != 1 {
		t.Fatalf("kept: %v, %v", names, err)
	}
	if err := w.blobs.Delete(names[0]); err != nil {
		t.Fatal(err)
	}
	if got := w.ask(http.MethodGet, run, "", "", 0); got.Code != http.StatusNotFound || got.Header().Get("Content-Length") != "" {
		t.Errorf("its archive is gone, and the computer is told %d with %q bytes", got.Code, got.Header().Get("Content-Length"))
	}
}
