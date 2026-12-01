package onhost

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Bug: an app that began to follow a chat while the computer that keeps it was away (off, or still connecting after
// the broker came back) got nothing, and still nothing once the computer was back: the first read of the stream
// failed and the app's place on it was given up without a word (found by chat.TestDailyBrief once a project with no
// computer began to go to the first one that connects).
// Property: whenever an app starts to follow a chat, it has the whole chat once the chat's computer is connected.
func TestAChatOpenedWhileItsComputerIsAwayFillsInWhenItIsBack(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner, app := b.Owner()
	app.Subscribe("projects")
	host := b.StartCoordinator(coordStreaming)
	pr := onHost(t, app, "Launch")
	chat := "chat:" + pr.Id
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Plan the launch"}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})

	host.Proc.Stop()
	app.Wait("projects", 20*time.Second, "the project is away", func(ev *pb.StreamEvent) bool {
		p := ev.GetProjectChanged().GetProject()
		return p != nil && p.Id == pr.Id && p.CoordinatorState == "away"
	})
	later := owner.Open()
	later.Subscribe(chat)
	if got := later.Text(chat); len(got) != 0 {
		t.Fatalf("the chat while its computer is off: %q", got)
	}
	host.Run()
	stack.Eventually(t, 30*time.Second, "the chat fills in once its computer is back", func() bool {
		return slices.Contains(later.Text(chat), "Plan the launch")
	})
	// And it goes on live from there.
	later.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "And then?"}})
	stack.Eventually(t, 60*time.Second, "a new message arrives once", func() bool {
		n := 0
		for _, s := range later.Text(chat) {
			if s == "And then?" {
				n++
			}
		}
		return n == 1
	})
}
