package desktops

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	"example.com/app/e2e/stack/proxy"
	pb "example.com/app/shared/gen/protocolv1"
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

// An agent's desktop is where its work stands: after a restart of its computer's daemon, or without a line for a moment,
// it is there as the agent left it, and whoever watches it goes on seeing it. Only when the computer itself went down the
// agent boots another.
func TestAnAgentsDesktopAndARestart(t *testing.T) {
	const types = `{"rules":[{"match":["start: desk"],"steps":[
		{"mcp":"computer_type","args":{"text":"what the agent typed"}},
		{"sleep_ms":5000},
		{"mcp":"computer_screenshot","args":{}},
		{"text":"Done."}]}]}`
	for name, c := range map[string]struct {
		happens func(*stack.Machine, *proxy.Proxy)
		boots   int
	}{
		"a restart": {func(m *stack.Machine, _ *proxy.Proxy) {
			m.Proc.Stop()
			m.Run()
		}, 1},
		"a power cut": {func(m *stack.Machine, _ *proxy.Proxy) {
			m.PowerCut()
			m.Run()
		}, 2},
		"no line": {func(_ *stack.Machine, line *proxy.Proxy) { line.Cut() }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sidecar, boots := filepath.Join(t.TempDir(), "sidecar"), filepath.Join(t.TempDir(), "boots")
			if err := os.WriteFile(sidecar, []byte("#!/bin/sh\necho one >> "+boots+"\nexec "+stack.FakeSidecar()+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute})
			_, app := b.Owner()
			b.StartCoordinator(kit.CoordStart, theNewCore)
			pr := kit.NewProject(t, app, "Desk")
			desk := b.Pair(app, stack.MachineOpts{
				Name: "desk", Role: "computer", Scenario: types, Sidecar: sidecar, Idle: 5 * time.Second, ExtraEnv: []string{theNewCore},
			})
			line := desk.Behind(b)
			th := kit.StartThread(t, app, pr.Id, "start: desk")
			typed := func() bool { return len(kit.Calls(desk.Calls(), "mcp")) > 0 }
			stack.Eventually(t, time.Minute, "the agent types", typed)
			id := "run:" + kit.RunsOf(t, app, th.Id)[0].Id
			app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: id, On: true}})
			stack.Eventually(t, 20*time.Second, "its desktop is seen", func() bool { return len(app.Frames()) > 1 })
			was := app.Frames()

			c.happens(desk, line)
			seen := len(app.Frames())
			stack.Eventually(t, 30*time.Second, "it is seen again as it was", func() bool {
				now, up := app.Frames(), app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{}}).GetDesktops().Desktops
				return len(now) > seen+1 && bytes.Equal(now[len(now)-1].Jpeg, was[len(was)-1].Jpeg) && len(up) == 1 && up[0].Id == id && up[0].State == "ready"
			})
			kit.WaitFinished(t, app, th.Id, 1)

			calls := kit.Calls(desk.Calls(), "mcp")
			if last := calls[len(calls)-1]; last["tool"] != "computer_screenshot" || last["is_error"] == true || last["images"] != 1.0 {
				t.Errorf("the agent looks at last, and it comes to %v", last)
			}
			if all, _ := os.ReadFile(boots); strings.Count(string(all), "one") != c.boots {
				t.Errorf("%d desktops were booted, want %d", strings.Count(string(all), "one"), c.boots)
			}
			stack.Eventually(t, 30*time.Second, "its desktop is gone with it", func() bool {
				left, _ := os.ReadDir(filepath.Join(desk.State, "desks"))
				return len(left) == 0 && len(app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{}}).GetDesktops().Desktops) == 0
			})
		})
	}
}
