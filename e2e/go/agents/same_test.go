package agents

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A program that goes on is told the talk so far, so the rule for a later message stands before the one for an earlier.
const workerSame = `{"rules":[
 {"match":["And a second line."],"steps":[
   {"tool":"Edit","input":{"file_path":"hello.txt","old_string":"hi","new_string":"hi\nyou"}},
   {"text":"Added it."}]},
 {"match":["start: whole"],"steps":[
   {"usage":0.4},{"sleep_ms":500},
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"now"},{"text":"Check it","state":"todo"}]}},
   {"think":"I will write the file."},
   {"text":"I write it now."},
   {"tool":"Write","input":{"file_path":"hello.txt","content":"hi"}},
   {"tool":"Bash","input":{"command":"cat hello.txt","description":"Show the file"}},
   {"tool":"Bash","input":{"command":"echo no >&2; exit 3","description":"Fail"}},
   {"todo":[{"content":"Write it","status":"completed"}]},
   {"mcp":"message_coordinator","args":{"text":"The file is there."}},
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"done"},{"text":"Check it","state":"done"}]}},
   {"mcp":"report_output","args":{"kind":"pr","name":"#1 hello.txt","url":"https://example.com/acme/web/pull/1"}},
   {"text":"Wrote hello.txt with hi in it."}]},

 {"match":["And this too."],"steps":[{"text":"Did that too."}]},
 {"match":["start: interrupted"],"steps":[{"text":"On it."},{"sleep_ms":1500},{"text":"That was the first."}]},

 {"match":["Another way, please."],"steps":[{"text":"Did it another way."}]},
 {"match":["start: stopped"],"steps":[{"text":"This takes long."},{"sleep_ms":60000},{"text":"never"}]},

 {"match":["start: broken","stopped"],"steps":[{"text":"Back on it."}]},
 {"match":["start: broken"],"steps":[{"text":"I try."},{"error":"The model is overloaded."}]},

 {"match":["start: asked"],"steps":[
   {"text":"One question."},{"sleep_ms":300},{"mcp":"ask_user","args":{"questions":[{"question":"Which currency?","options":["EUR","USD"]}]}},{"text":"Thanks."}]},

 {"match":["start: allowed"],"steps":[
   {"text":"I push."},{"sleep_ms":300},{"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push"}},{"text":"Pushed."}]},

 {"match":["start: paused","stopped"],"steps":[{"text":"The second half."}]},
 {"match":["start: paused"],"steps":[{"text":"The first half."},{"sleep_ms":60000},{"text":"never"}]},

 {"match":["start: limited","stopped"],"steps":[{"text":"After the reset."}]},
 {"match":["start: limited"],"steps":[{"usage":0.97},{"text":"Before the reset."},{"sleep_ms":300},{"limit":true}]},

 {"match":["Who are you now?"],"steps":[{"text":"Another agent."}]},
 {"match":["start: another agent"],"steps":[{"text":"Did it."}]},

 {"match":["start: handed over","stopped"],"steps":[{"text":"Finished on the new agent."}]},
 {"match":["start: handed over"],"steps":[{"text":"Halfway."},{"sleep_ms":60000},{"text":"never"}]},

 {"match":["Which model?"],"steps":[{"text":"Another model."}]},
 {"match":["start: another model"],"steps":[{"text":"Did it."}]},

 {"match":["One more thing."],"steps":[{"text":"That opened it too."}]},
 {"match":["Now, please."],"steps":[{"text":"Opened again."}]},
 {"match":["start: resolved"],"steps":[{"text":"Did it."}]}
]}`

// person does things in an app with one thread.
type person struct {
	t       *testing.T
	app     *stack.App
	project string
	thread  string
}

func (p *person) sends(text string) {
	p.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: p.thread, Text: text}})
}

func (p *person) does(action string) {
	p.app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: p.thread, Action: action}})
}

func (p *person) picks(harness, model string) {
	p.app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: p.thread, Harness: harness, Model: model}})
}

func (p *person) reads(text string) {
	p.t.Helper()
	p.app.Wait("thread:"+p.thread, 30*time.Second, text, func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage().GetText() == text })
}

func (p *person) sees(state string) {
	p.t.Helper()
	kit.WaitState(p.t, p.app, p.project, p.thread, state)
}
func (p *person) waits(turns int) { p.t.Helper(); kit.WaitFinished(p.t, p.app, p.thread, turns) }

// leaves waits until the apps show that each of the thread's programs has ended, some time after its last turn.
func (p *person) leaves() {
	p.t.Helper()
	stack.Eventually(p.t, 20*time.Second, "its runs are over", func() bool {
		for _, ev := range p.app.Latest("thread:"+p.thread, func(ev *pb.StreamEvent) bool { return ev.GetRunPlaced() != nil }) {
			if s := ev.GetRunPlaced().Run.State; s != "finished" && s != "failed" {
				return false
			}
		}
		return true
	})
}

// saved waits until the apps know what the thread has changed: its work is saved a moment after the turn's end.
func (p *person) saved() {
	p.t.Helper()
	p.app.Wait("thread:"+p.thread, 30*time.Second, "what it has changed", func(ev *pb.StreamEvent) bool {
		return ev.GetThreadState().GetThread().GetChanges().GetFiles() > 0
	})
}

// heard waits until the coordinator is done with so many things. What it does goes on beside what the person does.
func (p *person) heard(things int) {
	p.t.Helper()
	stack.Eventually(p.t, 20*time.Second, "the coordinator is done with it", func() bool {
		ends := p.app.Latest("chat:"+p.project, func(ev *pb.StreamEvent) bool { return ev.GetTurnEnd() != nil })
		return len(ends) >= things
	})
}

// flows are what people do with a thread, by its title.
var flows = []struct {
	title string
	do    func(p *person)
}{
	{"whole", func(p *person) { p.waits(1); p.saved(); p.sends("And a second line."); p.waits(2) }},
	{"interrupted", func(p *person) { p.reads("On it."); p.sends("And this too."); p.reads("Did that too."); p.waits(1) }},
	{"stopped", func(p *person) {
		p.reads("This takes long.")
		p.does("stop")
		p.waits(1)
		p.sends("Another way, please.")
		p.waits(2)
	}},
	{"broken", func(p *person) { p.sees("failed"); p.leaves(); p.does("retry"); p.waits(2) }},
	{"asked", func(p *person) {
		q := kit.WaitQuestion(p.t, p.app, "inbox", "what it asks", func(q *pb.Question) bool { return q.Thread == p.thread })
		p.heard(2)
		if err := kit.Answer(p.app, q.Id, "inbox", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
			p.t.Fatal(err)
		}
		p.waits(1)
	}},
	{"allowed", func(p *person) {
		a := kit.AskedFor(p.t, p.app, &pb.Thread{Id: p.thread})
		p.sees("needs_you")
		p.heard(2)
		if err := kit.Resolve(p.app, a.GetId(), "allow", "once", nil); err != nil {
			p.t.Fatal(err)
		}
		p.waits(1)
	}},
	{"paused", func(p *person) {
		p.reads("The first half.")
		p.does("pause")
		p.sees("paused")
		p.does("resume")
		p.waits(1)
	}},
	{"limited", func(p *person) { p.sees("paused"); p.waits(1) }},
	{"another agent", func(p *person) { p.waits(1); p.picks("codex", ""); p.sends("Who are you now?"); p.waits(2) }},
	{"handed over", func(p *person) { p.reads("Halfway."); p.picks("codex", ""); p.waits(1) }},
	{"another model", func(p *person) { p.waits(1); p.picks("", "opus"); p.sends("Which model?"); p.waits(2) }},
	{"resolved", func(p *person) {
		p.waits(1)
		p.does("resolve")
		p.sees("done")
		p.does("reopen")
		p.sends("Now, please.")
		p.waits(2)
		p.does("resolve")
		p.sees("done")
		p.sends("One more thing.")
		p.waits(3)
	}},
}

// unlike is what differs between two threads that do the same: ids, the names of test repositories and folders, times.
var unlike = regexp.MustCompile(`\b[a-z]{1,3}_[0-9a-z]{16}\b|\bproject-[0-9a-f]{6}\b|/tmp/[^"]*/work/|\b\d\d:\d\d\b`)

// timeless takes the times out of an event.
func timeless(v any) {
	switch v := v.(type) {
	case map[string]any:
		maps.DeleteFunc(v, func(name string, _ any) bool { return strings.HasSuffix(name, "Ms") })
		for _, in := range v {
			timeless(in)
		}
	case []any:
		for _, in := range v {
			timeless(in)
		}
	}
}

// seen is what an app shows of a stream in the end, in order, and every state that a thread went through on the way.
func seen(evs []*pb.StreamEvent) (out []string) {
	f := kit.Fold(evs)
	var marks []string
	for _, k := range f.Order {
		ev := proto.CloneOf(f.Items[k])
		ev.Id, ev.Seq, ev.Turn = "", 0, ""
		var v any
		b, _ := protojson.Marshal(ev)
		_ = json.Unmarshal(b, &v)
		timeless(v)
		b, _ = json.Marshal(v)
		if line := unlike.ReplaceAllString(string(b), "_"); ev.GetSessionState() == nil {
			out = append(out, line)
		} else { // the coordinator can begin its next turn beside what the person does
			marks = append(marks, line)
		}
	}
	var states []string
	for _, ev := range evs {
		// A thread that was just made can have its run before the apps hear of its state for the first time.
		if th := ev.GetThreadState().GetThread(); th != nil && (th.Active || len(states) > 0) {
			states = append(states, fmt.Sprintf("%s, in a turn: %v, %q, %q", th.State, th.Active, unlike.ReplaceAllString(th.Reason, "_"), th.Fix))
		}
	}
	return slices.Concat(out, marks, slices.Compact(states))
}

// lives has people do all of that with the threads of one core, and says what the apps showed them.
func lives(t *testing.T, core string) map[string][]string {
	env := "AGENT_CORE=" + core
	b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute, Env: []string{env}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	b.StartCoordinator(kit.CoordStart, env)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerSame, Idle: 2 * time.Second, ExtraEnv: []string{env, "FAKE_RESET_S=5"}})
	of := map[string]string{}
	var all []*person
	for _, f := range flows {
		pr := kit.NewProject(t, app, "Same")
		p := &person{t, app, pr.Id, kit.StartThread(t, app, pr.Id, "start: "+f.title).Id}
		f.do(p)
		all = append(all, p)
		of["the thread "+f.title], of["the chat of "+f.title] = "thread:"+p.thread, "chat:"+p.project
	}
	for _, p := range all {
		p.leaves()
	}
	count := func() (n int) {
		for _, s := range of {
			n += len(app.Events(s))
		}
		return n
	}
	for n := -1; n != count(); time.Sleep(time.Second) {
		n = count()
	}
	out := map[string][]string{}
	for what, s := range of {
		out[what] = seen(app.Events(s))
	}
	return out
}

// Whatever people do with a thread, the apps show the same on both cores.
func TestTheAppsSeeTheSame(t *testing.T) {
	var shown [2]map[string][]string
	t.Run("core", func(t *testing.T) {
		for core := range shown {
			t.Run(strconv.Itoa(core), func(t *testing.T) { t.Parallel(); shown[core] = lives(t, strconv.Itoa(core)) })
		}
	})
	for what, was := range shown[0] {
		if is := shown[1][what]; !slices.Equal(was, is) {
			t.Errorf("%s was\n%s\nand is\n%s", what, strings.Join(was, "\n"), strings.Join(is, "\n"))
		}
	}
}
