package threads

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator starts a thread from your chat message, a worker on a paired machine does it with tools and its
// checklist, the turn ends with the thread ready for review, and the coordinator reports back and resolves it.
const coordBasic = `{"rules":[
 {"match":["chat.message","Write hello"],"steps":[
   {"mcp":"start_thread","args":{"title":"Write hello file","goal":"Create hello.txt containing hi","needs":{"kind":"code"}}},
   {"mcp":"post_message","args":{"text":"Started a thread to write the file.","thread_refs":["{{last.thread}}"]}}]},
 {"match":["thread.idle"],"steps":[
   {"mcp":"post_message","args":{"text":"Done: {{env.text}}"}},
   {"mcp":"resolve_thread","args":{"thread":"{{env.id}}"}}]}
]}`

const workerBasic = `{"rules":[
 {"match":["hello.txt"],"steps":[
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"now"},{"text":"Check it","state":"todo"}]}},
   {"think":"I will write the file."},
   {"tool":"Write","input":{"file_path":"hello.txt","content":"hi"}},
   {"tool":"Bash","input":{"command":"cat hello.txt","description":"Show the file"}},
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"done"},{"text":"Check it","state":"done"}]}},
   {"mcp":"report_output","args":{"kind":"pr","name":"#1 hello.txt","url":"https://example.com/acme/web/pull/1"}},
   {"text":"Wrote hello.txt with hi in it."}]}
]}`

func TestChatToThreadToReport(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Site"}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat, "fleet", "inbox")
	b.StartCoordinator(coordBasic)
	m := b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: workerBasic})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write hello into a file please"}})

	started := app.Wait(chat, 30*time.Second, "thread started", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil })
	th := started.GetThreadStarted().Thread
	if th.Title != "Write hello file" {
		t.Fatalf("title %q", th.Title)
	}
	app.Wait(chat, 30*time.Second, "coordinator reply", func(ev *pb.StreamEvent) bool {
		c := ev.GetChatMessage()
		return c != nil && c.Author == "coordinator" && strings.Contains(c.Text, "Started a thread") && len(c.ThreadRefs) == 1 && c.ThreadRefs[0] == th.Id
	})

	ts := "thread:" + th.Id
	app.Subscribe(ts)
	app.Wait(ts, 60*time.Second, "thread finished", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })

	// The thread's events: placement on the machine, checklist, thought, tools with diff and terminal output, output.
	placed := app.Wait(ts, 5*time.Second, "run placed", func(ev *pb.StreamEvent) bool { return ev.GetRunPlaced() != nil })
	if placed.GetRunPlaced().Run.MachineName != "build-box" {
		t.Fatalf("placed on %q", placed.GetRunPlaced().Run.MachineName)
	}
	plans := app.Latest(ts, func(ev *pb.StreamEvent) bool { return ev.GetPlan() != nil })
	if len(plans) != 1 {
		t.Fatalf("want one checklist item folded by id, got %d", len(plans))
	}
	for _, p := range plans {
		for _, s := range p.GetPlan().Steps {
			if s.State != "done" {
				t.Fatalf("checklist not finished: %v", p.GetPlan().Steps)
			}
		}
	}
	tools := app.Latest(ts, func(ev *pb.StreamEvent) bool { return ev.GetToolCall() != nil })
	var sawWrite, sawBash bool
	for _, ev := range tools {
		tc := ev.GetToolCall()
		if tc.Status != "completed" {
			t.Fatalf("tool %s ended %s: %s", tc.Tool.GetTitle(), tc.Status, tc.Output)
		}
		switch tc.Tool.GetNative() {
		case "Write":
			sawWrite = tc.Tool.Category == "edit" && tc.Tool.Title == "Write hello.txt"
		case "Bash":
			sawBash = tc.Tool.Category == "execute" && tc.Tool.Title == "Show the file" && strings.Contains(tc.Output, "hi")
		}
	}
	if !sawWrite || !sawBash {
		t.Fatalf("tool calls not mapped: %v", tools)
	}
	if len(app.Latest(ts, func(ev *pb.StreamEvent) bool { return ev.GetThought() != nil })) != 1 {
		t.Fatal("thought missing")
	}
	if len(app.Latest(ts, func(ev *pb.StreamEvent) bool { return ev.GetOutputAdded() != nil })) != 1 {
		t.Fatal("output missing")
	}
	texts := app.Text(ts)
	if len(texts) == 0 || texts[len(texts)-1] != "Wrote hello.txt with hi in it." {
		t.Fatalf("agent text folded wrong: %q", texts)
	}
	fin := app.Wait(ts, time.Second, "", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if fin.GetThreadFinished().Summary != "Wrote hello.txt with hi in it." || fin.Kind != "thread.idle" {
		t.Fatalf("finished: %v", fin)
	}
	// The file is in the thread's own work folder on the machine.
	b2, err := os.ReadFile(filepath.Join(m.State, "work", th.Id, "hello.txt"))
	if err != nil || string(b2) != "hi" {
		t.Fatalf("file on machine: %q %v", b2, err)
	}
	// Between turns the card shows ready for review (it left an output) with no live dot; it was live while working.
	app.Wait(chat, 10*time.Second, "card live", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.State == "working" && s.Thread.Active
	})
	app.Wait(chat, 10*time.Second, "card review ready", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.State == "review_ready" && !s.Thread.Active
	})
	// The coordinator resolves it: done, and its process closes.
	app.Wait(chat, 30*time.Second, "card done", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadState()
		return s != nil && s.Thread.Id == th.Id && s.Thread.State == "done" && !s.Thread.Active
	})
	app.Wait(ts, 10*time.Second, "run closed", func(ev *pb.StreamEvent) bool {
		r := ev.GetRunPlaced()
		return r != nil && r.Run.State == "finished"
	})
	app.Wait(chat, 30*time.Second, "report", func(ev *pb.StreamEvent) bool {
		c := ev.GetChatMessage()
		return c != nil && c.Author == "coordinator" && c.Text == "Done: Wrote hello.txt with hi in it."
	})
	// Seqs rise in what the app received, and the log has every seq.
	for _, s := range []string{chat, ts} {
		kit.SeqsHold(t, b, s, app.Events(s))
	}
}
