package chat

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The coordinator answers or delegates: "write a report" becomes one thread and a one-line reply, and the turn's
// stats (reads used, how long it took) land in the chat; the brief tells every host so.
func TestCoordinatorDelegates(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Growth")
	chat := "chat:" + pr.Id
	c := b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","report on"],"steps":[
	   {"mcp":"start_thread","args":{"title":"Report on onboarding drop-off","goal":"Write a report on where new users drop off in onboarding","needs":{"kind":"research"}}},
	   {"text":"Started a thread to write the onboarding drop-off report."}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write a report on onboarding drop-off"}})
	reply := app.Wait(chat, 30*time.Second, "one-line reply", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && strings.Contains(m.Text, "Started a thread")
	})
	end := app.Wait(chat, 30*time.Second, "turn stats", func(ev *pb.StreamEvent) bool { return ev.GetTurnEnd() != nil })
	if te := end.GetTurnEnd(); te.Reason != "completed" || te.DurationMs <= 0 || te.Reads != 0 || end.Turn == "" {
		t.Fatalf("turn stats %v (turn %q)", te, end.Turn)
	}
	text := ""
	for _, ev := range app.Events(chat) {
		if m := ev.GetChatMessage(); m != nil && m.Author == "coordinator" && ev.Id == reply.Id {
			text = m.Text
		}
	}
	if len(text) >= 300 {
		t.Fatalf("reply is %d characters: %q", len(text), text)
	}
	started := 0
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		if call["tool"] == "start_thread" {
			started++
		}
	}
	if started != 1 {
		t.Fatalf("%d start_thread calls", started)
	}
	starts := kit.Calls(c.Calls(), "start")
	if len(starts) == 0 || !strings.Contains(starts[0]["system"].(string), "you never") || !strings.Contains(starts[0]["system"].(string), "5 read calls") {
		t.Fatal("the brief does not say the coordinator answers or delegates")
	}
}

// A turn from your message gets 5 read calls: the 6th is refused with what to do instead, delegating calls never
// count, and files_write takes short notes only.
func TestCoordinatorReadBudget(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Budget")
	chat := "chat:" + pr.Id
	long, _ := json.Marshal(strings.Repeat("A long document line.\n", 300))
	c := b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","look everything up"],"steps":[
	   {"mcp":"list_threads","args":{}},
	   {"mcp":"fleet","args":{}},
	   {"mcp":"start_thread","args":{"title":"Dig into billing","goal":"Dig into billing","needs":{"kind":"code"}}},
	   {"mcp":"usage","args":{}},
	   {"mcp":"memory_search","args":{"query":"billing"}},
	   {"mcp":"files_list","args":{}},
	   {"mcp":"files_search","args":{"query":"billing"}},
	   {"mcp":"files_write","args":{"path":"notes/billing.md","text":"Billing lives in Stripe."}},
	   {"mcp":"files_write","args":{"path":"notes/report.md","text":` + string(long) + `}},
	   {"text":"Here is what I have so far."}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "look everything up about billing"}})
	app.Wait(chat, 30*time.Second, "reply", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && strings.Contains(m.Text, "Here is what I have")
	})
	end := app.Wait(chat, 30*time.Second, "turn stats", func(ev *pb.StreamEvent) bool { return ev.GetTurnEnd() != nil })
	if r := end.GetTurnEnd().Reads; r != 5 {
		t.Fatalf("the turn used %d reads", r)
	}
	var got []string
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		failed := call["is_error"] == true || call["error"] != nil
		res, _ := call["result"].(string)
		if e, ok := call["error"].(string); ok {
			res = e
		}
		tool := call["tool"].(string)
		switch {
		case !failed:
			got = append(got, tool)
		case tool == "files_search" && strings.Contains(res, "reply with what you have, or start a thread"):
			got = append(got, tool+" refused")
		case tool == "files_write" && strings.Contains(res, "up to 4 KB"):
			got = append(got, tool+" refused")
		default:
			t.Fatalf("%s failed: %s", tool, res)
		}
	}
	want := "list_threads fleet start_thread usage memory_search files_list files_search refused files_write files_write refused"
	if strings.Join(got, " ") != want {
		t.Fatalf("calls\n got %s\nwant %s", strings.Join(got, " "), want)
	}
}
