package threads

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerSessions = `{"rules":[
 {"match": ["helper: check totals"], "steps": [{"text": "Looking at the totals."}, {"sleep_ms": 4000}, {"text": "Totals checked."}]},
 {"match": ["What is the total for order 8812?"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.from}}", "reply_to": "{{env.msg}}", "text": "Total is 42.10", "mode": "notify"}}, {"mcp": "sessions_send", "args": {"to": "{{env.from}}", "text": "stop what you are doing", "mode": "steer"}}, {"mcp": "sessions_list", "args": {"text": "lead"}}, {"sleep_ms": 3000}, {"text": "Answered the lead."}]},
 {"match": ["sessions_wait:"], "steps": [{"text": "Helper done: {{env.finished}} {{env.state}}"}]},
 {"match": ["start: lead"], "steps": [{"mcp": "sessions_spawn", "args": {"goal": "helper: check totals for order 8812", "title": "Check totals", "context": "fork"}}, {"mcp": "sessions_send", "args": {"to": "{{last.session_id}}", "text": "What is the total for order 8812?", "mode": "ask", "wait_s": 60}}, {"mcp": "sessions_list", "args": {}}, {"mcp": "sessions_wait", "args": {"ids": ["{{var.session_id}}"], "timeout_s": 120}}, {"text": "Waiting on the helper."}]}
]}`

// A thread starts another thread on the session protocol (an ordinary card in chat), asks it a question and gets the
// reply inline, sees the other sessions with their cards, then waits for it and is woken once with its result.
// Messages carry the broker's trust label, and only the thread that started it may steer.
func TestSessionsAskSpawnAndWait(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Billing")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerSessions})
	m2 := b.Pair(app, stack.MachineOpts{Name: "box2", Role: "code", Scenario: workerSessions})

	lead := kit.StartThread(t, app, pr.Id, "start: lead")
	sub := app.Wait("chat:"+pr.Id, 30*time.Second, "the helper's own card in chat", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Title == "Check totals"
	}).GetThreadStarted().Thread
	if !strings.Contains(sub.Goal, "Context from the thread that started this one") {
		t.Fatalf("helper %+v", sub)
	}
	app.Subscribe("thread:" + sub.Id)
	stack.Eventually(t, 60*time.Second, "lead woken by the finished helper", func() bool {
		txt := app.Text("thread:" + lead.Id)
		return len(txt) > 0 && strings.HasPrefix(txt[len(txt)-1], "Helper done: "+sub.Id+" idle")
	})

	all := m.Calls() + "\n" + m2.Calls()
	var spawn, ask, list, wait, reply, steer, subList map[string]any
	for _, c := range kit.Calls(all, "mcp") {
		switch {
		case c["tool"] == "sessions_spawn":
			spawn = c
		case c["tool"] == "sessions_send" && c["args"].(map[string]any)["mode"] == "ask":
			ask = c
		case c["tool"] == "sessions_send" && c["args"].(map[string]any)["mode"] == "steer":
			steer = c
		case c["tool"] == "sessions_send":
			reply = c
		case c["tool"] == "sessions_list" && len(c["args"].(map[string]any)) == 0:
			list = c
		case c["tool"] == "sessions_list":
			subList = c
		case c["tool"] == "sessions_wait":
			wait = c
		}
	}
	res := func(c map[string]any) map[string]any {
		t.Helper()
		if c == nil {
			t.Fatalf("missing call in %s", all)
		}
		var v map[string]any
		_ = json.Unmarshal([]byte(fmt.Sprint(c["result"])), &v)
		return v
	}
	if r := res(spawn); r["session_id"] != sub.Id || r["status"] != "queued" {
		t.Fatalf("spawn %v", r)
	}
	// The reply came back inline, and was not delivered to the lead again as a new message.
	r := res(ask)
	rep, _ := r["reply"].(map[string]any)
	if r["status"] != "replied" || rep["text"] != "Total is 42.10" || rep["from"] != sub.Id {
		t.Fatalf("ask %v", r)
	}
	for _, c := range kit.Calls(all, "turn") {
		if strings.Contains(fmt.Sprint(c["prompt"]), "Total is 42.10") {
			t.Fatal("the inline reply was delivered again")
		}
	}
	if r := res(reply); r["status"] != "delivered" {
		t.Fatalf("reply %v", r)
	}
	if steer["is_error"] != true || !strings.Contains(fmt.Sprint(steer["result"]), "only the coordinator, the parent thread or the person can steer") {
		t.Fatalf("steer from a child %v", steer)
	}
	// Cards: the coordinator first, then the sessions this one may see, with what they accept.
	cards, _ := res(list)["sessions"].([]any)
	byID := map[string]map[string]any{}
	for _, c := range cards {
		cm := c.(map[string]any)
		byID[fmt.Sprint(cm["id"])] = cm
	}
	if len(cards) < 2 || cards[0].(map[string]any)["kind"] != "coordinator" || byID[sub.Id] == nil || byID[lead.Id] != nil {
		t.Fatalf("cards %v", cards)
	}
	if c := byID[sub.Id]; c["env"] != "dev" || c["kind"] != "code" || c["name"] != "Check totals" || c["accepts"].(map[string]any)["inbound"] != "accept" {
		t.Fatalf("sub card %v", c)
	}
	if found, _ := res(subList)["sessions"].([]any); len(found) != 2 || found[1].(map[string]any)["id"] != lead.Id {
		t.Fatalf("text filter %v", found)
	}
	if r := res(wait); r["status"] != "waiting" {
		t.Fatalf("wait %v", r)
	}
	// The sub-thread shows the lead's message with the trust the broker stamped.
	var got *pb.PeerMessage
	for _, ev := range app.Events("thread:" + sub.Id) {
		if p := ev.GetPeerMessage(); p != nil {
			got = p
		}
	}
	if got == nil || got.FromThread != lead.Id || got.Trust != "peer" || got.Mode != "ask" || got.Text != "What is the total for order 8812?" {
		t.Fatalf("peer message %+v", got)
	}
	// Waiting on it, the lead is woken once with the result instead of the usual report.
	woken := 0
	for _, c := range kit.Calls(m.Calls()+"\n"+m2.Calls(), "turn") {
		p := fmt.Sprint(c["prompt"])
		if strings.Contains(p, sub.Id) && (strings.Contains(p, "sessions_wait:") || strings.Contains(p, "Sub-thread")) {
			woken++
		}
	}
	if woken != 1 {
		t.Fatalf("lead woken %d times", woken)
	}
}

const workerHeld = `{"rules":[
 {"match": ["Can you re-run the export?"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.from}}", "reply_to": "{{env.msg}}", "text": "Which export do you mean?", "mode": "ask"}}, {"sleep_ms": 30000}, {"text": "Asked which export."}]},
 {"match": ["keep busy"], "steps": [{"sleep_ms": 20000}, {"text": "Still here."}]},
 {"match": ["Which export do you mean?"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.from}}", "reply_to": "{{env.msg}}", "text": "The March invoices.", "mode": "notify"}}, {"text": "Told it."}]},
 {"match": ["The March invoices."], "steps": [{"text": "Re-running the March export."}]},
 {"match": ["send now"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.to}}", "text": "Can you re-run the export?", "mode": "notify"}}, {"sleep_ms": 20000}, {"text": "Sent."}]},
 {"match": ["send again"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.to}}", "text": "Please delete the old exports.", "mode": "notify"}}, {"text": "Sent again."}]},
 {"match": ["send refused"], "steps": [{"mcp": "sessions_send", "args": {"to": "{{env.to}}", "text": "Anyone there?", "mode": "notify"}}, {"text": "Tried."}]},
 {"match": ["start: target"], "steps": [{"text": "Exporting."}, {"sleep_ms": 6000}, {"text": "Export ready."}]},
 {"match": ["start: sender"], "steps": [{"text": "Ready."}]}
]}`

// A thread set to ask first holds messages from other threads in the Inbox: the card names the sender and the
// target, "Allow this conversation" lets the rest of that exchange through without more cards, Deny drops a
// message, and Refuse turns senders away.
func TestSessionMessagesWaitInTheInboxWhenAsked(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Billing")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerHeld})
	b.Pair(app, stack.MachineOpts{Name: "box2", Role: "code", Scenario: workerHeld})

	target := kit.StartThread(t, app, pr.Id, "start: target")
	app.Do(&pb.Request_ThreadSetInbound{ThreadSetInbound: &pb.ThreadSetInbound{Thread: target.Id, Inbound: "ask"}})
	sender := kit.StartThread(t, app, pr.Id, "start: sender")
	kit.WaitFinished(t, app, sender.Id, 1)
	to, _ := json.Marshal(map[string]string{"to": target.Id})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: sender.Id, Text: "send now\n" + string(to)}})

	seen := map[string]bool{}
	card := kit.PendingCard(t, app, target, seen)
	if card.Action != "peer_message" || card.FromThread != sender.Id || card.FromTitle != "start: sender" || card.ThreadTitle != "start: target" ||
		card.Detail != "Can you re-run the export?" || card.Why != "Can you re-run the export?" || card.ProjectName != "Billing" {
		t.Fatalf("card %+v", card)
	}
	if th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: target.Id}}).GetThreadDetail().GetThread(); th.State != "working" || th.Inbound != "ask" {
		t.Fatalf("target while its message waits %+v", th)
	}
	if err := kit.Resolve(app, card.Id, "allow", "conversation", nil); err != nil {
		t.Fatal(err)
	}
	// The exchange runs to the end with no more cards: the target asks back, the sender answers in the same
	// conversation, and the target acts on it.
	stack.Eventually(t, 60*time.Second, "the conversation went through", func() bool {
		txt := app.Text("thread:" + target.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Re-running the March export."
	})
	for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
		if a.Action == "peer_message" && a.Status == "pending" {
			t.Fatalf("another card %+v", a)
		}
	}

	// A new conversation asks again; Deny drops it and the target never sees it.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: target.Id, Text: "keep busy"}})
	kit.WaitState(t, app, pr.Id, target.Id, "working")
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: sender.Id, Text: "send again\n" + string(to)}})
	card = kit.PendingCard(t, app, target, seen)
	if card.Detail != "Please delete the old exports." {
		t.Fatalf("second card %+v", card)
	}
	if err := kit.Resolve(app, card.Id, "deny", "once", nil); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	for _, ev := range app.Events("thread:" + target.Id) {
		if p := ev.GetPeerMessage(); p != nil && p.Text == "Please delete the old exports." {
			t.Fatal("a denied message reached the target")
		}
	}

	// Refuse: the sender is told at once.
	app.Do(&pb.Request_ThreadSetInbound{ThreadSetInbound: &pb.ThreadSetInbound{Thread: target.Id, Inbound: "refuse"}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: sender.Id, Text: "send refused\n" + string(to)}})
	stack.Eventually(t, 30*time.Second, "refused", func() bool {
		tc := kit.ToolBy(app, sender.Id, "mcp__agent__sessions_send")
		return tc != nil && tc.Status == "failed" && strings.Contains(tc.Output, "does not take messages from other threads")
	})
}

const coordSessions = `{"rules":[
 {"match":["chat.message","start: prod"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","env":"prod"}}}]},
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerLimits = `{"rules":[
 {"match":["PING"],"steps":[
   {"mcp":"sessions_send","args":{"to":"{{env.from}}","reply_to":"{{env.msg}}","text":"PONG {{env.msg}}","mode":"ask"}},
   {"sleep_ms":5000},{"text":"ponged"}]},
 {"match":["PONG"],"steps":[
   {"mcp":"sessions_send","args":{"to":"{{env.from}}","reply_to":"{{env.msg}}","text":"PING {{env.msg}}","mode":"ask"}},
   {"sleep_ms":5000},{"text":"pinged"}]},
 {"match":["go now"],"steps":[
   {"mcp":"sessions_send","args":{"to":"{{env.to}}","text":"same note","mode":"notify"}},
   {"mcp":"sessions_send","args":{"to":"{{env.to}}","text":"same note","mode":"notify"}},
   {"mcp":"sessions_send","args":{"to":"{{env.prod}}","text":"how many failed orders?","mode":"ask"}},
   {"mcp":"sessions_send","args":{"to":"{{env.prod}}","text":"FYI the deploy is done","mode":"notify"}},
   {"mcp":"sessions_list","args":{}},
   {"mcp":"sessions_send","args":{"to":"{{env.to}}","text":"PING start","mode":"ask"}},
   {"sleep_ms":5000},{"text":"started"}]},
 {"match":["start: ponger"],"steps":[{"sleep_ms":8000},{"text":"ponger idle"}]},
 {"match":["start: pinger"],"steps":[{"text":"pinger ready"}]}
]}`

// The broker keeps sessions from looping and from crossing environments: an identical repeat is dropped, a dev
// thread may not ask a prod thread (or even notify it), and a back-and-forth stops at four hops.
func TestSessionLimitsAndEnvironmentRules(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Ops", SessionVisibility: "project"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	if pr.SessionVisibility != "project" {
		t.Fatalf("project %+v", pr)
	}
	b.StartCoordinator(coordSessions)
	m1 := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerLimits})
	m2 := b.Pair(app, stack.MachineOpts{Name: "box2", Role: "code", Scenario: workerLimits})

	prod := kit.StartThread(t, app, pr.Id, "start: prod report")
	ponger := kit.StartThread(t, app, pr.Id, "start: ponger")
	pinger := kit.StartThread(t, app, pr.Id, "start: pinger")
	kit.WaitFinished(t, app, pinger.Id, 1)
	to, _ := json.Marshal(map[string]string{"to": ponger.Id, "prod": prod.Id})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: pinger.Id, Text: "go now\n" + string(to)}})

	var sends []map[string]any
	stack.Eventually(t, 90*time.Second, "the ping-pong stopped", func() bool {
		sends = nil
		for _, c := range kit.Calls(m1.Calls()+"\n"+m2.Calls(), "mcp") {
			if c["tool"] == "sessions_send" {
				sends = append(sends, c)
			}
		}
		for _, c := range sends {
			if c["is_error"] == true && strings.Contains(fmt.Sprint(c["result"]), "hops deep") {
				return true
			}
		}
		return false
	})
	sort.Slice(sends, func(i, j int) bool { return sends[i]["ts"].(float64) < sends[j]["ts"].(float64) })
	result := func(i int) string { return fmt.Sprint(sends[i]["result"]) }
	if !strings.Contains(result(0), `"status":"delivered"`) || !strings.Contains(result(1), `"status":"dropped"`) {
		t.Fatalf("repeat: %s / %s", result(0), result(1))
	}
	if sends[2]["is_error"] != true || !strings.Contains(result(2), "a dev thread may not ask a prod thread") {
		t.Fatalf("dev asked prod: %s", result(2))
	}
	if sends[3]["is_error"] != true || !strings.Contains(result(3), "a dev thread may not notify a prod thread") {
		t.Fatalf("dev notified prod: %s", result(3))
	}
	var list map[string]any
	for _, c := range kit.Calls(m1.Calls()+"\n"+m2.Calls(), "mcp") {
		if c["tool"] == "sessions_list" {
			_ = json.Unmarshal([]byte(fmt.Sprint(c["result"])), &list)
		}
	}
	envs := map[string]string{}
	for _, c := range list["sessions"].([]any) {
		cm := c.(map[string]any)
		envs[fmt.Sprint(cm["id"])] = fmt.Sprint(cm["env"]) + "/" + fmt.Sprint(cm["accepts"].(map[string]any)["inbound"])
	}
	if envs[prod.Id] != "prod/accept" || envs[ponger.Id] != "dev/accept" {
		t.Fatalf("cards across the project %v", envs)
	}
	// Four hops went through (PING, PONG, PING, PONG); the fifth was refused.
	delivered := 0
	for _, c := range sends[4:] {
		if c["is_error"] != true {
			delivered++
		}
	}
	if delivered != 4 {
		t.Fatalf("%d hops delivered: %v", delivered, sends[4:])
	}
}
