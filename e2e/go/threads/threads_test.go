package threads

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// You talk to a running thread; it continues in the same session. After the session idles out, a new message
// resumes it in a new process with the same harness session on the same machine.
func TestThreadFollowUpAndResume(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Notes")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: kit.WorkerChat, Idle: 2 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: chat")
	kit.WaitFinished(t, app, th.Id, 1)
	// The process is still up: the message goes to the same session as a new turn.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "Can you add a second line?"}})
	kit.WaitFinished(t, app, th.Id, 2)
	user := app.Wait("thread:"+th.Id, time.Second, "your message in the thread", func(ev *pb.StreamEvent) bool {
		return ev.GetUserMessage() != nil
	})
	if user.GetUserMessage().Text != "Can you add a second line?" || user.GetUserMessage().AuthorName != "Dana" {
		t.Fatalf("user message %v", user)
	}
	turns := kit.Calls(m.Calls(), "turn")
	starts := kit.Calls(m.Calls(), "start")
	if len(turns) != 2 || len(starts) != 1 || turns[0]["session"] != turns[1]["session"] {
		t.Fatalf("want 2 turns in one process: %d turns, %d starts", len(turns), len(starts))
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Added the second line." {
		t.Fatalf("texts %q", txt)
	}
	// Wait for the idle exit, then talk again: a new run on the same machine resumes the session.
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := kit.RunsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "one more thing"}})
	kit.WaitFinished(t, app, th.Id, 3)
	starts = kit.Calls(m.Calls(), "start")
	if len(starts) != 2 || starts[1]["resume"] != turns[0]["session"] {
		t.Fatalf("resume: %v", starts)
	}
	last := kit.Calls(m.Calls(), "turn")[2]["prompt"].(string)
	if !strings.Contains(last, "Added the second line.") {
		t.Fatalf("resume prompt %q", last)
	}
	rs := kit.RunsOf(t, app, th.Id)
	if len(rs) != 2 || rs[1].MachineName != "laptop" {
		t.Fatalf("runs %v", rs)
	}
	// Between turns the card has no live dot and says what the agent said last, all of it although it came in pieces.
	stack.Eventually(t, 5*time.Second, "the card says the whole answer", func() bool {
		cards := app.Latest("chat:"+pr.Id, func(ev *pb.StreamEvent) bool { return ev.GetThreadState() != nil })
		card := cards["card:"+th.Id].GetThreadState().GetThread()
		return !card.GetActive() && card.GetLatest() == "Resumed and did one more thing."
	})
}

// A thread that needs an app no computer has pauses with the reason and the fix, and starts by itself when a
// computer with that app joins.
func TestPausedUntilAComputerFits(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Design")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "server", Role: "code", Scenario: kit.WorkerChat})

	th := kit.StartThread(t, app, pr.Id, "start: figma")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if !strings.Contains(paused.Reason, "Figma") || paused.Fix == "" || paused.PauseReason != "no_computer" {
		t.Fatalf("paused card: %q / %q", paused.Reason, paused.Fix)
	}
	b.Pair(app, stack.MachineOpts{Name: "studio-mac", Role: "computer", Apps: []string{"Figma"}, Scenario: kit.WorkerChat})
	kit.WaitFinished(t, app, th.Id, 1)
	rs := kit.RunsOf(t, app, th.Id)
	if len(rs) != 1 || rs[0].MachineName != "studio-mac" {
		t.Fatalf("runs %v", rs)
	}
}

// A thread's model changes to one its CLI lists and reaches the running session; a model it does not list is refused.
func TestModelChangesWithinProvider(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Models")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: kit.WorkerChat})
	th := kit.StartThread(t, app, pr.Id, "start: model")
	kit.WaitFinished(t, app, th.Id, 1)
	kit.WaitModels(t, app, "claude-code")
	app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Model: "opus"}})
	if _, err := app.Try(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Model: "gpt-5.5"}}); err == nil || !strings.Contains(err.Error(), "models it lists") {
		t.Fatalf("cross-provider model: %v", err)
	}
	app.Wait("thread:"+th.Id, 10*time.Second, "model changed", func(ev *pb.StreamEvent) bool {
		c := ev.GetModelChanged()
		return c != nil && c.Model == "opus" && c.By == "Dana"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "which model"}})
	kit.WaitFinished(t, app, th.Id, 2)
	if sm := kit.Calls(m.Calls(), "set_model"); len(sm) != 1 || sm[0]["model"] != "opus" {
		t.Fatalf("set_model %v", sm)
	}
	if tr := kit.Calls(m.Calls(), "turn"); tr[len(tr)-1]["model"] != "opus" {
		t.Fatalf("second turn model %v", tr[len(tr)-1]["model"])
	}
	d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail()
	if d.Thread.Model != "opus" || d.Thread.Provider != "anthropic" || d.Thread.Harness != "claude-code" {
		t.Fatalf("thread details %v", d.Thread)
	}
}

const workerAgents = `{"rules":[
 {"match":["stopped","Halfway."],"steps":[{"text":"Finished on the new agent."}]},
 {"match":["Did it.","and now"],"steps":[{"text":"Answered with the summary."}]},
 {"match":["start: long"],"steps":[{"text":"Halfway."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: quick"],"steps":[{"text":"Did it."}]}
]}`

// A thread moves to another agent: between turns its run on the old agent ends and your next
// message starts one on the new agent from the summary; mid-turn it goes on there at once. An agent you cannot pick
// and a model the new agent does not list are refused, and New thread can name the agent it starts on.
func TestThreadChangesAgent(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Agents")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerAgents})
	kit.WaitModels(t, app, "codex")

	th := kit.StartThread(t, app, pr.Id, "start: quick")
	kit.WaitFinished(t, app, th.Id, 1)
	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Harness: "computer-use"}}); !errors.As(err, &re) || re.Code != "bad_request" {
		t.Fatalf("an agent you cannot pick: %v", err)
	}
	if _, err := app.Try(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Harness: "codex", Model: "opus"}}); !errors.As(err, &re) || re.Code != "forbidden" {
		t.Fatalf("a model the new agent does not list: %v", err)
	}
	app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.Id, Harness: "codex"}})
	app.Wait("thread:"+th.Id, 10*time.Second, "agent changed", func(ev *pb.StreamEvent) bool {
		c := ev.GetModelChanged()
		return c != nil && c.Harness == "codex" && c.Model == "" && c.By == "Dana"
	})
	d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail()
	if d.Thread.Harness != "codex" || d.Thread.Provider != "openai" || d.Thread.Model != "" || len(d.Runs) != 1 || d.Runs[0].State != "finished" {
		t.Fatalf("after the change: %v runs %v", d.Thread, d.Runs)
	}
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "and now"}})
	app.Wait("thread:"+th.Id, 60*time.Second, "the new agent answers from the summary", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Answered with the summary."
	})
	if rs := kit.RunsOf(t, app, th.Id); len(rs) != 2 || rs[0].Harness != "claude-code" || rs[1].Harness != "codex" {
		t.Fatalf("runs %v", rs)
	}

	long := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+long.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Halfway."
	})
	app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: long.Id, Harness: "codex"}})
	app.Wait("thread:"+long.Id, 60*time.Second, "goes on at once on the new agent", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Finished on the new agent."
	})
	if rs := kit.RunsOf(t, app, long.Id); len(rs) != 2 || rs[1].Harness != "codex" {
		t.Fatalf("runs of the running thread %v", rs)
	}

	if _, err := app.Try(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: pr.Id, Goal: "start: quick", Harness: "script"}}); !errors.As(err, &re) || re.Code != "bad_request" {
		t.Fatalf("new thread on an agent you cannot pick: %v", err)
	}
	nt := app.Do(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: pr.Id, Goal: "start: quick", Harness: "codex"}}).GetThreadDetail().Thread
	app.Subscribe("thread:" + nt.Id)
	kit.WaitFinished(t, app, nt.Id, 1)
	if rs := kit.RunsOf(t, app, nt.Id); nt.Harness != "codex" || len(rs) != 1 || rs[0].Harness != "codex" {
		t.Fatalf("new thread %v runs %v", nt, rs)
	}
}

const workerPause = `{"rules":[
 {"match":["stopped","Halfway through the report."],"steps":[{"text":"Picked up and finished the report."}]},
 {"match":["start: report"],"steps":[{"text":"Halfway through the report."},{"sleep_ms":60000},{"text":"never"}]}
]}`

// Pause stops the run and keeps where it was; Resume places it again with that summary; resolved threads refuse both.
func TestPauseAndResume(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Notes")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerPause})

	th := kit.StartThread(t, app, pr.Id, "start: report")
	app.Wait("thread:"+th.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Halfway through the report."
	})
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resume"}}); err == nil {
		t.Fatal("resumed a working thread")
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "pause"}})
	card := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if card.Reason != "Paused by you" || card.PauseReason != "user" {
		t.Fatalf("paused card %+v", card)
	}
	stack.Eventually(t, 10*time.Second, "run stopped", func() bool {
		rs := kit.RunsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	time.Sleep(time.Second)
	if card := kit.WaitState(t, app, pr.Id, th.Id, "paused"); card.State != "paused" {
		t.Fatal("pause did not stick")
	}

	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resume"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "resumed line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Picked up and finished the report."
	})
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if rs := kit.RunsOf(t, app, th.Id); len(rs) != 2 || rs[1].MachineName != "laptop" {
		t.Fatalf("runs %v", rs)
	}
	if turns := kit.Calls(m.Calls(), "turn"); !strings.Contains(fmt.Sprint(turns[len(turns)-1]["prompt"]), "Halfway through the report.") {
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
	kit.WaitState(t, app, pr.Id, th.Id, "done")
	for _, act := range []string{"pause", "resume", "explode"} {
		if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: act}}); err == nil {
			t.Fatalf("%s on a resolved thread", act)
		}
	}
}

const workerStopRetry = `{"rules":[
 {"match":["start: long"],"steps":[{"text":"Starting the long job."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: crash"],"steps":[{"fail":"segfault"}]},
 {"match":[""],"steps":[{"text":"Okay."}]}
]}`

// Stop ends the running turn and keeps the session; Retry places a failed thread again from where it stopped.
func TestStopTheTurnAndRetryAFailedThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Jobs")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "laptop", Role: "code", Scenario: workerStopRetry})

	long := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+long.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Starting the long job."
	})
	start := time.Now()
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}})
	kit.WaitIdle(t, app, pr.Id, long.Id)
	if time.Since(start) > 30*time.Second {
		t.Fatal("stop waited for the turn to finish")
	}
	if !strings.Contains(m.Calls(), `"interrupted"`) {
		t.Fatal("the harness was not interrupted")
	}
	if rs := kit.RunsOf(t, app, long.Id); len(rs) != 1 || rs[0].State != "running" {
		t.Fatalf("stop should keep the session: runs %v", rs)
	}
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}}); err == nil {
		t.Fatal("stopped a thread between turns")
	}
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "retry"}}); err == nil {
		t.Fatal("retried a thread that has not failed")
	}

	crash := kit.StartThread(t, app, pr.Id, "start: crash")
	kit.WaitState(t, app, pr.Id, crash.Id, "failed")
	m.SetScenario(`{"rules":[{"match":["start: crash","stopped"],"steps":[{"text":"Back on it after the crash."}]}]}`)
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: crash.Id, Action: "retry"}})
	app.Wait("thread:"+crash.Id, 30*time.Second, "retried line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Back on it after the crash."
	})
	kit.WaitIdle(t, app, pr.Id, crash.Id)
	if rs := kit.RunsOf(t, app, crash.Id); len(rs) != 2 || rs[0].State != "failed" {
		t.Fatalf("runs after retry %v", rs)
	}
}

// A project keeps the icon and color picked for it, refuses keys outside design/icons.json, and the project list
// counts its threads with a turn running (the sidebar spinner).
func TestProjectLookAndActiveWork(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	if _, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Odd", Icon: "rocket"}}); err == nil {
		t.Fatal("made a project with an unknown icon")
	}
	if _, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Odd", Color: "neon"}}); err == nil {
		t.Fatal("made a project with an unknown color")
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Jobs", Icon: "bolt", Color: "teal"}}).GetProject().GetProject()
	if pr.Icon != "bolt" || pr.Color != "teal" {
		t.Fatalf("created %q %q", pr.Icon, pr.Color)
	}
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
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
	long := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+long.Id, 30*time.Second, "first line", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Starting the long job."
	})
	if p := listed(); p.ActiveThreads != 1 {
		t.Fatalf("active threads while a turn runs: %d", p.ActiveThreads)
	}
	app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: long.Id, Action: "stop"}})
	kit.WaitIdle(t, app, pr.Id, long.Id)
	if p := listed(); p.ActiveThreads != 0 {
		t.Fatalf("active threads after the turn: %d", p.ActiveThreads)
	}
}
