package desktops

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

const theNewCore = "AGENT_CORE=1"

// looksAndTypes has the computer-use agent look at the screen, and what happens happens while its model thinks about what
// it sees. It wants "hello" typed then. asked are the requests that the model had in the end.
func looksAndTypes(t *testing.T, happens func(desk *stack.Machine, answers func())) (asked []map[string]any) {
	api := newFakeMessages(t)
	thinks, answered := make(chan struct{}), make(chan struct{})
	api.replies = []func(map[string]any) ([]map[string]any, string){
		func(map[string]any) ([]map[string]any, string) {
			return []map[string]any{{"type": "text", "text": "I look."}, toolUse("tu1", "screenshot", map[string]any{}, true)}, "tool_use"
		},
		func(map[string]any) ([]map[string]any, string) {
			close(thinks)
			<-answered
			return typeHello(), "tool_use"
		},
		func(req map[string]any) ([]map[string]any, string) {
			if lastResults(req)["tu2"] == nil {
				return typeHello(), "tool_use"
			}
			return typedIt(), "end_turn"
		},
		func(map[string]any) ([]map[string]any, string) { return typedIt(), "end_turn" },
	}
	b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute})
	_, app := b.Owner()
	b.StartCoordinator(coordComputerUse, theNewCore)
	pr := kit.NewProject(t, app, "Desk")
	desk := b.Pair(app, stack.MachineOpts{
		Name: "desk", Role: "computer",
		ExtraEnv: []string{theNewCore, "ANTHROPIC_API_KEY=sk-ant-e2e-0001", "ANTHROPIC_BASE_URL=" + api.srv.URL},
	})
	th := kit.StartThread(t, app, pr.Id, "start: say hello")
	select {
	case <-thinks:
	case <-time.After(time.Minute):
		t.Fatal("the model is not asked a second time")
	}
	happens(desk, func() { close(answered) })
	kit.WaitFinished(t, app, th.Id, 1)

	if says := app.Text("thread:" + th.Id); strings.Join(says, "|") != "I look.|I typed it." {
		t.Errorf("it says %q", says)
	}
	var steps []string
	for _, ev := range app.Events("thread:" + th.Id) {
		if s := ev.GetCuStep(); s != nil {
			steps = append(steps, s.Action)
		}
	}
	if strings.Join(steps, ",") != "screenshot,type" {
		t.Errorf("its steps are %q", steps)
	}
	if runs := kit.RunsOf(t, app, th.Id); len(runs) != 1 {
		t.Errorf("it ran %d times", len(runs))
	}
	asked, _ = api.requests()
	if last := lastResults(asked[len(asked)-1])["tu2"]; last == nil || last["is_error"] == true {
		t.Errorf("what it typed came to %v", last)
	}
	return asked
}

func typeHello() []map[string]any {
	return []map[string]any{toolUse("tu2", "type", map[string]any{"text": "hello"}, true)}
}

func typedIt() []map[string]any { return []map[string]any{{"type": "text", "text": "I typed it."}} }

// The computer-use agent outlives its computer's daemon as every other agent does. Its model answers while there is no
// daemon, and the step that this asks for is taken once the next one is there.
func TestTheComputerUseAgentAndARestart(t *testing.T) {
	asked := looksAndTypes(t, func(desk *stack.Machine, answers func()) {
		desk.Proc.Kill()
		answers()
		time.Sleep(time.Second)
		desk.Run()
	})
	if msgs, _ := asked[len(asked)-1]["messages"].([]any); len(asked) != 3 || len(msgs) != 5 {
		t.Errorf("its model is asked %d times, and hears %d messages at last", len(asked), len(msgs))
	}
}

// Without its program the next one goes on in the same session, and is told why.
func TestTheComputerUseAgentAndAPowerCut(t *testing.T) {
	asked := looksAndTypes(t, func(desk *stack.Machine, answers func()) {
		desk.PowerCut()
		answers()
		desk.Run()
	})
	msgs, _ := asked[2]["messages"].([]any)
	if len(asked) != 4 || len(msgs) != 4 {
		t.Fatalf("its model is asked %d times, and hears %d messages the third time", len(asked), len(msgs))
	}
	if last := fmt.Sprint(msgs[3]); !strings.Contains(last, "<app-note>") || !strings.Contains(last, "start: say hello") {
		t.Errorf("it is told %s", last)
	}
}
