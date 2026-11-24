package e2e

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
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
	b, _ := json.Marshal(map[string]any{"mcp": "capability_call", "args": map[string]any{"node": "prod-db", "command": cmd, "args": args}})
	return string(b)
}

// workerNodes: a dev thread reads from the prod node (asked once per command in the thread), hits the argument,
// environment and rate checks; a prod thread asks for a write.
func workerNodes() string {
	steps := []string{
		`{"mcp":"sessions_list","args":{"kind":"capability"}}`,
		capCall("failed_orders", map[string]any{"hours": 3}),
		capCall("failed_orders", map[string]any{"hours": 150}),
		capCall("failed_orders", map[string]any{"hours": 500}),
		capCall("failed_orders", map[string]any{"days": 2}),
		capCall("refund_order", map[string]any{"order": "A-1"}),
		`{"mcp":"capability_call","args":{"node":"nope","command":"failed_orders","args":{"hours":1}}}`,
	}
	for range 19 {
		steps = append(steps, capCall("failed_orders", map[string]any{"hours": 1}))
	}
	steps = append(steps, `{"text":"dev reads done"}`)
	return `{"rules":[
 {"match":["dev reads"],"steps":[` + strings.Join(steps, ",") + `]},
 {"match":["prod refund"],"steps":[` + capCall("refund_order", map[string]any{"order": "A-17"}) + `,{"text":"refund done"}]}
]}`
}

func mcpResults(t *testing.T, raw, tool string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, c := range calls(raw, "mcp") {
		if c["tool"] != tool {
			continue
		}
		var v map[string]any
		_ = json.Unmarshal([]byte(fmt.Sprint(c["result"])), &v)
		if v == nil {
			v = map[string]any{}
		}
		v["is_error"] = c["is_error"]
		v["raw"] = c["result"]
		out = append(out, v)
	}
	return out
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

// A capability node answers typed commands with its own credentials. Its commands show on its card; a thread finds it
// with sessions_list and calls it with capability_call. A production read asks once per command in a thread, with
// the node, the call, its arguments, the credential and the resolved command on the card; arguments are checked,
// output is capped, the node's secret never comes back, other environments only read, calls are rate limited and
// every call is audited and listed on the node. A production write always asks, never becomes an always-allow rule
// and needs the passkey even when Settings says Hold to Approve.
func TestCapabilityNode(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("inbox", "fleet")
	pr := newProject(t, app, "Shop")
	b.StartCoordinator(coordEnvs)
	brP := b.NewBrowser()
	brP.Passkey = br.Passkey
	if st := brP.SignIn(); st != 200 {
		t.Fatalf("sign-in %d", st)
	}
	appP := brP.Open()
	appP.Subscribe("fleet", "inbox")
	stepUp(t, brP)
	b.Pair(appP, stack.MachineOpts{Name: "prod-db", Role: "capability", Env: "prod", Commands: nodeCommands, ExtraEnv: []string{"FAKE_DB_PASSWORD=" + dbPassword}})
	b.Pair(appP, stack.MachineOpts{Name: "prod-box", Role: "code", Env: "prod", Scenario: workerNodes()})
	box := b.Pair(app, stack.MachineOpts{Name: "dev-box", Role: "code", Scenario: workerNodes()})

	var node *pb.Machine
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "prod-db" {
			node = m
		}
	}
	if node == nil || node.Role != "capability" || len(node.Commands) != 3 || node.Commands[0].Name != "failed_orders" || !node.Commands[1].Write ||
		node.Commands[0].Returns != "rows, max 100" || node.Commands[0].Secrets[0] != "FAKE_DB_PASSWORD" {
		t.Fatalf("node %+v", node)
	}

	// 1. The first production read in a thread asks, showing the call, the node and the resolved command.
	th := startThread(t, app, pr.Id, "start: dev reads")
	ap := waitCard(t, app, th.Id, 0)
	if ap.Env != "prod" || ap.NodeName != "prod-db" || ap.Write || ap.Detail != "failed_orders(hours: 3)" || ap.Risk != "high" || ap.Machine != node.Id {
		t.Fatalf("card %+v", ap)
	}
	facts := strings.Join(ap.Facts, "\n")
	for _, want := range []string{"arg hours = 3", "credential FAKE_DB_PASSWORD on prod-db", "argv sh -c 'echo password $FAKE_DB_PASSWORD; seq 1 3'"} {
		if !strings.Contains(facts, want) {
			t.Fatalf("facts %q want %q", facts, want)
		}
	}
	if strings.Contains(facts, dbPassword) {
		t.Fatal("the card shows the secret")
	}
	if err := resolve(app, ap.Id, "allow", "once", nil); err == nil || !strings.Contains(err.Error(), "passkey") {
		t.Fatalf("prod read without step-up: %v", err)
	}
	stepUp(t, br)
	if err := resolve(app, ap.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "dev reads done", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "dev reads done"
	})
	raw := box.Calls()
	if strings.Contains(raw, dbPassword) {
		t.Fatal("the node's secret reached the thread")
	}
	list := mcpResults(t, raw, "sessions_list")
	cards, _ := list[0]["sessions"].([]any)
	if len(cards) != 1 {
		t.Fatalf("capability cards %v", list[0])
	}
	card := cards[0].(map[string]any)
	cmds, _ := card["commands"].([]any)
	if card["kind"] != "capability" || card["id"] != "n_"+strings.TrimPrefix(node.Id, "m_") || card["name"] != "prod-db" || card["env"] != "prod" || len(cmds) != 3 || card["status"] != "idle" {
		t.Fatalf("node card %v", card)
	}
	first := cmds[0].(map[string]any)
	if arg := first["args"].([]any)[0].(map[string]any); arg["name"] != "hours" || arg["type"] != "int" || arg["max"] != float64(200) {
		t.Fatalf("command card %v", first)
	}
	res := mcpResults(t, raw, "capability_call")
	if len(res) != 25 {
		t.Fatalf("%d capability calls", len(res))
	}
	rows := func(r map[string]any) []any { v, _ := r["rows"].([]any); return v }
	// Read: the secret is redacted; rows come back.
	if r := res[0]; r["ok"] != true || len(rows(r)) != 4 || rows(r)[0] != "password [redacted]" || rows(r)[3] != "3" || r["truncated"] != false {
		t.Fatalf("read %v", r)
	}
	// 2. The second read of the same command did not ask again, and was capped at the command's row limit.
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
	// 4. A dev thread may only read a production node; an unknown node says which ones exist.
	if r := res[4]; r["ok"] != false || !strings.Contains(fmt.Sprint(r["error"]), "a dev thread may only call read commands on a prod node") {
		t.Fatalf("cross-environment write %v", r)
	}
	if r := res[5]; r["ok"] != false || !strings.Contains(fmt.Sprint(r["error"]), `no capability node "nope"`) {
		t.Fatalf("unknown node %v", r)
	}
	// 5. Calls per thread are rate limited (twenty a minute).
	for i, r := range res[6:24] {
		if r["ok"] != true {
			t.Fatalf("call %d %v", i+6, r)
		}
	}
	if r := res[24]; r["is_error"] != true || !strings.Contains(fmt.Sprint(r["raw"]), "too many capability calls") {
		t.Fatalf("rate limit %v", r)
	}
	n := 0
	for _, ev := range app.Events("inbox") {
		if a := ev.GetApprovalRequested(); a != nil && a.Approval.Thread == th.Id && a.Approval.Action == "capability" && a.Approval.Status == "pending" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d read cards in one thread", n)
	}

	// 6. A production write: always asks, never always-allowed, and needs the passkey even with Hold to Approve.
	saveSettings(app, func(s *pb.Settings) { s.ApproveProdWith = "hold" })
	br2 := b.NewBrowser()
	br2.Passkey = br.Passkey
	if st := br2.SignIn(); st != 200 {
		t.Fatalf("sign-in %d", st)
	}
	app2 := br2.Open()
	pth := startThread(t, app, pr.Id, "start: prod refund")
	wp := waitCard(t, app, pth.Id, 0)
	if !wp.Write || wp.Detail != `refund_order(order: "A-17")` || wp.NodeName != "prod-db" || !strings.Contains(strings.Join(wp.Facts, "\n"), "argv echo refunded A-17") ||
		!strings.Contains(strings.Join(wp.Facts, "\n"), "credential none") {
		t.Fatalf("write card %+v", wp)
	}
	if err := resolve(app2, wp.Id, "allow", "always", nil); err == nil || !strings.Contains(err.Error(), "one call at a time") {
		t.Fatalf("always on a write: %v", err)
	}
	if err := resolve(app2, wp.Id, "allow", "once", nil); err == nil || !strings.Contains(err.Error(), "passkey") {
		t.Fatalf("prod write with hold only: %v", err)
	}
	stepUp(t, br2)
	if err := resolve(app2, wp.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, app, pth.Id, 1)
	for _, r := range app.Do(&pb.Request_RuleList{RuleList: &pb.RuleList{}}).GetRules().GetRules() {
		if r.Action == "capability" {
			t.Fatalf("saved a capability rule %+v", r)
		}
	}

	// 7. The node lists its calls, newest first; the audit log has every call and its result.
	got := app.Do(&pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: node.Id}}).GetNodeCalls().GetCalls()
	if len(got) != 20 || got[0].Call != `refund_order(order: "A-17")` || got[0].Status != "ok" || got[0].Rows != 1 || got[0].ThreadTitle != "start: prod refund" {
		t.Fatalf("recent calls %d %+v", len(got), got[0])
	}
	last := got[len(got)-1]
	if last.Call != "failed_orders(hours: 150)" || last.Rows != 100 || last.Thread != th.Id {
		t.Fatalf("oldest listed %+v", last)
	}
	audits := b.Strings(`SELECT detail::text FROM audit WHERE action = 'capability.call' ORDER BY id`)
	results := b.Strings(`SELECT detail::text FROM audit WHERE action = 'capability.result' ORDER BY id`)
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
