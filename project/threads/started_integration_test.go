//go:build integration

package threads_test

import (
	"strings"
	"testing"

	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// origins are the events of a thread's stream that say how it started.
func origins(w *world, thread string) []*pb.ThreadOrigin {
	var out []*pb.ThreadOrigin
	for _, ev := range w.events(eventlog.ThreadStream(thread)) {
		if o := ev.GetThreadOrigin(); o != nil {
			out = append(out, o)
		}
	}
	return out
}

func TestStartRecordsOnceWhoStartedTheThreadAndTheMessagesItIsFor(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	from := []*pb.StartedFrom{{Id: "ev_1", TsMs: 5, AuthorName: "Ada", Text: "Fix login\nIt fails on Safari", Files: []*pb.FileRef{{Path: "uploads/shot.png", Size: 3, Mime: "image/png"}}}}

	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Fix login", Goal: "Find why login fails", By: "coordinator", From: from})
	if err != nil {
		t.Fatal(err)
	}
	got := origins(w, th.Id)
	if len(got) != 1 {
		t.Fatalf("%d origin events, want one", len(got))
	}
	o := got[0]
	if o.By != "coordinator" || len(o.From) != 1 || o.From[0].Id != "ev_1" || o.From[0].Text != from[0].Text || o.From[0].AuthorName != "Ada" {
		t.Fatalf("origin = %v", o)
	}
	if f := o.From[0].Files; len(f) != 1 || f[0].Path != "uploads/shot.png" || f[0].Mime != "image/png" {
		t.Fatalf("files = %v, want the attachment as it was sent", f)
	}
	for _, ev := range w.events(eventlog.ChatStream("p1")) {
		if ev.GetThreadOrigin() != nil {
			t.Fatal("the origin went to the project chat: it belongs to the thread's own page")
		}
	}

	ra := l.assigned()
	if len(ra) != 1 {
		t.Fatalf("%d assignments, want one", len(ra))
	}
	if !strings.HasPrefix(ra[0].Prompt, "Find why login fails\n\n") {
		t.Fatalf("prompt = %q, want the brief first", ra[0].Prompt)
	}
	for _, want := range []string{"> Fix login\n> It fails on Safari", "Attached, in the project's files: uploads/shot.png"} {
		if !strings.Contains(ra[0].Prompt, want) {
			t.Errorf("prompt %q lacks the person's own %q", ra[0].Prompt, want)
		}
	}

	// A later state change rewrites the thread's record, never how it started.
	w.side.Hub.SetState(w.ctx, th.Id, "review_ready", "", "")
	if again := origins(w, th.Id); len(again) != 1 || again[0].By != "coordinator" {
		t.Fatalf("after a state change the origins are %v", again)
	}
}

func TestAThreadYouStartedGetsYourWordsOnceInItsPrompt(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	from := []*pb.StartedFrom{{Id: "ev_1", Text: "Tidy the docs"}}

	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Tidy the docs", Goal: "Tidy the docs", By: "you", From: from})
	if err != nil {
		t.Fatal(err)
	}
	if o := origins(w, th.Id); len(o) != 1 || o[0].By != "you" || len(o[0].From) != 1 {
		t.Fatalf("origins = %v", o)
	}
	if ra := l.assigned(); len(ra) != 1 || ra[0].Prompt != "Tidy the docs" {
		t.Fatalf("assigned = %v, want the goal alone: it is already the person's words", ra)
	}
}

func TestAThreadNobodyNamedAsStarterStillHasAnOriginThatQuotesNobody(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")

	child, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Part two", Goal: "Do part two"})
	if err != nil {
		t.Fatal(err)
	}
	if o := origins(w, child.Id); len(o) != 1 || o[0].By != "" || len(o[0].From) != 0 {
		t.Fatalf("a thread nobody named as starter has origins %v", o)
	}
}
