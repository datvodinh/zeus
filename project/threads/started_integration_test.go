//go:build integration

package threads_test

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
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

// chatSays writes one of the person's messages to p1's chat, or its next version under the same id.
func chatSays(w *world, id, text string, marks *pb.MessageMarks) string {
	w.t.Helper()
	ev, err := w.log.Append(w.ctx, eventlog.ChatStream("p1"), &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "human", AuthorName: "Ada", Text: text, Marks: marks,
	}}})
	if err != nil {
		w.t.Fatal(err)
	}
	return ev.Id
}

// waitingFor starts a thread for a chat message while no computer is there to take it: it waits, never run.
func waitingFor(w *world, by, goal, message, text string) *pb.Thread {
	w.t.Helper()
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Fix login", Goal: goal, By: by, From: []*pb.StartedFrom{{Id: message, AuthorName: "Ada", Text: text}}})
	if err != nil {
		w.t.Fatal(err)
	}
	if th.State != "paused" {
		w.t.Fatalf("the thread is %s with no computer, want it waiting", th.State)
	}
	return th
}

// firstPrompt connects a computer and is what the waiting thread's agent is started with.
func firstPrompt(w *world) string {
	w.t.Helper()
	_, l := w.computer("m1")
	w.side.Hub.ReplacePaused(w.ctx)
	ra := l.assigned()
	if len(ra) != 1 {
		w.t.Fatalf("%d assignments, want one", len(ra))
	}
	return ra[0].Prompt
}

func TestAThreadThatStartsAfterItsMessageWasEditedReadsTheNewWords(t *testing.T) {
	t.Run("the coordinator started it", func(t *testing.T) {
		w := newWorld(t)
		w.project()
		id := chatSays(w, "", "Fix login on Safari", nil)
		th := waitingFor(w, "coordinator", "Find why login fails on Safari", id, "Fix login on Safari")
		chatSays(w, id, "Fix login on Firefox", &pb.MessageMarks{EditedMs: 7})

		p := firstPrompt(w)
		if !strings.HasPrefix(p, "Find why login fails on Safari\n\n") || !strings.Contains(p, "\n> Fix login on Firefox\n") || strings.Contains(p, "> Fix login on Safari") {
			t.Fatalf("prompt = %q, want the brief, then the person's words as they read now", p)
		}
		if !strings.HasSuffix(p, "They edited these words after sending them: where the brief says otherwise, their words win.") {
			t.Fatalf("prompt = %q, want it to say whose words win", p)
		}
		if o := origins(w, th.Id); len(o) != 1 || o[0].From[0].Text != "Fix login on Safari" {
			t.Fatalf("origins = %v, want the words as they were sent, written once", o)
		}
	})

	t.Run("the person started it by forwarding the message", func(t *testing.T) {
		w := newWorld(t)
		w.project()
		id := chatSays(w, "", "Fix login on Safari", nil)
		waitingFor(w, "you", "Fix login on Safari", id, "Fix login on Safari")
		chatSays(w, id, "Fix login on Firefox", &pb.MessageMarks{EditedMs: 7})

		if p := firstPrompt(w); p != "Fix login on Safari\n\nThe person edited that message after sending it. It now reads:\n> Fix login on Firefox" {
			t.Fatalf("prompt = %q", p)
		}
	})

	t.Run("a forwarded message left as it was adds nothing to the goal", func(t *testing.T) {
		w := newWorld(t)
		w.project()
		id := chatSays(w, "", "Fix login on Safari", nil)
		waitingFor(w, "you", "Fix login on Safari", id, "Fix login on Safari")

		if p := firstPrompt(w); p != "Fix login on Safari" {
			t.Fatalf("prompt = %q, want the goal alone", p)
		}
	})

	t.Run("a deleted message is not quoted", func(t *testing.T) {
		w := newWorld(t)
		w.project()
		id := chatSays(w, "", "the password is hunter2", nil)
		waitingFor(w, "coordinator", "Rotate the password", id, "the password is hunter2")
		chatSays(w, id, "", &pb.MessageMarks{Deleted: true})

		if p := firstPrompt(w); p != "Rotate the password" {
			t.Fatalf("prompt = %q, want the brief alone", p)
		}
	})
}

func TestAMessageToAThreadThatNeverRanStartsItWithItsGoalAndTheMessage(t *testing.T) {
	w := newWorld(t)
	w.project()
	id := chatSays(w, "", "Fix login on Safari", nil)
	th := waitingFor(w, "coordinator", "Find why login fails", id, "Fix login on Safari")
	_, l := w.computer("m1")

	w.side.Hub.Deliver(w.ctx, th.Id, "Start with the cookie banner", "coordinator", false)

	ra := l.assigned()
	if len(ra) != 1 {
		t.Fatalf("%d assignments, want one", len(ra))
	}
	if want := "Find why login fails\n\nThe person's own words in the project chat, which this brief is for:\n> Fix login on Safari\n\nNew message: Start with the cookie banner"; ra[0].Prompt != want {
		t.Fatalf("prompt = %q, want %q", ra[0].Prompt, want)
	}
}

func TestStartedForFindsOnlyTheThreadsWhoseStartStillNamesTheMessage(t *testing.T) {
	w := newWorld(t)
	w.project()
	other, err := w.q.CreateProject(w.ctx, store.CreateProjectParams{ID: "p2", Name: "Two"})
	if err != nil {
		t.Fatal(err)
	}
	from := []*pb.StartedFrom{{Id: "ev_1", Text: "one"}, {Id: "ev_2", Text: "two"}}
	start := func(project, title string, from []*pb.StartedFrom) string {
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: project, Title: title, Goal: "Do it", By: "coordinator", From: from})
		if err != nil {
			t.Fatal(err)
		}
		return th.Id
	}
	both, second := start("p1", "Both", from), start("p1", "Second", from[1:])
	start("p1", "Neither", nil)
	start(other.ID, "Elsewhere", from)

	ids := func(message string) []string {
		var out []string
		for _, th := range w.side.Hub.StartedFor(w.ctx, "p1", message) {
			out = append(out, th.ID)
		}
		return out
	}
	if got := ids("ev_1"); !slices.Equal(got, []string{both}) {
		t.Fatalf("started for ev_1: %v, want %v", got, []string{both})
	}
	if got := ids("ev_2"); !slices.Equal(got, []string{both, second}) {
		t.Fatalf("started for ev_2: %v, want the oldest first %v", got, []string{both, second})
	}

	w.side.Hub.ForgetStartedFrom(w.ctx, both, "ev_2")
	w.side.Hub.ForgetStartedFrom(w.ctx, both, "ev_2")
	if got := ids("ev_2"); !slices.Equal(got, []string{second}) {
		t.Fatalf("after ev_2 was taken out of one thread's start: %v, want %v", got, []string{second})
	}
	if o := origins(w, both); len(o) != 2 || len(o[1].From) != 1 || o[1].From[0].Id != "ev_1" || o[1].By != "coordinator" {
		t.Fatalf("origins = %v, want one rewrite that keeps the other message and who started it", o)
	}
}
