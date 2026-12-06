package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The coordinator's answer streams into the project chat as it is written: the chat shows it working, its thinking
// and tool calls arrive live, and its text grows by appends into one coordinator message.
const coordStreaming = `{"rules":[
 {"match":["chat.message","Plan the launch"],"steps":[
   {"think":"The person wants a launch plan. I should look at the threads first and then answer.","chunk_ms":150},
   {"mcp":"list_threads","args":{}},
   {"text":"Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week.","chunk_ms":150}]}
]}`

func TestChatStreamsCoordinator(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Launch"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	b.StartCoordinator(coordStreaming)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})

	app.Wait(chat, 30*time.Second, "coordinator working", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "running"
	})
	// While the reply is still being written, part of it is already in the chat.
	partial := app.Wait(chat, 30*time.Second, "first words of the reply", func(ev *pb.StreamEvent) bool {
		c := ev.GetChatMessage()
		return c != nil && c.Author == "coordinator" && !c.Append && strings.HasPrefix(c.Text, "Here is")
	})
	if strings.Contains(partial.GetChatMessage().Text, "all week") {
		t.Fatalf("the reply arrived whole, not streamed: %q", partial.GetChatMessage().Text)
	}
	app.Wait(chat, 30*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})

	var thinking, appends int
	var thought string
	var tools []*pb.ToolCall
	for _, ev := range app.Events(chat) {
		switch {
		case ev.GetThought() != nil:
			thinking++
			thought += ev.GetThought().Text
		case ev.GetChatMessage() != nil && ev.Id == partial.Id && ev.GetChatMessage().Append:
			appends++
		case ev.GetToolCall() != nil:
			tools = append(tools, ev.GetToolCall())
		}
	}
	if thinking < 2 || !strings.Contains(thought, "look at the threads first") {
		t.Fatalf("thinking should stream in pieces: %d events, %q", thinking, thought)
	}
	if appends < 2 {
		t.Fatalf("reply should stream by appends, got %d", appends)
	}
	var reply string
	for _, txt := range app.Text(chat) {
		if strings.HasPrefix(txt, "Here is the plan") {
			reply = txt
		}
	}
	if reply != "Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week." {
		t.Fatalf("folded reply %q", reply)
	}
	if len(tools) == 0 || tools[0].Tool.Title != "Look at the threads" {
		t.Fatalf("tool calls in chat: %v", tools)
	}
}

// A host that posts its reply with post_message and then narrates what it did ("I greeted Dat back...") shows one
// reply: the narration after the call stays out of the chat. Text written before the call still shows.
func TestCoordinatorRepliesOnce(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Hello"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","Hi there"],"steps":[
	   {"text":"Checking the fleet."},
	   {"mcp":"fleet","args":{}},
	   {"mcp":"post_message","args":{"text":"Hi! What should I start?"}},
	   {"text":"I greeted the person back and asked what to start. No work is running."}]}
	]}`)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Hi there"}})
	app.Wait(chat, 30*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
	var said []string
	for _, txt := range app.Text(chat) {
		if txt != "Hi there" {
			said = append(said, txt)
		}
	}
	if strings.Join(said, " | ") != "Checking the fleet. | Hi! What should I start?" {
		t.Fatalf("coordinator messages %q", said)
	}
}
