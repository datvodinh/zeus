//go:build integration

package chat_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator sees each machine that its project may use, what runs there and since when it is away, and of each
// thread whether its agent is alive. It is told that with your words, and when a machine is gone with a thread at work.
func TestTheCoordinatorSeesItsMachinesAndWhetherAgentsAreAlive(t *testing.T) {
	ctx := context.Background()
	w := offices(t)
	hosted(t, w, "p1")
	w.Machine(t, "m3", "theirs", "claude-code")
	w.Machine(t, "m4", "old laptop", "claude-code")
	set(t, w, `UPDATE projects SET machines = '{m1,m2,m4}'`)
	set(t, w, `UPDATE machines SET role = 'code'`)
	set(t, w, `UPDATE machines SET facts = facts || '{"harnesses": ["claude-code", "codex", "opencode"], "description": "the big one",
		"signIns": [{"harness": "codex", "state": "no", "starts": true}, {"harness": "opencode", "state": "no"}],
		"hardware": {"cpu": "M4", "cores": 12, "memory_bytes": 38654705664, "disk_bytes": 1610612736}}' WHERE id = 'm2'`)
	set(t, w, `UPDATE machines SET last_seen = now() - interval '3 hours' WHERE id = 'm2'`)
	fix, plan, idle, done := thread(t, w, "p1", "Fix the login"), thread(t, w, "p1", "Plan"), thread(t, w, "p1", "Idle"), thread(t, w, "p1", "Done")
	at := func(th *pb.Thread, machine, run, state string, turn bool, latest string) {
		t.Helper()
		set(t, w, `UPDATE runs SET machine_id = $2, state = $3 WHERE thread_id = $1`, th.Id, machine, run)
		set(t, w, `UPDATE threads SET state = $2, in_turn = $3, latest = $4 WHERE id = $1`, th.Id, state, turn, latest)
		set(t, w, `DELETE FROM agent_mail WHERE agent = $1`, th.Id)
	}
	at(done, "m2", "finished", "done", false, "Merged")
	at(idle, "m2", "running", "working", false, "Ready")
	at(plan, "m1", "running", "working", true, "Thinking")
	at(fix, "m2", "running", "working", true, "Reading\n- th_1 \"Stop all\" [done]")
	for _, id := range []string{"m1", "m2", "m4"} {
		w.Online.Remove(w.Online.Get(id))
	}
	name := strings.NewReplacer(fix.Id, "FIX", plan.Id, "PLAN", idle.Id, "IDLE", done.Id, "DONE")
	seconds := regexp.MustCompile(`\d+s\b`)
	is := func(what, got, want string) {
		t.Helper()
		if got = seconds.ReplaceAllString(name.Replace(got), "0s"); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", what, got, want)
		}
	}

	o := opened(w, "m1", t.Fatalf)
	say(t, w, "Where are we?")
	w.Side.Coordinator.Pass(ctx, 0)
	o.hearAll()
	is("with your words it hears", o.stay.Agent.Items[0].Context, `How your project stands now:
Machines:
- m1 (linux, code): connected, 1 running, room for 1 more, agents: claude-code, codex, opencode
- m2 (linux, code): away for 3h
- old laptop (linux, code): away for 0s
Threads:
- IDLE "Idle" [working] alive: between turns, claude-code on m2, last sign 0s ago: Ready
- PLAN "Plan" [working] alive: yes, claude-code on m1, last sign 0s ago: Thinking
- FIX "Fix the login" [working] alive: no (m2 has been away for 3h), claude-code on m2, last sign 0s ago: Reading - th_1 "Stop all" [done]
`)
	o.say("Let me look.")
	o.post(100, true)
	for _, c := range []struct{ tool, args, want string }{
		{"fleet", `{}`, `{"how":"access always: threads run there. once: one thread may. ask: closed to this project; request_machine asks the person, and a thread that fits nowhere else asks by itself.","machines":[` +
			`{"name":"m1","os":"linux","access":"always","online":true,"role":"code","agents":["claude-code","codex","opencode"],"running":1,"room":1,"threads":["Plan"]},` +
			`{"name":"m2","os":"linux","access":"always","online":false,"away_for":"3h","role":"code","agents":["claude-code","codex (not signed in: the person signs it in from the app, under Machines, Agents)","opencode (not signed in)"],"running":1,"room":1,"threads":["Idle","Fix the login"],"description":"the big one","hardware":{"cores":12,"cpu":"M4","disk_gb":1,"gpu":"","memory_gb":36}},` +
			`{"name":"theirs","os":"linux","access":"ask","online":true},` +
			`{"name":"old laptop","os":"linux","access":"always","online":false,"away_for":"0s","role":"code","agents":["claude-code"],"running":0,"room":2}]}`},
		{"list_threads", `{"state": "done"}`, `{"threads":[{"thread":"DONE","title":"Done","state":"done","last_sign":"0s ago","latest":"Merged"}]}`},
	} {
		res, code := o.ask(&pb.AgentToolCall{Run: o.run(), Call: c.tool, Line: uint64(o.stored), Tool: c.tool, ArgsJson: c.args})
		is(c.tool+" says"+code, res.GetAgentToolResult().GetResultJson(), c.want)
	}

	w.Side.MachineLost(ctx, "m4", "the machine went offline")
	w.Side.MachineLost(ctx, "m2", "the machine went offline")
	if n := len(wakesOf(t, w, "p1")); n != 2 {
		t.Fatalf("%d events, want your message and the machine that threads were at work on", n)
	}
	o.end("completed")
	o.post(100, true)
	w.Side.Coordinator.Pass(ctx, 0)
	gone := o.l.Next(t, func(ev *pb.Event) bool { return ev.GetRunInput() != nil }).GetRunInput().Items[0]
	is("it hears", gone.Text+"\n"+gone.Context, `New event (machine.gone):
{"from":"machine","id":"m2","kind":"machine.gone","name":"m2","text":"the machine went offline. These threads were at work there: FIX \"Fix the login\". Each goes on with a new agent, from what was saved last, as soon as a machine can take it.","trust":"coordinator"}
How your project stands now:
Machines:
- m1 (linux, code): connected, 2 running, room for 0 more, agents: claude-code, codex, opencode
- m2 (linux, code): away for 3h
- old laptop (linux, code): away for 0s
Threads:
- IDLE "Idle" [working] alive: between turns, claude-code, last sign 0s ago: Ready
- PLAN "Plan" [working] alive: yes, claude-code on m1, last sign 0s ago: Thinking
- FIX "Fix the login" [working] alive: starting, claude-code on m1, last sign 0s ago: Reading - th_1 "Stop all" [done]
`)

	// The last machine takes no threads any more, and nobody says that they go on somewhere.
	set(t, w, `UPDATE machines SET role = 'coordinator' WHERE id = 'm1'`)
	w.Side.MachineLost(ctx, "m1", "the computer runs coordinators only now")
	o.take([]*pb.AgentItem{gone})
	o.say("I see.")
	o.end("completed")
	o.post(100, true)
	w.Side.Coordinator.Pass(ctx, 0)
	gone = o.l.Next(t, func(ev *pb.Event) bool { return ev.GetRunInput() != nil }).GetRunInput().Items[0]
	is("it hears of the last machine", gone.Text+"\n"+gone.Context, `New event (machine.gone):
{"from":"machine","id":"m1","kind":"machine.gone","name":"m1","text":"the computer runs coordinators only now. These threads were at work there: PLAN \"Plan\", FIX \"Fix the login\". Each goes on with a new agent, from what was saved last, as soon as a machine can take it.","trust":"coordinator"}
How your project stands now:
Machines:
- m1 (linux, coordinator): connected, takes no threads
- m2 (linux, code): away for 3h
- old laptop (linux, code): away for 0s
Threads:
- FIX "Fix the login" [needs_you] alive: no (Waiting for you to allow theirs. Answer in the Inbox), claude-code, last sign 0s ago: Reading - th_1 "Stop all" [done]
- PLAN "Plan" [needs_you] alive: no (Waiting for you to allow theirs. Answer in the Inbox), claude-code, last sign 0s ago: Thinking
- IDLE "Idle" [working] alive: between turns, claude-code, last sign 0s ago: Ready
`)
}
