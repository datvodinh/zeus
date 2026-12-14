package chat

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// standbyPair is a broker with a project on the coordinator computer, linux-1 its standby, and the standby's copy
// current after one exchange.
func standbyPair(t *testing.T, args ...string) (b *stack.Broker, owner *stack.Browser, co *stack.Coordinator, linux *stack.Machine, cm, lm, project string) {
	t.Helper()
	b = stack.StartBroker(t, stack.Options{Args: args})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co = b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux = b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm = machineNamed(t, app, "linux-1").Id, machineNamed(t, app, stack.CoordinatorName).Id
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm}})
	app.Subscribe("chat:" + pr.Id)
	say(t, app, pr.Id, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	settledCopy(t, linux, pr.Id)
	return b, owner, co, linux, cm, lm, pr.Id
}

func say(t *testing.T, app *stack.App, project, text string) {
	t.Helper()
	stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
		_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: project, Text: text}})
		return err == nil
	})
}

// settledCopy waits until the standby's copy of the project is current (the same mark twice) and returns its mark.
func settledCopy(t *testing.T, standby *stack.Machine, project string) string {
	t.Helper()
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(standby, project)
		settled := now != "" && now == last
		last = now
		return settled
	})
	return last
}

// The time a computer was away before a broker restart counts after it: a computer last heard 90 s before the
// broker stopped is taken over once the broker has run its first minute, not two minutes after the restart. The
// SQL stands in for the 90 s, as the broker is down while it runs.
func TestAStandbyTakesOverAfterABrokerRestart(t *testing.T) {
	b, owner, co, _, cm, lm, project := standbyPair(t, "-standby-every=1s", "-standby-after=2m")
	co.Proc.Stop()
	b.Stop()
	b.SQL(`UPDATE public.machines SET last_seen = now() - interval '90 seconds' WHERE id = $1`, cm)
	b.SQL(`UPDATE public.broker_clock SET alive_at = now()`)
	b.Start()
	started := time.Now()

	app := owner.Open()
	var took time.Duration
	stack.Eventually(t, 110*time.Second, "the standby takes the project over", func() bool {
		p := projectRow(t, app, project)
		if p.CoordinatorMachine == lm && p.StandbyFor == cm {
			took = time.Since(started)
			return true
		}
		return false
	})
	if took < 50*time.Second {
		t.Fatalf("taken over %v after the restart, in the minute computers have to reconnect", took)
	}
	t.Logf("taken over %v after the restart", took)
}
