package chat

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordMessages = `{"rules":[
 {"match":["message.edited"],"steps":[{"mcp":"post_message","args":{"text":"Saw the edit."}}]},
 {"match":["message.deleted"],"steps":[{"mcp":"post_message","args":{"text":"Saw the delete."}}]},
 {"match":["chat.message","react to me"],"steps":[{"mcp":"react","args":{"emoji":"👀"}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerMessages = `{"rules":[
 {"match":["start: build"],"steps":[
   {"mcp":"post_progress","args":{"checklist":[{"text":"Fetch","state":"done"},{"text":"Compile","state":"now"},{"text":"Ship","state":"todo"}]}},
   {"mcp":"message_coordinator","args":{"text":"` + "{{long}}" + `"}},
   {"mcp":"message_coordinator","args":{"text":"Started the build."}},
   {"text":"Building."}]},
 {"match":["fast path"],"steps":[{"mcp":"react","args":{"emoji":"👍"}},{"text":"On it."}]},
 {"match":["Correction"],"steps":[{"text":"Noted the correction."}]},
 {"match":["Disregard it"],"steps":[{"text":"Disregarded."}]},
 {"match":["Remember the logo"],"steps":[{"text":"Will do."}]},
 {"match":["Ship it after"],"steps":[{"text":"OK."}]}
]}`

// latest is the newest version of a message: a change re-sends it under its id.
func latest(app *stack.App, stream, id string) *pb.StreamEvent {
	var got *pb.StreamEvent
	for _, ev := range app.Events(stream) {
		if ev.Id == id {
			got = ev
		}
	}
	return got
}

func marks(ev *pb.StreamEvent) *pb.MessageMarks {
	if m := ev.GetChatMessage(); m != nil {
		return m.GetMarks()
	}
	if m := ev.GetUserMessage(); m != nil {
		return m.GetMarks()
	}
	return ev.GetAgentMessage().GetMarks()
}

func waitMarks(t *testing.T, app *stack.App, stream, id, what string, f func(*pb.MessageMarks, *pb.StreamEvent) bool) *pb.StreamEvent {
	t.Helper()
	var got *pb.StreamEvent
	stack.Eventually(t, 30*time.Second, what, func() bool {
		got = latest(app, stream, id)
		return got != nil && f(marks(got), got)
	})
	return got
}

func reacted(m *pb.MessageMarks, emoji, by string) bool {
	return slices.ContainsFunc(m.GetReactions(), func(r *pb.Reaction) bool { return r.Emoji == emoji && r.By == by })
}

func turnsWith(m *stack.Machine, text string) int {
	n := 0
	for _, c := range kit.Calls(m.Calls(), "turn") {
		if p, _ := c["prompt"].(string); strings.Contains(p, text) {
			n++
		}
	}
	return n
}

// Message actions (contract section 19): reactions from you, the coordinator and threads; replies; forwards; edits
// and deletes that reach the agents that had the message; thread posts capped at 280 characters; the plan's current
// step on the thread.
func TestMessageActions(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Actions")
	chat := "chat:" + pr.Id
	b.StartCoordinator(coordMessages)
	m := b.Pair(app, stack.MachineOpts{Name: "builder", Role: "code", Scenario: strings.Replace(workerMessages, "{{long}}", strings.Repeat("word ", 60), 1)})

	send := func(text, reply string) string {
		return app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text, ReplyTo: reply}}).GetAccepted().GetId()
	}
	react := func(stream, id, emoji string, on bool) error {
		_, err := app.Try(&pb.Request_MessageReact{MessageReact: &pb.MessageReact{Stream: stream, Message: id, Emoji: emoji, On: on}})
		return err
	}

	hi := send("react to me", "")
	waitMarks(t, app, chat, hi, "the coordinator reacts", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool { return reacted(m, "👀", "coordinator") })
	if err := react(chat, hi, "🎉", true); err != nil {
		t.Fatal(err)
	}
	waitMarks(t, app, chat, hi, "your reaction", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool {
		return reacted(m, "🎉", "human") && reacted(m, "👀", "coordinator")
	})
	if err := react(chat, hi, "🔥", true); err == nil {
		t.Fatal("a reaction outside the five was accepted")
	}
	if err := react(chat, hi, "🎉", false); err != nil {
		t.Fatal(err)
	}
	waitMarks(t, app, chat, hi, "reaction taken back", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool {
		return !reacted(m, "🎉", "human") && reacted(m, "👀", "coordinator")
	})

	th := kit.StartThread(t, app, pr.Id, "start: build")
	ts := "thread:" + th.Id
	app.Wait(chat, 60*time.Second, "the plan's current step on the thread", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.PlanStep == "Compile" && s.Thread.PlanNow == 2 && s.Thread.PlanTotal == 3
	})
	post := app.Wait(chat, 60*time.Second, "the thread's short post", func(ev *pb.StreamEvent) bool {
		c := ev.GetChatMessage()
		return c != nil && c.Author == "thread" && c.Thread == th.Id && c.Text == "Started the build."
	})
	// The thread keeps its side of the exchange: what it sent the coordinator, and nothing for the post refused.
	app.Wait(ts, 30*time.Second, "the thread's relay to the coordinator", func(ev *pb.StreamEvent) bool {
		r := ev.GetRelay()
		return r != nil && r.Thread == "" && r.Text == "Started the build." && ev.Kind == "relay"
	})
	for _, ev := range app.Events(ts) {
		if r := ev.GetRelay(); r != nil && len(r.Text) > 280 {
			t.Fatalf("a refused post left a relay: %d characters", len(r.Text))
		}
	}
	stack.Eventually(t, 30*time.Second, "the long post refused", func() bool {
		for _, c := range kit.Calls(m.Calls(), "mcp") {
			if r, _ := c["result"].(string); strings.Contains(c["tool"].(string), "message_coordinator") && strings.Contains(r, "at most 280 characters") {
				return true
			}
		}
		return false
	})
	for _, ev := range app.Events(chat) {
		if c := ev.GetChatMessage(); c != nil && c.Author == "thread" && len(c.Text) > 280 {
			t.Fatalf("a long post reached the chat: %d characters", len(c.Text))
		}
	}
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// A reply to the thread's post quotes it and goes to the thread word for word.
	rep := send("Ship it after the tests", post.Id)
	r := waitMarks(t, app, chat, rep, "reply marks", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool {
		return m.GetReply().GetMessage() == post.Id && m.GetForwardedTo().GetThread() == th.Id
	})
	if rr := marks(r).Reply; rr.Author != "thread" || rr.Excerpt != "Started the build." {
		t.Fatalf("reply %+v", rr)
	}
	stack.Eventually(t, 30*time.Second, "the thread got the reply", func() bool { return turnsWith(m, "Ship it after the tests") > 0 })
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// Your message in the thread; the agent reacts to it, you edit it and the agent gets the correction.
	fast := app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "Use the fast path"}}).GetAccepted().GetId()
	waitMarks(t, app, ts, fast, "the thread reacts", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool {
		return slices.ContainsFunc(m.GetReactions(), func(r *pb.Reaction) bool {
			return r.Emoji == "👍" && r.By == "thread" && r.Thread == th.Id && r.ThreadTitle == th.Title
		})
	})
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if _, err := app.Try(&pb.Request_MessageEdit{MessageEdit: &pb.MessageEdit{Stream: ts, Message: fast, Text: "Use the slow path"}}); err != nil {
		t.Fatal(err)
	}
	waitMarks(t, app, ts, fast, "edited in place", func(m *pb.MessageMarks, ev *pb.StreamEvent) bool {
		return m.GetEditedMs() > 0 && ev.GetUserMessage().GetText() == "Use the slow path"
	})
	stack.Eventually(t, 30*time.Second, "the correction reached the agent", func() bool { return turnsWith(m, "It now reads:\nUse the slow path") > 0 })
	if _, err := app.Try(&pb.Request_MessageEdit{MessageEdit: &pb.MessageEdit{Stream: chat, Message: post.Id, Text: "mine now"}}); err == nil {
		t.Fatal("edited a thread's post")
	}
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// Forward a chat message to the thread: the agent gets it word for word and both ends are marked.
	logo := send("Remember the logo goes top left", "")
	if got := app.Do(&pb.Request_MessageForward{MessageForward: &pb.MessageForward{Stream: chat, Message: logo, Thread: th.Id}}).GetAccepted().GetId(); got != th.Id {
		t.Fatalf("forward answered %q", got)
	}
	orig := waitMarks(t, app, chat, logo, "forwarded to the thread", func(m *pb.MessageMarks, _ *pb.StreamEvent) bool {
		return m.GetForwardedTo().GetThread() == th.Id && m.GetForwardedTo().GetMessage() != ""
	})
	copyID := marks(orig).ForwardedTo.Message
	cp := latest(app, ts, copyID)
	if cp.GetUserMessage().GetText() != "Remember the logo goes top left" || marks(cp).ForwardedFrom != logo || marks(cp).ForwardedFromTitle != "project chat" {
		t.Fatalf("copy %+v", cp)
	}
	stack.Eventually(t, 30*time.Second, "the thread got the forward", func() bool { return turnsWith(m, "Remember the logo goes top left") > 0 })
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// Editing the original wakes the coordinator with the correction and updates the copy.
	if _, err := app.Try(&pb.Request_MessageEdit{MessageEdit: &pb.MessageEdit{Stream: chat, Message: logo, Text: "Remember the logo goes top right"}}); err != nil {
		t.Fatal(err)
	}
	app.Wait(chat, 30*time.Second, "the coordinator saw the edit", func(ev *pb.StreamEvent) bool { return ev.GetChatMessage().GetText() == "Saw the edit." })
	waitMarks(t, app, ts, copyID, "the copy follows the edit", func(m *pb.MessageMarks, ev *pb.StreamEvent) bool {
		return m.GetEditedMs() > 0 && ev.GetUserMessage().GetText() == "Remember the logo goes top right"
	})
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// Deleting it hides both, and the agents that had it are told to disregard it.
	if _, err := app.Try(&pb.Request_MessageDelete{MessageDelete: &pb.MessageDelete{Stream: chat, Message: logo}}); err != nil {
		t.Fatal(err)
	}
	app.Wait(chat, 30*time.Second, "the coordinator saw the delete", func(ev *pb.StreamEvent) bool { return ev.GetChatMessage().GetText() == "Saw the delete." })
	waitMarks(t, app, chat, logo, "deleted", func(m *pb.MessageMarks, ev *pb.StreamEvent) bool {
		return m.GetDeleted() && ev.GetChatMessage().GetText() == ""
	})
	waitMarks(t, app, ts, copyID, "the copy is deleted", func(m *pb.MessageMarks, ev *pb.StreamEvent) bool {
		return m.GetDeleted() && ev.GetUserMessage().GetText() == ""
	})
	stack.Eventually(t, 30*time.Second, "the thread was told to disregard it", func() bool { return turnsWith(m, "Disregard it from now on") > 0 })
	if err := react(chat, logo, "👍", true); err == nil {
		t.Fatal("reacted to a deleted message")
	}
}

// A send repeated with the app's id for the message, as the iPhone's Outbox retries one whose answer was lost, posts
// the message once and answers its id (contract v1.81); a send with no id is a new message.
func TestARepeatedSendPostsOnce(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Once")
	chat := "chat:" + pr.Id
	b.StartCoordinator(`{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)

	send := func(id string) (string, error) {
		res, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "ship the fix", ClientId: id}})
		return res.GetAccepted().GetId(), err
	}
	type answer struct {
		id  string
		err error
	}
	answers := make(chan answer, 4)
	for range 4 {
		go func() {
			id, err := send("m-1")
			answers <- answer{id, err}
		}()
	}
	first := ""
	for range 4 {
		a := <-answers
		if a.err != nil {
			t.Fatal(a.err)
		}
		if first == "" {
			first = a.id
		}
		if a.id != first {
			t.Fatalf("the sends of one id answered %s and %s", first, a.id)
		}
	}
	if again, err := send("m-1"); err != nil || again != first {
		t.Fatalf("a later repeat answered %q, %v; want %s", again, err, first)
	}
	other, err := send("")
	if err != nil {
		t.Fatal(err)
	}
	posted := func() int {
		n := 0
		for _, ev := range app.Events(chat) {
			if m := ev.GetChatMessage(); m.GetAuthor() == "human" && m.GetText() == "ship the fix" && ev.Id != other {
				n++
			}
		}
		return n
	}
	stack.Eventually(t, 30*time.Second, "the message without an id", func() bool { return latest(app, chat, other) != nil })
	if n := posted(); n != 1 {
		t.Fatalf("the chat shows the message %d times, want once", n)
	}
}
