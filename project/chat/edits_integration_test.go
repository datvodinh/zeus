//go:build integration

package chat_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"example.com/app/project/side/sidetest"
	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// desk is project p1 with two connected computers, enough room for four threads at work.
type desk struct {
	*sidetest.World
	links []*sidetest.Link
	// said has what an agent was sent until now, by its run and the item's id.
	said map[string]bool
}

func newDesk(t *testing.T) *desk {
	t.Helper()
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	d := &desk{World: w, said: map[string]bool{}}
	for _, id := range []string{"m1", "m2"} {
		_, l := w.Worker(t, id, id)
		d.links = append(d.links, l)
	}
	return d
}

// atWork has the computer of every run assigned so far and not ended say it started, so a message to its thread goes down the
// link at once, and forgets what was pushed until now.
func (d *desk) atWork(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	for i, l := range d.links {
		for _, ev := range l.Pushed() {
			d.news(ev)
			ra := ev.GetRunAssigned()
			if ra == nil {
				continue
			}
			if r, err := d.Q.GetRun(ctx, ra.Run.Id); err != nil || r.State != "starting" {
				continue
			}
			if err := d.Side.Hub.RunAccepted(ctx, d.Online.Get([]string{"m1", "m2"}[i]), &pb.RunAccept{Run: ra.Run.Id}); err != nil {
				t.Fatalf("accept %s: %v", ra.Run.Id, err)
			}
		}
	}
}

// news is what an event says to an agent that none before it did: whatever waits for one is sent again with each.
func (d *desk) news(ev *pb.Event) (texts []string) {
	in := ev.GetRunInput()
	for _, i := range in.GetItems() {
		if key := in.Run + " " + i.Id; i.From != "" && !d.said[key] {
			d.said[key], texts = true, append(texts, i.Text)
		}
	}
	return texts
}

// heard is what the computers were pushed since the last look: what was said to each thread's agent, and the threads a
// new run was started for.
func (d *desk) heard(t *testing.T) (texts map[string][]string, started []string) {
	t.Helper()
	texts = map[string][]string{}
	for _, l := range d.links {
		for _, ev := range l.Pushed() {
			if in := ev.GetRunInput(); in != nil {
				r, err := d.Q.GetRun(context.Background(), in.Run)
				if err != nil {
					t.Fatal(err)
				}
				texts[r.ThreadID] = append(texts[r.ThreadID], d.news(ev)...)
			}
			if ra := ev.GetRunAssigned(); ra != nil {
				started = append(started, ra.Thread.Id)
			}
		}
	}
	return texts, started
}

// startedFor starts a thread as the coordinator does for one of the person's chat messages.
func (d *desk) startedFor(t *testing.T, title, message string) *pb.Thread {
	t.Helper()
	m := message1(t, d.World, message)
	th, err := d.Side.Hub.Start(context.Background(), threads.StartArgs{
		Project: "p1", Title: title, Goal: "Do " + title, By: "coordinator",
		From: []*pb.StartedFrom{{Id: m.Id, TsMs: m.TsMs, AuthorName: m.GetChatMessage().GetAuthorName(), Text: m.GetChatMessage().GetText()}},
	})
	if err != nil {
		t.Fatalf("start %s: %v", title, err)
	}
	return th
}

func message1(t *testing.T, w *sidetest.World, id string) *pb.StreamEvent {
	t.Helper()
	m := message(t, w, id)
	if m == nil {
		t.Fatalf("no message %s in the chat", id)
	}
	return m
}

// copiesIn are the copies of a chat message a thread's page shows now.
func copiesIn(t *testing.T, w *sidetest.World, thread, message string) []*pb.UserMessage {
	t.Helper()
	var out []*pb.UserMessage
	for _, ev := range eventlog.Fold(w.Events(t, eventlog.ThreadStream(thread))) {
		if um := ev.GetUserMessage(); um.GetMarks().GetForwardedFrom() == message {
			out = append(out, um)
		}
	}
	return out
}

// originOf is how a thread started as its page shows it now.
func originOf(t *testing.T, w *sidetest.World, thread string) *pb.ThreadOrigin {
	t.Helper()
	for _, ev := range eventlog.Fold(w.Events(t, eventlog.ThreadStream(thread))) {
		if o := ev.GetThreadOrigin(); o != nil {
			return o
		}
	}
	t.Fatalf("thread %s says nothing of how it started", thread)
	return nil
}

func forward(t *testing.T, w *sidetest.World, message, thread string) {
	t.Helper()
	if _, err := w.Side.Messages.Forward(context.Background(), "Ada", &pb.MessageForward{Stream: "chat:p1", Message: message, Thread: thread}); err != nil {
		t.Fatalf("forward to %s: %v", thread, err)
	}
}

func lastWake(t *testing.T, w *sidetest.World) wakeRow {
	t.Helper()
	wakes := wakesOf(t, w, "p1")
	return wakes[len(wakes)-1]
}

// textOf is what the coordinator reads in a wake.
func textOf(t *testing.T, w wakeRow) string {
	t.Helper()
	var env struct{ Text string }
	if err := json.Unmarshal([]byte(w.Envelope), &env); err != nil {
		t.Fatalf("wake %s: %v", w.ID, err)
	}
	return env.Text
}

func link(th *pb.Thread) string { return "[" + th.Title + "](thread:" + th.Id + ")" }

func TestAnEditReachesTheThreadStartedForTheMessageAndEveryThreadItWasForwardedTo(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	ctx := context.Background()
	id := say(t, d.World, "make the page blue")
	started := d.startedFor(t, "Paint the page", id)
	first, second := thread(t, d.World, "p1", "Write the copy"), thread(t, d.World, "p1", "Check the build")
	other := thread(t, d.World, "p1", "Unrelated")
	d.atWork(t)
	forward(t, d.World, id, first.Id)
	forward(t, d.World, id, second.Id)
	d.heard(t)

	if err := d.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "make the page green"}); err != nil {
		t.Fatal(err)
	}

	texts, _ := d.heard(t)
	for _, th := range []*pb.Thread{started, first, second} {
		got := texts[th.Id]
		if len(got) != 1 || !strings.HasPrefix(got[0], "Correction: the person edited their message "+id) || !strings.HasSuffix(got[0], "\nmake the page green") {
			t.Errorf("%s's agent got %q, want the correction once", th.Title, got)
		}
		cs := copiesIn(t, d.World, th.Id, id)
		if len(cs) != 1 || cs[0].Text != "make the page green" || cs[0].Marks.EditedMs == 0 || cs[0].Marks.ForwardedFromTitle != "project chat" || cs[0].Author != "human" {
			t.Errorf("%s's page shows %v, want the new words once, marked edited", th.Title, cs)
		}
	}
	if got := texts[other.Id]; len(got) != 0 || len(copiesIn(t, d.World, other.Id, id)) != 0 {
		t.Errorf("a thread that never had the message got %q", got)
	}
	if o := originOf(t, d.World, started.Id); len(o.From) != 1 || o.From[0].Text != "make the page blue" {
		t.Errorf("how the thread started now reads %v, want the words as they were sent", o.From)
	}
	wake := lastWake(t, d.World)
	want := "The server already told the threads that had it: " + link(started) + ", " + link(first) + ", " + link(second) + "."
	if wake.Kind != "message.edited" || !strings.Contains(textOf(t, wake), want) || strings.Contains(wake.Envelope, "Not told") {
		t.Errorf("the coordinator's wake reads %s, want %q", wake.Envelope, want)
	}

	// A second edit rewrites the same copies and tells each thread once more.
	if err := d.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "make the page red"}); err != nil {
		t.Fatal(err)
	}
	texts, _ = d.heard(t)
	for _, th := range []*pb.Thread{started, first, second} {
		if cs := copiesIn(t, d.World, th.Id, id); len(cs) != 1 || cs[0].Text != "make the page red" || len(texts[th.Id]) != 1 {
			t.Errorf("after a second edit %s shows %v and its agent got %q", th.Title, cs, texts[th.Id])
		}
	}
}

func TestAnEditNeverStartsAFinishedOrPausedThreadAndTheCoordinatorIsToldWhich(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	ctx := context.Background()
	id := say(t, d.World, "ship on Friday")
	done := d.startedFor(t, "Plan the launch", id)
	paused := thread(t, d.World, "p1", "Write the post")
	d.atWork(t)
	forward(t, d.World, id, paused.Id)
	if _, err := d.Side.Hub.Resolve(ctx, done.Id); err != nil {
		t.Fatal(err)
	}
	if err := d.Side.Hub.Act(ctx, paused.Id, "pause"); err != nil {
		t.Fatal(err)
	}
	d.heard(t)

	if err := d.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "ship on Monday"}); err != nil {
		t.Fatal(err)
	}

	if texts, started := d.heard(t); len(texts) != 0 || len(started) != 0 {
		t.Fatalf("the edit reached agents %v and started runs for %v, want neither", texts, started)
	}
	for th, state := range map[*pb.Thread]string{done: "done", paused: "paused"} {
		if got, err := d.Q.GetThread(ctx, th.Id); err != nil || got.State != state {
			t.Errorf("%s is %s after the edit, want it left %s (%v)", th.Title, got.State, state, err)
		}
	}
	if cs := copiesIn(t, d.World, done.Id, id); len(cs) != 0 {
		t.Errorf("the resolved thread's page gained %v: nothing was told there", cs)
	}
	if cs := copiesIn(t, d.World, paused.Id, id); len(cs) != 1 || cs[0].Text != "ship on Monday" {
		t.Errorf("the paused thread's copy reads %v, want the message as it is now", cs)
	}
	wake := lastWake(t, d.World)
	want := "Not told, because they are finished or paused: " + link(done) + " (done), " + link(paused) + " (paused)."
	if !strings.Contains(textOf(t, wake), want) || strings.Contains(wake.Envelope, "already told") {
		t.Errorf("the coordinator's wake reads %s, want %q", wake.Envelope, want)
	}
}

func TestAnEditOfAMessageNoThreadHasSaysSo(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	id := say(t, d.World, "hello")
	thread(t, d.World, "p1", "Unrelated")
	if err := d.Side.Messages.Edit(context.Background(), "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "hello there"}); err != nil {
		t.Fatal(err)
	}
	if wake := lastWake(t, d.World); !strings.Contains(textOf(t, wake), "No thread had this message from the server.") {
		t.Errorf("the coordinator's wake reads %s", wake.Envelope)
	}
}

func TestADeleteReachesEveryThreadThatHadTheMessageAndTakesItsWordsOutOfThem(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	ctx := context.Background()
	id, kept := say(t, d.World, "the password is hunter2"), say(t, d.World, "use it for the staging login")
	started := d.startedFor(t, "Log in to staging", kept)
	if _, err := d.Side.Hub.Resolve(ctx, started.Id); err != nil {
		t.Fatal(err)
	}
	both := d.startedFor(t, "Rotate the password", id)
	first, second := thread(t, d.World, "p1", "Write the runbook"), thread(t, d.World, "p1", "Check the logs")
	d.atWork(t)
	forward(t, d.World, id, first.Id)
	forward(t, d.World, id, second.Id)
	d.heard(t)

	if err := d.Side.Messages.Delete(ctx, "Ada", &pb.MessageDelete{Stream: "chat:p1", Message: id}); err != nil {
		t.Fatal(err)
	}

	texts, _ := d.heard(t)
	for _, th := range []*pb.Thread{both, first, second} {
		if got := texts[th.Id]; len(got) != 1 || !strings.Contains(got[0], "deleted message "+id) || !strings.Contains(got[0], "Disregard it") {
			t.Errorf("%s's agent got %q, want to be told once to disregard it", th.Title, got)
		}
	}
	for _, th := range []*pb.Thread{first, second} {
		if cs := copiesIn(t, d.World, th.Id, id); len(cs) != 1 || cs[0].Text != "" || !cs[0].Marks.Deleted {
			t.Errorf("%s's copy is %v, want it deleted", th.Title, cs)
		}
	}
	if o := originOf(t, d.World, both.Id); len(o.From) != 0 || o.By != "coordinator" {
		t.Errorf("how the thread started still carries %v", o.From)
	}
	if o := originOf(t, d.World, started.Id); len(o.From) != 1 || o.From[0].Id != kept {
		t.Errorf("a thread started for another message lost its words: %v", o.From)
	}
	wake := lastWake(t, d.World)
	want := "The server already told the threads that had it: " + link(both) + ", " + link(first) + ", " + link(second) + "."
	if wake.Kind != "message.deleted" || !strings.Contains(textOf(t, wake), want) || strings.Contains(wake.Envelope, "hunter2") {
		t.Errorf("the coordinator's wake reads %s, want %q and never the deleted words", wake.Envelope, want)
	}
}

func TestAThreadStartedByForwardingAMessageGetsItsEdit(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	ctx := context.Background()
	id := say(t, d.World, "translate the page to French")
	thID, err := d.Side.Messages.Forward(ctx, "Ada", &pb.MessageForward{Stream: "chat:p1", Message: id, New: true})
	if err != nil {
		t.Fatal(err)
	}
	d.atWork(t)

	if err := d.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: id, Text: "translate the page to German"}); err != nil {
		t.Fatal(err)
	}

	texts, _ := d.heard(t)
	if got := texts[thID]; len(got) != 1 || !strings.HasSuffix(got[0], "\ntranslate the page to German") {
		t.Fatalf("the thread the forward started got %q, want the correction once", got)
	}
	if cs := copiesIn(t, d.World, thID, id); len(cs) != 1 || cs[0].Text != "translate the page to German" {
		t.Fatalf("its page shows %v, want the new words", cs)
	}
}

func TestAMessageForwardedTwiceToOneThreadIsOneCopyThere(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	id := say(t, d.World, "mind the deadline")
	th := thread(t, d.World, "p1", "Write the copy")
	d.atWork(t)
	forward(t, d.World, id, th.Id)
	forward(t, d.World, id, th.Id)
	if cs := copiesIn(t, d.World, th.Id, id); len(cs) != 1 || cs[0].Text != "mind the deadline" {
		t.Fatalf("the thread's page shows %v, want one copy", cs)
	}
	if texts, _ := d.heard(t); len(texts[th.Id]) != 2 {
		t.Fatalf("the agent got %q, want the message each time it was forwarded", texts[th.Id])
	}
	if f := message1(t, d.World, id).GetChatMessage().GetMarks().GetForwardedTo(); f.GetThread() != th.Id || f.GetMessage() == "" {
		t.Fatalf("the original is marked %v", f)
	}
}

func TestAnEditInsideAThreadReachesTheThreadItWasForwardedToAndNotTheCoordinator(t *testing.T) {
	t.Parallel()
	d := newDesk(t)
	ctx := context.Background()
	from, to := thread(t, d.World, "p1", "Design the logo"), thread(t, d.World, "p1", "Build the header")
	d.atWork(t)
	id, err := d.Side.Hub.Message(ctx, threads.Message{Thread: from.Id, Text: "logo goes top left", Trust: "human", Name: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	stream := eventlog.ThreadStream(from.Id)
	if _, err := d.Side.Messages.Forward(ctx, "Ada", &pb.MessageForward{Stream: stream, Message: id, Thread: to.Id}); err != nil {
		t.Fatal(err)
	}
	d.heard(t)
	wakes := len(wakesOf(t, d.World, "p1"))

	if err := d.Side.Messages.Edit(ctx, "Ada", &pb.MessageEdit{Stream: stream, Message: id, Text: "logo goes top right"}); err != nil {
		t.Fatal(err)
	}

	texts, _ := d.heard(t)
	for _, th := range []*pb.Thread{from, to} {
		if got := texts[th.Id]; len(got) != 1 || !strings.HasSuffix(got[0], "\nlogo goes top right") {
			t.Errorf("%s's agent got %q, want the correction once", th.Title, got)
		}
	}
	if cs := copiesIn(t, d.World, to.Id, id); len(cs) != 1 || cs[0].Text != "logo goes top right" || cs[0].Marks.ForwardedFromTitle != "Design the logo" {
		t.Errorf("the copy reads %v", cs)
	}
	if n := len(wakesOf(t, d.World, "p1")); n != wakes {
		t.Errorf("an edit inside a thread woke the coordinator %d times", n-wakes)
	}
}
