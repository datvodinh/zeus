package chat

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	"example.com/app/e2e/stack/proxy"
	pb "example.com/app/shared/gen/protocolv1"
)

// droppedScript is a coordinator whose turn on "make the report" says something, starts a thread, works a while,
// looks at the threads and says how it went; every other message gets one line.
const droppedScript = `{"rules":[
 {"match":["chat.message","make the report"],"steps":[
   {"text":"Starting the report."},
   {"mcp":"start_thread","args":{"title":"Write the report","goal":"write the report"}},
   {"sleep_ms":%d},
   {"mcp":"list_threads","args":{}},
   {"text":"The report is on its way.","chunk_ms":20}]},
 {"match":["chat.message","are you there"],"steps":[{"text":"Yes, here."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]},
 {"match":["write the report"],"steps":[{"text":"On it."}]}]}`

// A coordinator's turn lives through the loss of its computer's connection, however it is lost: what it said and
// did before is there once, it goes on and ends by itself, and the next message is answered.
func TestACoordinatorsTurnOutlivesItsConnection(t *testing.T) {
	cases := []struct {
		name string
		work time.Duration
		lose func(b *stack.Broker, p *proxy.Proxy)
	}{
		{"the line is cut", 3 * time.Second, func(_ *stack.Broker, p *proxy.Proxy) { p.Cut() }},
		{"the broker restarts", 5 * time.Second, func(b *stack.Broker, _ *proxy.Proxy) { b.Restart() }},
		{"the broker is away until after the turn", 2 * time.Second, func(b *stack.Broker, _ *proxy.Proxy) {
			b.Stop()
			time.Sleep(6 * time.Second)
			b.Start()
		}},
		{"the line is lost and nobody is told", 3 * time.Second, func(_ *stack.Broker, p *proxy.Proxy) { p.Lose() }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := stack.StartBroker(t, stack.Options{NoAutoHost: true})
			owner, app := b.Owner()
			app.Subscribe("fleet")
			m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: fmt.Sprintf(droppedScript, c.work.Milliseconds())})
			p := m.Behind(b)
			pr := onSolo(t, app)
			say(t, app, pr.Id, "make the report")
			app.Wait("chat:"+pr.Id, 30*time.Second, "the thread", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil })
			c.lose(b, p)

			later := owner.Open()
			say(t, later, pr.Id, "are you there?")
			later.Subscribe("chat:" + pr.Id)
			answered(t, later, pr.Id, "Yes, here.")
			answeredOnce(t, later, m, pr.Id)
		})
	}
}

// answeredOnce is that both messages of a droppedScript have one answer each, and all that was done for them was done
// once.
func answeredOnce(t *testing.T, app *stack.App, m *stack.Machine, project string) {
	t.Helper()
	want := []string{"make the report", "Starting the report.", "The report is on its way.", "are you there?", "Yes, here."}
	got := spoken(app, project)
	// Your second message may come before the turn that was running says its last.
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the chat has %q, want each of %q once", got, want)
	}
	if n := len(started(app, project)); n != 1 {
		t.Errorf("%d threads started, want 1", n)
	}
	turns := 0
	for _, call := range kit.Calls(m.Calls(), "turn") {
		if strings.Contains(fmt.Sprint(call["prompt"]), "make the report") && strings.Contains(fmt.Sprint(call["prompt"]), "chat.message") {
			turns++
		}
	}
	if turns != 1 {
		t.Errorf("the coordinator took your message up %d times, want once", turns)
	}
}

// started are the threads that a project's chat shows as started.
func started(app *stack.App, project string) []string {
	var out []string
	for _, ev := range app.Events("chat:" + project) {
		if s := ev.GetThreadStarted(); s != nil && !slices.Contains(out, s.Thread.Id) {
			out = append(out, s.Thread.Id)
		}
	}
	return out
}

// Apps that ask about a project while its computer is away are told so at once, and the ones that ask in the very
// moment it is back get their answers.
func TestAnAppIsAnsweredTheMomentItsComputerIsBack(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{NoAutoHost: true})
	_, app := b.Owner()
	app.Subscribe("fleet")
	p := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code"}).Behind(b)
	pr := onSolo(t, app)
	offline := func() (n int) {
		for _, ev := range app.Events("fleet") {
			if ev.Kind == "computer.offline" {
				n++
			}
		}
		return n
	}
	// The computer waits 1, 2 and 4 seconds before it connects again.
	for range 3 {
		was := offline()
		p.Cut()
		stack.Eventually(t, 10*time.Second, "the broker to know that the computer is away", func() bool { return offline() > was })
		slowest := make(chan time.Duration, 8)
		for range 8 {
			go func() {
				var most time.Duration
				for answers := 0; answers < 20; {
					from := time.Now()
					if _, err := app.Try(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: pr.Id}}); err == nil {
						answers++
					}
					most = max(most, time.Since(from))
				}
				slowest <- most
			}()
		}
		for range 8 {
			if took := <-slowest; took > 5*time.Second {
				t.Errorf("an app waited %v for an answer about a project whose computer was coming back", took.Round(time.Millisecond))
			}
		}
	}
}

// onSolo makes a project whose records and coordinator are on the computer solo.
func onSolo(t *testing.T, app *stack.App) *pb.Project {
	t.Helper()
	var pr *pb.Project
	stack.Eventually(t, 60*time.Second, "a project on solo", func() bool {
		res, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{
			Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Solo", CoordinatorMachine: machineID(t, app, "solo"),
		}})
		pr = res.GetProject().GetProject()
		return err == nil && pr != nil
	})
	app.Subscribe("chat:" + pr.Id)
	return pr
}

// spoken is what the chat's messages say, folded, in order.
func spoken(app *stack.App, project string) []string {
	var out []string
	chat := kit.Fold(app.Events("chat:" + project))
	for _, id := range chat.Order {
		if m := chat.Items[id].GetChatMessage(); m != nil {
			out = append(out, m.Text)
		}
	}
	return out
}
