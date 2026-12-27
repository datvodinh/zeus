package chat

import (
	"math"
	"os"
	"path/filepath"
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
	app.Wait(chat, 30*time.Second, "the first host's answer", said("From the first host again."))
	back := app.Wait(chat, 30*time.Second, "return", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged().GetReason() == "back" })
	if back.GetHostChanged().GetModel() != "opus" {
		t.Fatalf("returned to %v", back.GetHostChanged())
	}
	turns := kit.Calls(c.Calls(), "turn")
	if len(turns) != 3 || turns[0]["model"] != "opus" || turns[1]["model"] != "sonnet" || turns[2]["model"] != "opus" {
		t.Fatalf("host turns %v", turns)
	}
}

// Bug (2026-12-27): the coordinator did not find the ChatGPT sign-in made in an app, though every thread ran on it, and the
// chat called that a limit. Codex is not signed in: the next agent in your order answers, and the chat says why. You sign it
// in: your next message has its answer, and the chat says that it is back.
func TestTheSignInYouMakeIsTheCoordinatorsToo(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	pr := kit.NewProject(t, app, "Sign-in")
	kit.SaveSettings(app, func(st *pb.Settings) {
		st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "codex", Model: "gpt-5.5"}, {Harness: "claude-code", Model: "opus"}}
	})
	c := b.StartCoordinator(`{"rules":[
	 {"match":["hello"],"model":"gpt-5.5","steps":[{"mcp":"post_message","args":{"text":"From Codex."}}]},
	 {"match":["hello"],"model":"opus","steps":[{"mcp":"post_message","args":{"text":"From Claude."}}]}
	]}`, "FAKE_CODEX_SIGNED_OUT=1")
	chat := "chat:" + pr.Id
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello"}})
	kit.ChatSays(t, app, pr.Id, "From Claude.")
	app.Wait(chat, 10*time.Second, "why Claude answers", func(ev *pb.StreamEvent) bool {
		return ev.GetQuietLine().GetText() == "Coordinator on Claude for now: Codex is not signed in on "+c.Name
	})

	app.Do(&pb.Request_SignInStart{SignInStart: &pb.SignInStart{Machine: machineID(t, app, c.Name), Harness: "codex"}})
	if err := os.WriteFile(filepath.Join(c.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	records := kit.SchemaOf(t, b, pr.Id)
	stack.Eventually(t, 30*time.Second, "its machine knows that Codex is signed in", func() bool {
		return b.Strings(`SELECT count(*)::text FROM ` + records + `.machines WHERE facts->'signIns' @> '[{"harness": "codex", "state": "yes"}]'`)[0] == "1"
	})
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello again"}})
	kit.ChatSays(t, app, pr.Id, "From Codex.")
	app.Wait(chat, 10*time.Second, "Codex is back", func(ev *pb.StreamEvent) bool {
		h := ev.GetHostChanged()
		return h.GetReason() == "back" && h.Harness == "codex"
	})
	for _, ev := range app.Events(chat) {
		if ev.GetHostChanged().GetReason() == "limit" {
			t.Fatal("the chat speaks of a limit, and there was none")
		}
	}
}

// On an API key a coordinator keeps to your daily limit: once its turns have cost that much the next agent in your order
// answers, and the chat says why. The apps show what it has used of that and of its other limits.
func TestACoordinatorStopsAtTheDailyLimitOfItsKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	pr := kit.NewProject(t, app, "Daily limit")
	kit.SaveSettings(app, func(st *pb.Settings) {
		st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus"}, {Harness: "codex", Model: "gpt-5.5"}}
		st.DailySpendCapUsd = 0.01
	})
	b.StartCoordinator(`{"rules":[
	 {"match":["hello"],"model":"opus","steps":[{"usage":0.4},{"mcp":"post_message","args":{"text":"From Claude."}}]},
	 {"match":["hello"],"model":"gpt-5.5","steps":[{"mcp":"post_message","args":{"text":"From Codex."}}]}
	]}`, "ANTHROPIC_API_KEY=sk-ant-e2e-daily-limit-0001")
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello"}})
	kit.ChatSays(t, app, pr.Id, "From Claude.")
	app.Wait("fleet", 20*time.Second, "what its turn has cost, and how full its limit is", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage().GetUsage()
		return u.GetLogin() == "claude-code:api_key" && u.SpendTodayUsd > 0.009 && math.Abs(u.Utilization-0.4) < 0.01
	})
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello again"}})
	kit.ChatSays(t, app, pr.Id, "From Codex.")
	app.Wait("chat:"+pr.Id, 10*time.Second, "why Codex answers", func(ev *pb.StreamEvent) bool {
		return ev.GetQuietLine().GetText() == "Coordinator on Codex for now: Claude's API key has reached its daily limit"
	})
}
