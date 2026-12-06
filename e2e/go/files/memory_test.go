package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// Project memory: the coordinator records the person's rule with a cite, every worker starts with the brief, a
// worker proposes what it learned, the coordinator accepts it from the thread.idle wake, and the next thread starts
// knowing it. Secrets never get in, and Claude Code's own memory is off.
func TestProjectMemory(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	// A proposal is a pull request, and accepting it merges it: the merge must put its file on the branch.
	b.GitHub.Git = true
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	chat := "chat:" + pr.Id
	c := b.StartCoordinator(`{"rules":[
	 {"match":["thread.idle","Checkout shipped."],"steps":[
	   {"mcp":"memory_review","args":{"id":"{{env.proposals}}","action":"accept"}},
	   {"mcp":"memory_search","args":{"query":"deploy ship"}},
	   {"mcp":"post_message","args":{"text":"Kept {{last.count}}"}},
	   {"mcp":"start_thread","args":{"title":"Read the brief","goal":"Read the brief","needs":{"kind":"code"}}}]},
	 {"match":["thread.idle","Brief read."],"steps":[
	   {"mcp":"post_message","args":{"text":"All read."}}]},
	 {"match":["chat.message","always run"],"steps":[
	   {"mcp":"memory_write","args":{"kind":"rule","subject":"tests","text":"Always run the e2e tests before pushing","cite":"{{env.id}}"}},
	   {"mcp":"memory_write","args":{"kind":"rule","subject":"style","text":"Use tabs"}},
	   {"mcp":"memory_write","args":{"subject":"keys","text":"key sk-ant-api03-abcdefghijklmnopqrstuvwxyz0123456789"}},
	   {"mcp":"memory_write","args":{"path":"stack.md","text":"Database: Postgres"}},
	   {"mcp":"start_thread","args":{"title":"Ship the checkout","goal":"Ship the checkout","needs":{"kind":"code"}}},
	   {"mcp":"post_message","args":{"text":"Noted."}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)
	m := b.Pair(app, stack.MachineOpts{Name: "shop-box", Role: "code", Scenario: `{"rules":[
	 {"match":["Ship the checkout"],"steps":[
	   {"mcp":"memory_search","args":{"query":"postgres"}},
	   {"mcp":"memory_propose","args":{"kind":"fact","subject":"deploy","text":"Deploys ship with make ship from the repo root"}},
	   {"mcp":"memory_propose","args":{"subject":"token","text":"ghp_abcdefghijklmnopqrstuvwxyz0123456789AB"}},
	   {"mcp":"memory_propose","args":{"kind":"commitment","subject":"later","text":"Check the logs tomorrow"}},
	   {"text":"Checkout shipped."}]},
	 {"match":["Read the brief"],"steps":[
	   {"mcp":"state_get","args":{}},
	   {"text":"Brief read."}]}
	]}`})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "always run the e2e tests before pushing"}})
	app.Wait(chat, 60*time.Second, "accepted", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Kept 1"
	})
	app.Wait(chat, 60*time.Second, "second thread", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "All read."
	})

	// The coordinator: the cited rule and the old file shape are kept; an uncited rule and a secret are refused.
	results := map[string][]map[string]any{}
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		tool, _ := call["tool"].(string)
		results[tool] = append(results[tool], call)
	}
	w := results["memory_write"]
	if len(w) != 4 {
		t.Fatalf("memory_write calls %v", w)
	}
	if w[0]["is_error"] == true || !strings.Contains(w[0]["result"].(string), `"by":"human"`) {
		t.Fatalf("cited rule %v", w[0])
	}
	if w[1]["is_error"] != true || !strings.Contains(w[1]["result"].(string), "cite") {
		t.Fatalf("uncited rule accepted: %v", w[1])
	}
	if w[2]["is_error"] != true || !strings.Contains(w[2]["result"].(string), "secret") {
		t.Fatalf("secret accepted: %v", w[2])
	}
	if w[3]["is_error"] == true {
		t.Fatalf("file-shaped write %v", w[3])
	}
	if r := results["memory_review"]; len(r) != 1 || r[0]["is_error"] == true || !strings.Contains(r[0]["result"].(string), `"status":"active"`) {
		t.Fatalf("review %v", r)
	}

	// The workers: one proposal per turn got through; the secret and the commitment did not.
	var props []map[string]any
	var state string
	for _, call := range kit.Calls(m.Calls(), "mcp") {
		switch call["tool"] {
		case "memory_propose":
			props = append(props, call)
		case "state_get":
			state, _ = call["result"].(string)
		case "memory_search":
			if !strings.Contains(call["result"].(string), "Database: Postgres") {
				t.Fatalf("worker search %v", call["result"])
			}
		}
	}
	if len(props) != 3 || props[0]["is_error"] == true || props[1]["is_error"] != true || props[2]["is_error"] != true {
		t.Fatalf("proposals %v", props)
	}
	if !strings.Contains(state, "Ship the checkout") {
		t.Fatalf("state board %q", state)
	}

	// Each worker started with the brief in its system prompt and with Claude Code's own memory off.
	starts := kit.Calls(m.Calls(), "start")
	if len(starts) < 2 {
		t.Fatalf("starts %d", len(starts))
	}
	first, _ := starts[0]["system"].(string)
	last, _ := starts[len(starts)-1]["system"].(string)
	for _, want := range []string{"# Project memory", "## Now", "## Rules", "Always run the e2e tests before pushing", "Database: Postgres", "memory_propose"} {
		if !strings.Contains(first, want) {
			t.Fatalf("first brief lacks %q:\n%s", want, first)
		}
	}
	if strings.Contains(first, "make ship") || !strings.Contains(last, "Deploys ship with make ship") {
		t.Fatalf("accepted knowledge not in the next brief:\n%s", last)
	}
	for _, s := range starts {
		if s["auto_memory_off"] != true {
			t.Fatalf("auto memory on: %v", s)
		}
	}
}

// Commitments and the nightly upkeep: a commitment wakes the coordinator when it comes due and is marked done; the
// nightly pass folds duplicates without a model and wakes the coordinator only for what needs judgment.
func TestMemoryCommitmentsAndUpkeep(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	chat := "chat:" + pr.Id
	due := time.Now().Add(3 * time.Second).UTC().Format(time.RFC3339)
	c := b.StartCoordinator(fmt.Sprintf(`{"rules":[
	 {"match":["commitment.due","invoice"],"steps":[
	   {"mcp":"memory_write","args":{"id":"{{env.id}}","done":true}},
	   {"mcp":"post_message","args":{"text":"Kept: {{last.status}}"}}]},
	 {"match":["commitment.due","renewal"],"steps":[{"sleep_ms":1}]},
	 {"match":["memory.upkeep"],"steps":[
	   {"mcp":"memory_search","args":{"query":"staging lives"}},
	   {"mcp":"post_message","args":{"text":"Folded to {{last.count}}"}}]},
	 {"match":["chat.message","remind me"],"steps":[
	   {"mcp":"memory_write","args":{"kind":"commitment","subject":"invoice","text":"Send the invoice summary","due":"%s"}},
	   {"mcp":"memory_write","args":{"kind":"commitment","subject":"renewal","text":"Renew the certificate","due":"2026-01-02 09:00"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"staging","text":"Staging lives on box-2"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"hosts","text":"staging lives on box-2 "}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"crowded","text":"one"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"crowded","text":"two"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"crowded","text":"three"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"crowded","text":"four"}},
	   {"mcp":"memory_write","args":{"kind":"fact","subject":"x","text":"not a commitment","due":"2026-12-01"}},
	   {"mcp":"post_message","args":{"text":"Noted."}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`, due))

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "remind me to send the invoice summary"}})
	app.Wait(chat, 60*time.Second, "commitment kept", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Kept: done"
	})
	for _, call := range kit.Calls(c.Calls(), "mcp") {
		if args, _ := call["args"].(map[string]any); args["subject"] == "x" && (call["is_error"] != true || !strings.Contains(call["result"].(string), "due is for commitments")) {
			t.Fatalf("due on a fact accepted: %v", call)
		}
	}

	// Make it 3 AM in your time zone: the nightly pass runs.
	off := (3 - time.Now().UTC().Hour() + 24) % 24
	if off > 14 {
		off -= 24
	}
	tz := "Etc/GMT"
	if off != 0 {
		tz = fmt.Sprintf("Etc/GMT%+d", -off)
	}
	kit.SaveSettings(app, func(s *pb.Settings) { s.TimeZone = tz })
	app.Wait(chat, 60*time.Second, "upkeep", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && strings.HasPrefix(m.Text, "Folded to")
	})
	if m := app.Text(chat); !slices.Contains(m, "Folded to 1") {
		t.Fatalf("duplicates not folded: %q", m)
	}
	var upkeep string
	for _, tr := range kit.Calls(c.Calls(), "turn") {
		if p, _ := tr["prompt"].(string); strings.Contains(p, "memory.upkeep") {
			upkeep = p
		}
	}
	if !strings.Contains(upkeep, `subject \"crowded\" has 4 active entries`) || !strings.Contains(upkeep, "renewal") || strings.Contains(upkeep, "invoice") {
		t.Fatalf("upkeep wake %s", upkeep)
	}
	// Each commitment woke the coordinator once.
	n := 0
	for _, tr := range kit.Calls(c.Calls(), "turn") {
		if p, _ := tr["prompt"].(string); strings.Contains(p, "commitment.due") {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("commitment.due wakes %d", n)
	}
}
