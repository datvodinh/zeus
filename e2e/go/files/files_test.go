package files

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Project files: one folder per project. The coordinator writes a note, a thread finds it (and memory/ and the
// README map) in $PROJECT_FILES, writes back, reports a file; what it wrote reaches the coordinator by the time the
// turn ends. Secrets stay on the computer. A file changed on both sides keeps both, and a file the thread removed
// goes from the project's files too.
func TestProjectFiles(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	chat := "chat:" + pr.Id
	c := b.StartCoordinator(`{"rules":[
	 {"match":["thread.idle","Edited."],"steps":[
	   {"mcp":"files_list","args":{"prefix":"notes/"}},
	   {"mcp":"post_message","args":{"text":"List: {{last.count}}"}}]},
	 {"match":["editing now"],"steps":[
	   {"mcp":"files_write","args":{"path":"notes/plan.md","text":"Ship on Monday"}}]},
	 {"match":["thread.idle","Used the notes."],"steps":[
	   {"mcp":"files_read","args":{"path":"notes/result.md"}},
	   {"mcp":"post_message","args":{"text":"Result: {{last.text}}"}},
	   {"mcp":"files_search","args":{"query":"FRIDAY"}},
	   {"mcp":"post_message","args":{"text":"Hits {{last.count}}"}},
	   {"mcp":"message_thread","args":{"thread":"{{env.id}}","text":"Edit the plan"}}]},
	 {"match":["chat.message","share notes"],"steps":[
	   {"mcp":"memory_write","args":{"subject":"stack","text":"Database: Postgres"}},
	   {"mcp":"files_write","args":{"path":"notes/plan.md","text":"Ship on Friday"}},
	   {"mcp":"files_write","args":{"path":"memory/x.md","text":"no"}},
	   {"mcp":"files_write","args":{"path":"../escape.md","text":"no"}},
	   {"mcp":"files_write","args":{"path":"notes/key.txt","text":"ghp_abcdefghijklmnopqrstuvwxyz0123456789AB"}},
	   {"mcp":"start_thread","args":{"title":"Use the notes","goal":"Use the notes","needs":{"kind":"code"}}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)
	b.Pair(app, stack.MachineOpts{Name: "shop-box", Role: "code", Scenario: `{"rules":[
	 {"match":["Use the notes"],"steps":[
	   {"tool":"Bash","input":{"command":"cat \"$PROJECT_FILES/notes/plan.md\"; echo; cat \"$PROJECT_FILES/memory/knowledge.md\"; head -1 \"$PROJECT_FILES/README.md\"; printf 'done on Friday' > \"$PROJECT_FILES/notes/result.md\"; printf 'ghp_abcdefghijklmnopqrstuvwxyz0123456789AB' > \"$PROJECT_FILES/notes/token.txt\"; printf 'report body' > report.txt","description":"Read the notes"}},
	   {"mcp":"report_output","args":{"kind":"file","name":"Report","url":"report.txt"}},
	   {"text":"Used the notes."}]},
	 {"match":["Edit the plan"],"steps":[
	   {"tool":"Bash","input":{"command":"cat \"$PROJECT_FILES/notes/result.md\" && printf 'Ship on Sunday' > \"$PROJECT_FILES/notes/plan.md\" && rm \"$PROJECT_FILES/notes/result.md\"","description":"Edit"}},
	   {"mcp":"message_coordinator","args":{"text":"editing now"}},
	   {"sleep_ms":2500},
	   {"text":"Edited."}]}
	]}`})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "share notes with the next thread"}})
	app.Wait(chat, 60*time.Second, "coordinator read the thread's file", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Result: done on Friday"
	})
	app.Wait(chat, 60*time.Second, "conflict kept", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && strings.HasPrefix(m.Text, "List: ")
	})
	texts := strings.Join(app.Text(chat), "\n")
	// plan.md (the coordinator's) and the thread's plan as a conflict copy; not result.md, which the thread removed;
	// never token.txt.
	if !strings.Contains(texts, "Hits 2") || !strings.Contains(texts, "List: 2") {
		t.Fatalf("chat %q", texts)
	}

	var thread string
	var writes []map[string]any
	var list string
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		switch call["tool"] {
		case "start_thread":
			var r struct{ Thread string }
			_ = json.Unmarshal([]byte(call["result"].(string)), &r)
			thread = r.Thread
		case "files_write":
			writes = append(writes, call)
		case "files_list":
			list = call["result"].(string)
		}
	}
	if len(writes) != 5 || writes[0]["is_error"] == true || writes[1]["is_error"] != true || writes[2]["is_error"] != true ||
		writes[3]["is_error"] != true || !strings.Contains(writes[3]["result"].(string), "secret") {
		t.Fatalf("writes %v", writes)
	}
	if !strings.Contains(list, "notes/plan (conflict from Use the notes).md") || strings.Contains(list, "token.txt") ||
		strings.Contains(list, "notes/result.md") {
		t.Fatalf("list %s", list)
	}

	// The thread saw the note, project memory and the map in its copy.
	app.Subscribe("thread:" + thread)
	stack.Eventually(t, 15*time.Second, "thread events", func() bool { return kit.ToolBy(app, thread, "Bash") != nil })
	var first *pb.ToolCall
	for _, ev := range app.Events("thread:" + thread) {
		if tc := ev.GetToolCall(); tc != nil && tc.Tool.GetNative() == "Bash" && first == nil && tc.Output != "" {
			first = tc
		}
	}
	if first == nil || !strings.Contains(first.Output, "Ship on Friday") || !strings.Contains(first.Output, "Database: Postgres") || !strings.Contains(first.Output, "# Project files") {
		t.Fatalf("thread's copy: %+v", first)
	}
	// The reported file went into the project's files.
	out := app.Wait("thread:"+thread, 15*time.Second, "output", func(ev *pb.StreamEvent) bool { return ev.GetOutputAdded() != nil })
	if u := out.GetOutputAdded().GetOutput().GetUrl(); u != "project:outputs/report.txt" {
		t.Fatalf("output url %q", u)
	}
}
