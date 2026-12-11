package chat

import (
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The failover switches are gone (v1.67): with nothing set, the first host's limit passes the wake to the next host,
// and the first message after the limit's reset goes back to the first host.
func TestHostFailoverNeedsNoSwitch(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Failover")
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus"}, {Harness: "claude-code", Model: "sonnet"}}
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	// The rules for the second message come first: its context pack quotes the first.
	c := b.StartCoordinator(`{"rules":[
	 {"match":["after the reset"],"model":"opus","steps":[{"mcp":"post_message","args":{"text":"From the first host again."}}]},
	 {"match":["after the reset"],"model":"sonnet","steps":[{"mcp":"post_message","args":{"text":"Still on the backup."}}]},
	 {"match":["first question"],"model":"opus","steps":[{"limit":true}]},
	 {"match":["first question"],"model":"sonnet","steps":[{"mcp":"post_message","args":{"text":"From the backup."}}]}
	]}`, "FAKE_RESET_S=3")
	chat := "chat:" + pr.Id
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "first question"}})
	hc := app.Wait(chat, 30*time.Second, "failover", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged().GetReason() == "limit" }).GetHostChanged()
	if hc.Model != "sonnet" || hc.UntilMs == 0 {
		t.Fatalf("host changed %v", hc)
	}
	said := func(text string) func(*pb.StreamEvent) bool {
		return func(ev *pb.StreamEvent) bool {
			m := ev.GetChatMessage()
			return m != nil && m.Author == "coordinator" && m.Text == text
		}
	}
	app.Wait(chat, 30*time.Second, "the backup's answer", said("From the backup."))
	if wait := time.Until(time.UnixMilli(hc.UntilMs)); wait > 0 {
		time.Sleep(wait + 500*time.Millisecond)
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "after the reset"}})
	back := app.Wait(chat, 30*time.Second, "return", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged().GetReason() == "limit reset" })
	if back.GetHostChanged().GetModel() != "opus" {
		t.Fatalf("returned to %v", back.GetHostChanged())
	}
	app.Wait(chat, 30*time.Second, "the first host's answer", said("From the first host again."))
	turns := kit.Calls(c.Calls(), "turn")
	if len(turns) != 3 || turns[0]["model"] != "opus" || turns[1]["model"] != "sonnet" || turns[2]["model"] != "opus" {
		t.Fatalf("host turns %v", turns)
	}
}
