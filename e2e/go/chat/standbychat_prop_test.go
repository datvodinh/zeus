package chat

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Bug: an app that began to follow a chat while the chat's computer was away got nothing when the project's standby
// took it over: the app's place on the stream waited for the computer that was gone (found by the web test of the
// standby, where the page is opened before the takeover).
// Property: whenever a project comes to run on another computer, every app that follows its chat has the whole chat
// from that computer, and what is said next arrives once, also for an app that followed the chat from the start.
func TestAChatFollowedWhileItsComputerIsAwayFillsInFromTheStandby(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-standby-after=3s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "First"}})
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(linux, pr.Id)
		settled := now != "" && now == last
		last = now
		return settled
	})

	co.Proc.Stop()
	waitRow(t, app, pr.Id, "the project is away", func(p *pb.Project) bool { return p.CoordinatorState == "away" || p.StandbyFor != "" })
	later := owner.Open()
	later.Subscribe(chat)
	waitRow(t, app, pr.Id, "the project runs on its standby", func(p *pb.Project) bool { return p.CoordinatorState == "standby" })
	stack.Eventually(t, 30*time.Second, "the chat fills in from the standby", func() bool {
		return slices.Contains(later.Text(chat), "First")
	})
	stack.Eventually(t, 60*time.Second, "send", func() bool {
		_, err := later.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Second"}})
		return err == nil
	})
	for name, a := range map[string]*stack.App{"opened while away": later, "open from the start": app} {
		stack.Eventually(t, 60*time.Second, "what is said next arrives once: "+name, func() bool {
			got := a.Text(chat)
			count := func(s string) int {
				n := 0
				for _, g := range got {
					if g == s {
						n++
					}
				}
				return n
			}
			return count("Second") == 1 && count("Hello from linux-1.") == 1 && count("First") == 1
		})
	}
}
