package chat

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator's tools: decisions you answer in the chat, messages to threads, reading and listing threads,
// project memory that survives into the next host's context pack.
func TestCoordinatorTools(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Tools")
	chat := "chat:" + pr.Id
	c := b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","which db"],"steps":[
	   {"mcp":"request_decision","args":{"question":"Which database?","options":["Postgres","SQLite"],"recommended":0}}]},
	 {"match":["decision.answered","Postgres"],"steps":[
	   {"mcp":"memory_write","args":{"path":"stack.md","text":"Database: Postgres"}},
	   {"mcp":"start_thread","args":{"title":"Set up Postgres","goal":"Set up Postgres","needs":{"kind":"code"}}},
	   {"mcp":"message_thread","args":{"thread":"{{last.thread}}","text":"Use version 18."}},
	   {"mcp":"post_message","args":{"text":"Going with Postgres."}}]},
	 {"match":["thread.idle"],"steps":[
	   {"mcp":"list_threads","args":{}},
	   {"mcp":"read_thread","args":{"thread":"{{env.id}}"}},
	   {"mcp":"fleet","args":{}},
	   {"mcp":"usage","args":{}},
	   {"mcp":"memory_read","args":{"path":"stack.md"}},
	   {"mcp":"post_message","args":{"text":"Read it: {{last.text}}"}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)
	m := b.Pair(app, stack.MachineOpts{Name: "db-box", Role: "code", Scenario: `{"rules":[
	 {"match":["Set up Postgres"],"steps":[{"sleep_ms":800},{"text":"Postgres is set up."}]},
	 {"match":["Use version 18."],"steps":[{"text":"Using 18."}]}
	]}`})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "which db should we use"}})
	dq := kit.WaitQuestion(t, app, chat, "decision panel", func(q *pb.Question) bool { return q.From == "coordinator" })
	if dq.Items[0].Prompt != "Which database?" || len(dq.Items[0].Options) != 2 || dq.Items[0].Recommended != 0 || dq.State != "open" {
		t.Fatalf("decision %+v", dq)
	}
	if err := kit.Answer(app, dq.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{5}}); err == nil {
		t.Fatal("answer out of range accepted")
	}
	if err := kit.Answer(app, dq.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	if err := kit.Answer(app, dq.Id, "chat", &pb.QuestionAnswerItem{Chosen: []int32{1}}); err == nil {
		t.Fatal("answered twice")
	}
	kit.WaitQuestion(t, app, chat, "panel updated in place", func(q *pb.Question) bool {
		return q.Id == dq.Id && q.State == "answered" && len(q.Answers) == 1 && q.Answers[0].Chosen[0] == 0
	})
	app.Wait(chat, 30*time.Second, "reply", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Going with Postgres."
	})
	app.Wait(chat, 60*time.Second, "report with memory", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Read it: Database: Postgres"
	})
	// The chat keeps the coordinator's side of the exchange: what it sent the thread, under the thread's name.
	app.Wait(chat, 30*time.Second, "the coordinator's relay to the thread", func(ev *pb.StreamEvent) bool {
		r := ev.GetRelay()
		return r != nil && r.Thread != "" && r.ThreadTitle == "Set up Postgres" && r.Text == "Use version 18."
	})
	// Your second message queued behind the first turn, so the thread went idle once, after both.
	done := 0
	for _, call := range kit.Calls(c.Calls(), "turn") {
		if strings.Contains(call["prompt"].(string), "thread.idle") {
			done++
		}
	}
	if done != 1 {
		t.Fatalf("thread.idle woke the coordinator %d times", done)
	}
	// The worker got the coordinator's message labelled as from the coordinator.
	var sawLabel bool
	for _, tr := range kit.Calls(m.Calls(), "turn") {
		if strings.Contains(tr["prompt"].(string), "Message from the project's coordinator:\nUse version 18.") {
			sawLabel = true
		}
	}
	if !sawLabel {
		t.Fatalf("coordinator message not labelled: %s", m.Calls())
	}
	var lt, rt map[string]any
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		switch call["tool"] {
		case "list_threads":
			_ = json.Unmarshal([]byte(call["result"].(string)), &lt)
		case "read_thread":
			_ = json.Unmarshal([]byte(call["result"].(string)), &rt)
		case "fleet":
			if !strings.Contains(call["result"].(string), "db-box") {
				t.Fatalf("fleet %v", call["result"])
			}
		}
	}
	if th := lt["threads"].([]any); len(th) != 1 || th[0].(map[string]any)["title"] != "Set up Postgres" {
		t.Fatalf("list_threads %v", lt)
	}
	if msgs := rt["messages"].([]any); len(msgs) == 0 || !strings.Contains(strings.Join(anyStr(msgs), "\n"), "agent: Postgres is set up.") {
		t.Fatalf("read_thread %v", rt)
	}
	// A coordinator cannot approve: there is no approval tool, and its socket refuses app methods.
	for _, call := range kit.Calls(c.Calls(), "start") {
		if strings.Contains(call["allowed"].(string), "approv") || call["tools"] != "" {
			t.Fatalf("coordinator host tools: %v / %v", call["allowed"], call["tools"])
		}
	}
	// The host reaches the coordinator tools over streamable HTTP on localhost; without the wake's token it is refused.
	for _, call := range kit.Calls(c.Calls(), "mcp_connect") {
		if call["type"] != "http" || call["error"] != nil {
			t.Fatalf("coordinator MCP connect %v", call)
		}
	}
	probes := kit.Calls(c.Calls(), "mcp_probe")
	if len(probes) == 0 {
		t.Fatal("no MCP probe recorded")
	}
	for _, p := range probes {
		if p["status"] != float64(401) || p["local"] != true {
			t.Fatalf("MCP without the token: %v", p)
		}
	}
}

func anyStr(xs []any) []string {
	var out []string
	for _, x := range xs {
		out = append(out, x.(string))
	}
	return out
}

// Pairing can be denied, and a revoked machine is cut off and cannot reconnect.
func TestPairingDenyAndRevoke(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "stranger", Role: "code"}}).GetSetupCode()
	// One line installs the daemon and pairs it: curl … | sh on Mac and Linux, irm … | iex on Windows.
	if sc.Command != "curl -fsSL "+b.URL+"/v1/install.sh | sh -s -- "+sc.Code || !strings.Contains(sc.Code, "#") {
		t.Fatalf("setup command %q", sc.Command)
	}
	if !strings.Contains(sc.WindowsCommand, "irm "+b.URL+"/v1/install.ps1 | iex") || !strings.Contains(sc.WindowsCommand, sc.Code) {
		t.Fatalf("windows command %q", sc.WindowsCommand)
	}
	// This broker has no downloads folder, so its scripts refuse and install nothing; the fleet package runs the
	// scripts of a signed release.
	for _, f := range []string{"/v1/install.sh", "/v1/install.ps1"} {
		res, err := http.Get(b.URL + f)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "no signed release for machines; nothing was installed") || strings.Contains(string(body), "/v1/download/") {
			t.Fatalf("%s: %d %s", f, res.StatusCode, body)
		}
	}
	m := b.PairPending(stack.MachineOpts{Name: "stranger"}, sc.Code)
	var id string
	stack.Eventually(t, 20*time.Second, "pairing card", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" {
				id = a.Id
				return true
			}
		}
		return false
	})
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: id, Decision: "deny"}})
	if err := m.PairWait(20 * time.Second); err == nil {
		t.Fatal("denied pairing succeeded")
	}
	// The code is single use.
	m2 := b.PairPending(stack.MachineOpts{Name: "again"}, sc.Code)
	if err := m2.PairWait(20 * time.Second); err == nil || !strings.Contains(m2.PairOutput(), "setup code") {
		t.Fatalf("reused code: %v %s", err, m2.PairOutput())
	}
	// A fingerprint that does not match the broker is refused before anything is sent.
	sc2 := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "mitm", Role: "code"}}).GetSetupCode()
	bad := strings.Split(sc2.Code, "#")[0] + "#aaaaaaaaaaaaaaaa"
	m3 := b.PairPending(stack.MachineOpts{Name: "mitm"}, bad)
	if err := m3.PairWait(20 * time.Second); err == nil || !strings.Contains(m3.PairOutput(), "does not match") {
		t.Fatalf("bad fingerprint: %v %s", err, m3.PairOutput())
	}
	// Approve one, then revoke it: it drops offline and its next connection is refused.
	ok := b.Pair(app, stack.MachineOpts{Name: "keeper", Role: "code"})
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(t, app, "keeper"), Decision: "revoke"}})
	app.Wait("fleet", 10*time.Second, "keeper offline", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.Name == "keeper" && c.Machine.Status == "revoked" && !c.Machine.Online
	})
	time.Sleep(3 * time.Second)
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "keeper" && mc.Online {
			t.Fatal("revoked machine reconnected")
		}
	}
	_ = ok
}

func machineID(t *testing.T, app *stack.App, name string) string {
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == name {
			return mc.Id
		}
	}
	t.Fatalf("no machine %s", name)
	return ""
}

// Subscribing from a cursor replays only what you missed.
func TestSubscribeFromCursor(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Cursor")
	for i := range 5 {
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "message " + string(rune('a'+i))}})
	}
	app.Wait("chat:"+pr.Id, 10*time.Second, "five messages", func(ev *pb.StreamEvent) bool { return ev.Seq == 5 })
	late := br.Open()
	late.Do(&pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: []*pb.StreamCursor{{Stream: "chat:" + pr.Id, SinceSeq: 3}}}})
	late.Wait("chat:"+pr.Id, 10*time.Second, "replay", func(ev *pb.StreamEvent) bool { return ev.Seq == 5 })
	// The coordinator may answer meanwhile: what came after 5 is live, not replayed.
	evs := late.Events("chat:" + pr.Id)
	if len(evs) < 2 || evs[0].Seq != 4 || evs[1].Seq != 5 {
		var seqs []uint64
		for _, ev := range evs {
			seqs = append(seqs, ev.Seq)
		}
		t.Fatalf("replayed %v, want 4 and 5 first", seqs)
	}
	if _, err := late.Try(&pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: []*pb.StreamCursor{{Stream: "secrets"}}}}); err == nil {
		t.Fatal("unknown stream accepted")
	}
}
