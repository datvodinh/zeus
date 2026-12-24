package agents

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerAsks = `{"rules":[{"match":["start: currency"],"steps":[
 {"text":"Ready."},{"mcp":"ask_user","args":{"questions":[{"question":"Which currency?","options":["EUR","USD"]}]}},{"text":"Done."}]}]}`

// The project carries out what a tool was called for, and the answer is lost with the connection. The call is made again
// on the next one, and has the answer it had.
func TestAToolCallIsCarriedOutOnce(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerAsks})
	line := y.box.Behind(y.b)
	th := kit.StartThread(t, y.app, y.project, "start: currency")
	q := kit.WaitQuestion(t, y.app, "inbox", "what it asks", func(q *pb.Question) bool { return q.Thread == th.Id })
	line.Mute()
	if err := kit.Answer(y.app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	line.Cut()
	kit.WaitFinished(t, y.app, th.Id, 1)
	y.one(y.app, th, "Ready.", "Done.")
	if res := kit.McpResults(t, y.box.Calls(), "ask_user"); len(res) != 1 || !strings.Contains(res[0]["raw"].(string), `"chosen":["EUR"]`) {
		t.Errorf("the tool answered %v", res)
	}
	if again := kit.QuestionIn(y.app, "inbox", func(x *pb.Question) bool { return x.Id != q.Id }); again != nil {
		t.Errorf("it asked again: %v", again)
	}
}

const workerQuiet = `{"rules":[
 {"match":["start: quiet","stopped"],"steps":[
   {"tool":"Bash","input":{"command":"sleep 4; echo slept","description":"Sleep"}},{"text":"It went on."}]},
 {"match":["start: quiet"],"steps":[{"text":"I begin."},{"sleep_ms":60000},{"text":"never"}]}
]}`

// A program that says nothing for too long in the middle of a turn is ended, and another one goes on. A command may take
// longer than that.
func TestAProgramThatGoesQuiet(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerQuiet, ExtraEnv: []string{`DAEMON_AGENT_LIMITS={"Quiet":2000}`}})
	th := kit.StartThread(t, y.app, y.project, "start: quiet")
	kit.WaitFinished(t, y.app, th.Id, 1)
	y.one(y.app, th, "I begin.", "It went on.")
	if tc := kit.ToolBy(y.app, th.Id, "Bash"); !strings.Contains(tc.GetOutput(), "slept") {
		t.Errorf("the command is %s with %q", tc.GetStatus(), tc.GetOutput())
	}
	if n := len(y.prompts()); n != 2 {
		t.Errorf("it took %d programs", n)
	}
}

const workerNothing = `{"rules":[
 {"match":["ended with an error"],"steps":[{"text":"It is done."}]},
 {"match":["start: nothing"],"steps":[{"empty":true}]}
]}`

// A turn that ends without a word or a step is given once more. After the second the thread has failed, and Retry goes on
// with it.
func TestAnEmptyTurnFails(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerNothing})
	th := kit.StartThread(t, y.app, y.project, "start: nothing")
	kit.WaitState(t, y.app, y.project, th.Id, "failed")
	if n := len(y.prompts()); n != 2 {
		t.Errorf("it failed after %d turns", n)
	}
	y.app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "retry"}})
	y.app.Wait("thread:"+th.Id, 20*time.Second, "an answer", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	y.one(y.app, th, "It is done.")
}

const workerReads = `{"rules":[{"match":["start: busy"],"steps":[
 {"text":"I begin."},{"sleep_ms":1500},{"reads":true},{"text":"All done."}]}]}`

// Three messages come in the middle of a turn, and the program reads them there. One turn was enough for all of them, and
// the thread says that it is done.
func TestAThreadThatIsDoneSaysSo(t *testing.T) {
	y := newDurable(t, stack.MachineOpts{Scenario: workerReads})
	th := kit.StartThread(t, y.app, y.project, "start: busy")
	y.app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	for _, text := range []string{"one", "two", "three"} {
		y.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: text}})
	}
	kit.WaitFinished(t, y.app, th.Id, 1)
	time.Sleep(2 * time.Second)
	y.one(y.app, th, "I begin.", "Read: one", "Read: two", "Read: three", "All done.")
	if now := y.app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread(); now.Active || now.State != "working" {
		t.Errorf("it is %s, active %v", now.State, now.Active)
	}
}

// A project of the new core has computers with an older daemon, and a thread goes from one to the other and back. A
// project that is on the old one goes on as it did, also on a computer that could do it otherwise.
func TestBothCoresSideBySide(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second})
	_, app := b.Owner()
	b.StartCoordinator(kit.CoordStart, "AGENT_CORE=0")
	before := kit.NewProject(t, app, "Before")
	b.StartCoordinator(kit.CoordStart, stack.NewCore)
	since := kit.NewProject(t, app, "Since")
	// A message may still go to a computer that has just left, and then to the next one: runs of one core count as one.
	cores := func(th *pb.Thread) string {
		return strings.Join(slices.Compact(b.Strings(`SELECT core::text FROM `+kit.SchemaOf(t, b, th.Project)+`.runs WHERE thread_id = $1 ORDER BY created_at`, th.Id)), " ")
	}
	says := func(th *pb.Thread, text, answer, want string) {
		t.Helper()
		if text != "" {
			app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: text}})
		}
		app.Wait("thread:"+th.Id, 40*time.Second, answer, func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage().GetText() == answer })
		app.Wait("thread:"+th.Id, 20*time.Second, "its run is over", func(*pb.StreamEvent) bool {
			runs := kit.RunsOf(t, app, th.Id)
			return runs[len(runs)-1].State == "finished"
		})
		if got := cores(th); got != want {
			t.Errorf("after %q its runs had the cores %q, not %q", answer, got, want)
		}
	}
	older := b.Pair(app, stack.MachineOpts{Name: "older", Role: "code", Scenario: kit.WorkerChat, Idle: time.Second, ExtraEnv: []string{"AGENT_CORE=0"}})
	th := kit.StartThread(t, app, since.Id, "start: chat")
	says(th, "", "First turn done.", "0")
	older.Proc.Stop()
	newer := b.Pair(app, stack.MachineOpts{Name: "newer", Role: "code", Scenario: kit.WorkerChat, Idle: time.Second, ExtraEnv: []string{stack.NewCore}})
	says(th, "Can you add a second line?", "Added the second line.", "0 1")
	says(kit.StartThread(t, app, before.Id, "start: chat"), "", "First turn done.", "0")
	newer.Proc.Stop()
	older.Run()
	says(th, "one more thing", "Resumed and did one more thing.", "0 1 0")
}
