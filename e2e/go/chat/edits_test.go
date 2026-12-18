package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordEdits = `{"rules":[
 {"match":["message.edited","already told the threads that had it","Not told, because they are finished or paused"],"steps":[{"mcp":"post_message","args":{"text":"Edit: one told, one left."}}]},
 {"match":["message.edited","already told the threads that had it","trim"],"steps":[{"mcp":"post_message","args":{"text":"Edit: the forward's thread told."}}]},
 {"match":["message.edited","already told the threads that had it"],"steps":[{"mcp":"post_message","args":{"text":"Edit: all told."}}]},
 {"match":["message.deleted","already told the threads that had it"],"steps":[{"mcp":"post_message","args":{"text":"Delete: told."}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerEdits = `{"rules":[
 {"match":["Correction: the person edited their message"],"steps":[{"text":"Noted the correction."}]},
 {"match":["Disregard it from now on"],"steps":[{"text":"Disregarded."}]},
 {"match":["start:"],"steps":[{"text":"Working on it."}]},
 {"match":["keep the trim white"],"steps":[{"text":"Will do."}]}
]}`

// originOf is how a thread started, as its page shows it now.
func originOf(app *stack.App, thread string) *pb.ThreadOrigin {
	var o *pb.ThreadOrigin
	for _, ev := range app.Events("thread:" + thread) {
		if ev.GetThreadOrigin() != nil {
			o = ev.GetThreadOrigin()
		}
	}
	return o
}

// copyIn is the copy of a chat message a thread's page shows now, or nil.
func copyIn(app *stack.App, thread, message string) *pb.UserMessage {
	var c *pb.UserMessage
	for _, ev := range app.Events("thread:" + thread) {
		if um := ev.GetUserMessage(); um.GetMarks().GetForwardedFrom() == message {
			c = um
		}
	}
	return c
}

// An edit or a delete of a chat message reaches every thread that got it: the one the coordinator started for it,
// the ones it was forwarded to and the one a forward started. A resolved thread is left resolved, and the
// coordinator reads which threads were told (contract section 19).
func TestAnEditReachesEveryThreadThatGotTheMessage(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Edits")
	chat := "chat:" + pr.Id
	b.StartCoordinator(coordEdits)
	m := b.Pair(app, stack.MachineOpts{Name: "builder", Role: "code", Scenario: workerEdits})
	edit := func(id, text string) {
		t.Helper()
		if _, err := app.Try(&pb.Request_MessageEdit{MessageEdit: &pb.MessageEdit{Stream: chat, Message: id, Text: text}}); err != nil {
			t.Fatal(err)
		}
	}
	says := func(text string) {
		t.Helper()
		app.Wait(chat, 30*time.Second, "the coordinator says "+text, func(ev *pb.StreamEvent) bool { return ev.GetChatMessage().GetText() == text })
	}
	told := func(text string, n int) {
		t.Helper()
		stack.Eventually(t, 30*time.Second, "the agents that were told \""+text+"\"", func() bool { return turnsWith(m, text) == n })
	}

	// The coordinator starts a thread for a message; the same message is forwarded to a second thread.
	painter := kit.StartThread(t, app, pr.Id, "start: paint the wall blue")
	kit.WaitIdle(t, app, pr.Id, painter.Id)
	o := originOf(app, painter.Id)
	if o.GetBy() != "coordinator" || len(o.GetFrom()) != 1 || o.From[0].Text != "start: paint the wall blue" {
		t.Fatalf("how the thread started: %v", o)
	}
	wall := o.From[0].Id
	buyer := kit.StartThread(t, app, pr.Id, "start: order the brushes")
	kit.WaitIdle(t, app, pr.Id, buyer.Id)
	app.Do(&pb.Request_MessageForward{MessageForward: &pb.MessageForward{Stream: chat, Message: wall, Thread: buyer.Id}})
	stack.Eventually(t, 30*time.Second, "the second thread got the forward", func() bool { return copyIn(app, buyer.Id, wall) != nil })
	kit.WaitIdle(t, app, pr.Id, buyer.Id)

	edit(wall, "paint the wall green")
	told("It now reads:\npaint the wall green", 2)
	says("Edit: all told.")
	for _, th := range []*pb.Thread{painter, buyer} {
		stack.Eventually(t, 30*time.Second, th.Title+" shows the new words", func() bool {
			c := copyIn(app, th.Id, wall)
			return c.GetText() == "paint the wall green" && c.GetMarks().GetEditedMs() > 0 && c.GetMarks().GetForwardedFromTitle() == "project chat"
		})
		kit.WaitIdle(t, app, pr.Id, th.Id)
	}
	if o := originOf(app, painter.Id); o.From[0].Text != "start: paint the wall blue" {
		t.Fatalf("how the thread started now reads %q, want the words as they were sent", o.From[0].Text)
	}

	// A resolved thread is not started again by an edit, and the coordinator reads that it was left.
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: buyer.Id, Action: "resolve"}})
	kit.WaitState(t, app, pr.Id, buyer.Id, "done")
	runs := len(kit.RunsOf(t, app, buyer.Id))
	edit(wall, "paint the wall red")
	told("It now reads:\npaint the wall red", 1)
	says("Edit: one told, one left.")
	if got := len(kit.RunsOf(t, app, buyer.Id)); got != runs || turnsWith(m, "It now reads:\npaint the wall red") != 1 {
		t.Fatalf("the resolved thread has %d runs after the edit, had %d", got, runs)
	}
	kit.WaitIdle(t, app, pr.Id, painter.Id)

	// A message forwarded as a new thread: that thread gets its edit.
	trim := app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "keep the trim white"}}).GetAccepted().GetId()
	trimmer := app.Do(&pb.Request_MessageForward{MessageForward: &pb.MessageForward{Stream: chat, Message: trim, New: true}}).GetAccepted().GetId()
	app.Subscribe("thread:" + trimmer)
	kit.WaitIdle(t, app, pr.Id, trimmer)
	if o := originOf(app, trimmer); o.GetBy() != "you" || len(o.GetFrom()) != 1 || o.From[0].Id != trim {
		t.Fatalf("how the forward's thread started: %v", o)
	}
	edit(trim, "keep the trim cream")
	told("It now reads:\nkeep the trim cream", 1)
	says("Edit: the forward's thread told.")
	stack.Eventually(t, 30*time.Second, "the forward's thread shows the new words", func() bool { return copyIn(app, trimmer, trim).GetText() == "keep the trim cream" })

	// Deleting the first message tells the thread at work to disregard it and takes its words off both pages.
	if _, err := app.Try(&pb.Request_MessageDelete{MessageDelete: &pb.MessageDelete{Stream: chat, Message: wall}}); err != nil {
		t.Fatal(err)
	}
	told("deleted message "+wall+". Disregard it from now on", 1)
	says("Delete: told.")
	for _, th := range []*pb.Thread{painter, buyer} {
		stack.Eventually(t, 30*time.Second, th.Title+" no longer shows the words", func() bool {
			c := copyIn(app, th.Id, wall)
			return c.GetMarks().GetDeleted() && c.GetText() == ""
		})
	}
	stack.Eventually(t, 30*time.Second, "the words are gone from how the thread started", func() bool { return len(originOf(app, painter.Id).GetFrom()) == 0 })
	for _, ev := range app.Events("thread:" + painter.Id) {
		if um := ev.GetUserMessage(); um != nil && strings.Contains(um.Text, "paint the wall") && um.GetMarks().GetDeleted() {
			t.Fatalf("a deleted copy still carries %q", um.Text)
		}
	}
}
