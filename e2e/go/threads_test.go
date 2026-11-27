package e2e

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerChat = `{"rules":[
 {"match":["start: chat"],"steps":[{"text":"First turn done."}]},
 {"match":["Can you add a second line?"],"steps":[{"text":"Added the second line."}]},
 {"match":["New message: one more thing"],"steps":[{"text":"Resumed and did one more thing."}]},
 {"match":["start: figma"],"steps":[{"text":"Opened Figma."}]},
 {"match":["start: model"],"steps":[{"text":"On the first model."}]},
 {"match":["which model"],"steps":[{"text":"Still here."}]}
]}`

// You talk to a running thread; it continues in the same session. After the session idles out, a new message
// resumes it in a new process with the same harness session on the same machine.
func TestThreadFollowUpAndResume(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Notes")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerChat, Idle: 2 * time.Second})

	th := startThread(t, app, pr.Id, "start: chat")
	waitFinished(t, app, th.Id, 1)
	// The process is still up: the message goes to the same session as a new turn.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "Can you add a second line?"}})
	waitFinished(t, app, th.Id, 2)
	user := app.Wait("thread:"+th.Id, time.Second, "your message in the thread", func(ev *pb.StreamEvent) bool {
		return ev.GetUserMessage() != nil
	})
	if user.GetUserMessage().Text != "Can you add a second line?" || user.GetUserMessage().AuthorName != "Dana" {
		t.Fatalf("user message %v", user)
	}
	turns := calls(m.Calls(), "turn")
	starts := calls(m.Calls(), "start")
	if len(turns) != 2 || len(starts) != 1 || turns[0]["session"] != turns[1]["session"] {
		t.Fatalf("want 2 turns in one process: %d turns, %d starts", len(turns), len(starts))
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Added the second line." {
		t.Fatalf("texts %q", txt)
	}
	// Wait for the idle exit, then talk again: a new run on the same machine resumes the session.
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := runsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "one more thing"}})
	waitFinished(t, app, th.Id, 3)
	starts = calls(m.Calls(), "start")
	if len(starts) != 2 || starts[1]["resume"] != turns[0]["session"] {
		t.Fatalf("resume: %v", starts)
	}
	last := calls(m.Calls(), "turn")[2]["prompt"].(string)
	if !strings.Contains(last, "Earlier in this thread: Added the second line.") {
		t.Fatalf("resume prompt %q", last)
	}
	rs := runsOf(t, app, th.Id)
	if len(rs) != 2 || rs[1].MachineName != "laptop" {
		t.Fatalf("runs %v", rs)
	}
	// Between turns the card shows the latest line, with no live dot.
	card := waitIdle(t, app, pr.Id, th.Id)
	if card.Latest == "" {
		t.Fatal("card has no latest line")
	}
}

// A thread that needs an app no computer has pauses with the reason and the fix, and starts by itself when a
// computer with that app joins.
func TestPausedUntilAComputerFits(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Design")
	b.StartCoordinator(coordStart)
	b.Pair(app, stack.MachineOpts{Name: "server", Role: "code", Scenario: workerChat})

	th := startThread(t, app, pr.Id, "start: figma")
	paused := waitState(t, app, pr.Id, th.Id, "paused")
	if !strings.Contains(paused.Reason, "Figma") || paused.Fix == "" || paused.PauseReason != "no_computer" {
		t.Fatalf("paused card: %q / %q", paused.Reason, paused.Fix)
	}
	b.Pair(app, stack.MachineOpts{Name: "studio-mac", Role: "computer", Apps: []string{"Figma"}, Scenario: workerChat})
	waitFinished(t, app, th.Id, 1)
	rs := runsOf(t, app, th.Id)
	if len(rs) != 1 || rs[0].MachineName != "studio-mac" {
		t.Fatalf("runs %v", rs)
	}
}

// A thread's model changes to one its CLI lists and reaches the running session; a model it does not list is refused.
func TestModelChangesWithinProvider(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Models")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerChat})
	th := startThread(t, app, pr.Id, "start: model")
	waitFinished(t, app, th.Id, 1)
	waitModels(t, app, "claude-code")
	app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Model: "opus"}})
	if _, err := app.Try(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Model: "gpt-5.5"}}); err == nil || !strings.Contains(err.Error(), "models it lists") {
		t.Fatalf("cross-provider model: %v", err)
	}
	app.Wait("thread:"+th.Id, 10*time.Second, "model changed", func(ev *pb.StreamEvent) bool {
		c := ev.GetModelChanged()
		return c != nil && c.Model == "opus" && c.By == "Dana"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "which model"}})
	waitFinished(t, app, th.Id, 2)
	if sm := calls(m.Calls(), "set_model"); len(sm) != 1 || sm[0]["model"] != "opus" {
		t.Fatalf("set_model %v", sm)
	}
	if tr := calls(m.Calls(), "turn"); tr[len(tr)-1]["model"] != "opus" {
		t.Fatalf("second turn model %v", tr[len(tr)-1]["model"])
	}
	d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail()
	if d.Thread.Model != "opus" || d.Thread.Provider != "anthropic" || d.Thread.Harness != "claude-code" {
		t.Fatalf("thread details %v", d.Thread)
	}
}

const workerPause = `{"rules":[
 {"match":["Continue where you stopped","Where you were: Halfway through the report."],"steps":[{"text":"Picked up and finished the report."}]},
 {"match":["start: report"],"steps":[{"text":"Halfway through the report."},{"sleep_ms":60000},{"text":"never"}]}
]}`

// Pause stops the run and keeps where it was; Resume places it again with that summary; resolved threads refuse both.
func TestPauseAndResume(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Notes")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerPause})

	th := startThread(t, app, pr.Id, "start: report")
	app.Wait("thread:"+th.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Halfway through the report."
	})
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resume"}}); err == nil {
		t.Fatal("resumed a working thread")
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "pause"}})
	card := waitState(t, app, pr.Id, th.Id, "paused")
	if card.Reason != "Paused by you" || card.PauseReason != "user" {
		t.Fatalf("paused card %+v", card)
	}
	stack.Eventually(t, 10*time.Second, "run stopped", func() bool {
		rs := runsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	time.Sleep(time.Second)
	if card := waitState(t, app, pr.Id, th.Id, "paused"); card.State != "paused" {
		t.Fatal("pause did not stick")
	}

	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resume"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "resumed line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Picked up and finished the report."
	})
	waitIdle(t, app, pr.Id, th.Id)
	if rs := runsOf(t, app, th.Id); len(rs) != 2 || rs[1].MachineName != "laptop" {
		t.Fatalf("runs %v", rs)
	}
	if !strings.Contains(m.Calls(), "Where you were: Halfway through the report.") {
		t.Fatal("resume prompt lost the summary")
	}
	// Placement and moves show only in Details; the conversation shows the agent's words.
	for _, ev := range app.Events("thread:" + th.Id) {
		want := "chat"
		if ev.GetRunPlaced() != nil || ev.GetRunMoved() != nil || ev.GetSessionState() != nil {
			want = "details"
		}
		if ev.Visibility != want {
			t.Fatalf("%s visibility %q", ev.Kind, ev.Visibility)
		}
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resolve"}})
	waitState(t, app, pr.Id, th.Id, "done")
	for _, act := range []string{"pause", "resume", "explode"} {
		if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: act}}); err == nil {
			t.Fatalf("%s on a resolved thread", act)
		}
	}
}

const workerStopRetry = `{"rules":[
 {"match":["Continue where you stopped"],"steps":[{"text":"Back on it after the crash."}]},
 {"match":["start: long"],"steps":[{"text":"Starting the long job."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: crash"],"steps":[{"text":"About to crash."},{"fail":"segfault"}]},
 {"match":[""],"steps":[{"text":"Okay."}]}
]}`

// Stop ends the running turn and keeps the session; Retry places a failed thread again from where it stopped.
func TestStopTheTurnAndRetryAFailedThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "Jobs")
	b.StartCoordinator(coordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerStopRetry})

	long := startThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+long.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Starting the long job."
	})
	start := time.Now()
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}})
	waitIdle(t, app, pr.Id, long.Id)
	if time.Since(start) > 30*time.Second {
		t.Fatal("stop waited for the turn to finish")
	}
	if !strings.Contains(m.Calls(), `"interrupted"`) {
		t.Fatal("the harness was not interrupted")
	}
	if rs := runsOf(t, app, long.Id); len(rs) != 1 || rs[0].State != "running" {
		t.Fatalf("stop should keep the session: runs %v", rs)
	}
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}}); err == nil {
		t.Fatal("stopped a thread between turns")
	}
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "retry"}}); err == nil {
		t.Fatal("retried a thread that has not failed")
	}

	crash := startThread(t, app, pr.Id, "start: crash")
	waitState(t, app, pr.Id, crash.Id, "failed")
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: crash.Id, Action: "retry"}})
	app.Wait("thread:"+crash.Id, 30*time.Second, "retried line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Back on it after the crash."
	})
	waitIdle(t, app, pr.Id, crash.Id)
	if rs := runsOf(t, app, crash.Id); len(rs) != 2 || rs[0].State != "failed" {
		t.Fatalf("runs after retry %v", rs)
	}
}

// A project keeps the icon and color picked for it, refuses keys outside design/icons.json, and the project list
// counts its threads with a turn running (the sidebar spinner).
func TestProjectLookAndActiveWork(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	if _, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Odd", Icon: "rocket"}}); err == nil {
		t.Fatal("made a project with an unknown icon")
	}
	if _, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Odd", Color: "neon"}}); err == nil {
		t.Fatal("made a project with an unknown color")
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Jobs", Icon: "bolt", Color: "teal"}}).GetProject().GetProject()
	if pr.Icon != "bolt" || pr.Color != "teal" {
		t.Fatalf("created %q %q", pr.Icon, pr.Color)
	}
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(coordStart)
	b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerStopRetry})
	listed := func() *pb.Project {
		for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
			if p.Id == pr.Id {
				return p
			}
		}
		t.Fatal("project not listed")
		return nil
	}
	if p := listed(); p.Icon != "bolt" || p.Color != "teal" || p.ActiveThreads != 0 {
		t.Fatalf("listed %v", p)
	}
	long := startThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+long.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Starting the long job."
	})
	if p := listed(); p.ActiveThreads != 1 {
		t.Fatalf("active threads while a turn runs: %d", p.ActiveThreads)
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}})
	waitIdle(t, app, pr.Id, long.Id)
	if p := listed(); p.ActiveThreads != 0 {
		t.Fatalf("active threads after the turn: %d", p.ActiveThreads)
	}
}
