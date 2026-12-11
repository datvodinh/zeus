package fleet

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const nodeCommands = `{"commands":[
 {"name":"failed_orders","description":"Orders that failed to charge","args":[{"name":"hours","type":"int","min":1,"max":200}],
  "run":["sh","-c","echo password $FAKE_DB_PASSWORD; seq 1 {{hours}}"],"secrets":["FAKE_DB_PASSWORD"],"max_rows":100},
 {"name":"refund_order","description":"Refund one order","args":[{"name":"order","type":"string","pattern":"[A-Z]-[0-9]+"}],
  "run":["echo","refunded","{{order}}"],"write":true},
 {"name":"recent_signups","args":[{"name":"days","type":"int","min":1,"max":30}],"run":["seq","1","{{days}}"]}
]}`

const dbPassword = "s3cret-db-pass"

func capCall(cmd string, args map[string]any) string {
	b, _ := json.Marshal(map[string]any{"mcp": "capability_call", "args": map[string]any{"node": "shop-db", "command": cmd, "args": args}})
	return string(b)
}

// workerNodes: one thread reads from the node and hits the argument and rate checks; another asks for a write.
func workerNodes() string {
	steps := []string{
		`{"mcp":"sessions_list","args":{"kind":"capability"}}`,
		capCall("failed_orders", map[string]any{"hours": 3}),
		capCall("failed_orders", map[string]any{"hours": 150}),
		capCall("failed_orders", map[string]any{"hours": 500}),
		capCall("failed_orders", map[string]any{"days": 2}),
		`{"mcp":"capability_call","args":{"node":"nope","command":"failed_orders","args":{"hours":1}}}`,
	}
	for range 19 {
		steps = append(steps, capCall("failed_orders", map[string]any{"hours": 1}))
	}
	steps = append(steps, `{"text":"reads done"}`)
	return `{"rules":[
 {"match":["reads"],"steps":[` + strings.Join(steps, ",") + `]},
 {"match":["refund"],"steps":[` + capCall("refund_order", map[string]any{"order": "A-17"}) + `,{"text":"refund done"}]}
]}`
}

func waitCard(t *testing.T, app *stack.App, thread string, after int) *pb.Approval {
	t.Helper()
	var ap *pb.Approval
	stack.Eventually(t, 30*time.Second, "capability card", func() bool {
		n := 0
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == thread && a.Approval.Action == "capability" {
				n++
				if n > after {
					ap = a.Approval
					return true
				}
			}
		}
		return false
	})
	return ap
}

// A capability node answers typed commands with its own credentials, found with sessions_list and called with
// capability_call. Reads run without asking; arguments are checked, output capped, the secret never comes back, calls
// are rate limited and audited. A write always asks, shows the resolved command, and never becomes an always rule.
func TestCapabilityNode(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("inbox", "fleet")
	pr := kit.NewProject(t, app, "Shop")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "shop-db", Role: "capability", Commands: nodeCommands, ExtraEnv: []string{"FAKE_DB_PASSWORD=" + dbPassword}})
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerNodes()})

	var node *pb.Machine
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "shop-db" {
			node = m
		}
	}
	if node == nil || node.Role != "capability" || len(node.Commands) != 3 || node.Commands[0].Name != "failed_orders" || !node.Commands[1].Write ||
		node.Commands[0].Returns != "rows, max 100" || node.Commands[0].Secrets[0] != "FAKE_DB_PASSWORD" {
		t.Fatalf("node %+v", node)
	}

	// 1. Reads run without asking.
	th := kit.StartThread(t, app, pr.Id, "start: reads")
	stack.Eventually(t, 60*time.Second, "reads done", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "reads done"
	})
	raw := box.Calls()
	if strings.Contains(raw, dbPassword) {
		t.Fatal("the node's secret reached the thread")
	}
	list := kit.McpResults(t, raw, "sessions_list")
	cards, _ := list[0]["sessions"].([]any)
	if len(cards) != 1 {
		t.Fatalf("capability cards %v", list[0])
	}
	card := cards[0].(map[string]any)
	cmds, _ := card["commands"].([]any)
	if card["kind"] != "capability" || card["id"] != "n_"+strings.TrimPrefix(node.Id, "m_") || card["name"] != "shop-db" || len(cmds) != 3 || card["status"] != "idle" {
		t.Fatalf("node card %v", card)
	}
	first := cmds[0].(map[string]any)
	if arg := first["args"].([]any)[0].(map[string]any); arg["name"] != "hours" || arg["type"] != "int" || arg["max"] != float64(200) {
		t.Fatalf("command card %v", first)
	}
	res := kit.McpResults(t, raw, "capability_call")
	if len(res) != 24 {
		t.Fatalf("%d capability calls", len(res))
	}
	rows := func(r map[string]any) []any { v, _ := r["rows"].([]any); return v }
	// Read: the secret is redacted; rows come back.
	if r := res[0]; r["ok"] != true || len(rows(r)) != 4 || rows(r)[0] != "password [redacted]" || rows(r)[3] != "3" || r["truncated"] != false {
		t.Fatalf("read %v", r)
	}
	// 2. The second read was capped at the command's row limit.
	if r := res[1]; r["ok"] != true || len(rows(r)) != 100 || r["truncated"] != true {
		t.Fatalf("capped read ok=%v rows=%d truncated=%v", r["ok"], len(rows(r)), r["truncated"])
	}
	// 3. Arguments are checked before anything asks or runs.
	if r := res[2]; r["ok"] != false || !strings.Contains(fmt.Sprint(r["error"]), "hours is from 1 to 200") {
		t.Fatalf("out of range %v", r)
	}
	if r := res[3]; r["ok"] != false || !strings.Contains(fmt.Sprint(r["error"]), "failed_orders has no argument days") {
		t.Fatalf("unknown argument %v", r)
	}
	// 4. An unknown node says which ones exist.
	if r := res[4]; r["ok"] != false || !strings.Contains(fmt.Sprint(r["error"]), `no capability node "nope"`) {
		t.Fatalf("unknown node %v", r)
	}
	// 5. Calls per thread are rate limited (twenty a minute).
	for i, r := range res[5:23] {
		if r["ok"] != true {
			t.Fatalf("call %d %v", i+5, r)
		}
	}
	if r := res[23]; r["is_error"] != true || !strings.Contains(fmt.Sprint(r["raw"]), "too many capability calls") {
		t.Fatalf("rate limit %v", r)
	}
	n := 0
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id && a.Approval.Action == "capability" && a.Approval.Status == "pending" {
			n++
		}
	}
	if n != 0 {
		t.Fatalf("%d read cards in one thread", n)
	}

	// 6. A write always asks and is never always-allowed.
	pth := kit.StartThread(t, app, pr.Id, "start: refund")
	wp := waitCard(t, app, pth.Id, 0)
	if !wp.Write || wp.Detail != `refund_order(order: "A-17")` || wp.NodeName != "shop-db" || !strings.Contains(strings.Join(wp.Facts, "\n"), "argv echo refunded A-17") ||
		!strings.Contains(strings.Join(wp.Facts, "\n"), "credential none") {
		t.Fatalf("write card %+v", wp)
	}
	if err := kit.Resolve(app, wp.Id, "allow", "always", nil); err == nil || !strings.Contains(err.Error(), "one call at a time") {
		t.Fatalf("always on a write: %v", err)
	}
	if err := kit.Resolve(app, wp.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	kit.WaitFinished(t, app, pth.Id, 1)
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Action == "capability" {
			t.Fatalf("saved a capability rule %+v", r)
		}
	}

	// 7. The node lists its calls, newest first; the audit log has every call and its result.
	got := app.Do(&pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: node.Id}}).GetNodeCalls().GetCalls()
	if len(got) != 20 || got[0].Call != `refund_order(order: "A-17")` || got[0].Status != "ok" || got[0].Rows != 1 || got[0].ThreadTitle != "start: refund" {
		t.Fatalf("recent calls %d %+v", len(got), got[0])
	}
	last := got[len(got)-1]
	if last.Call != "failed_orders(hours: 150)" || last.Rows != 100 || last.Thread != th.Id {
		t.Fatalf("oldest listed %+v", last)
	}
	// The project's computer audits its own calls, in its records.
	audit := b.StreamSchema("chat:"+pr.Id) + ".audit"
	audits := b.Strings(`SELECT detail::text FROM ` + audit + ` WHERE action = 'capability.call' ORDER BY id`)
	results := b.Strings(`SELECT detail::text FROM ` + audit + ` WHERE action = 'capability.result' ORDER BY id`)
	if len(audits) != 21 || len(results) != 21 {
		t.Fatalf("audit %d calls %d results", len(audits), len(results))
	}
	if !strings.Contains(audits[0], `"argv": ["sh", "-c", "echo password $FAKE_DB_PASSWORD; seq 1 3"]`) || !strings.Contains(audits[0], `"decision": "allow"`) {
		t.Fatalf("audit %s", audits[0])
	}
	if !strings.Contains(results[len(results)-1], `"status": "ok"`) {
		t.Fatalf("audit result %s", results[len(results)-1])
	}
}
