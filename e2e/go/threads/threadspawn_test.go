package threads

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

var workerSpawn = `{"rules":[
 {"match":["follow up: email the totals"],"steps":[{"text":"Emailed."}]},
 {"match":["part "],"steps":[{"sleep_ms":30000},{"text":"Part done."}]},
 {"match":["start: invoices"],"steps":[{"text":"Parsed 12 invoices; totals are in totals.csv."}]},
 {"match":["start: fan out"],"steps":[` + fanOut + `{"text":"Fanned out."}]}
]}`

var fanOut = func() string {
	var b strings.Builder
	for i := 1; i <= 9; i++ {
		fmt.Fprintf(&b, `{"mcp":"sessions_spawn","args":{"goal":"part %d of the import"}},`, i)
	}
	return b.String()
}()

// New Thread from a thread's menu starts an ordinary thread: its own card in chat, the source thread's goal and latest
// summary in its brief, no link on the wire, and the coordinator hears who started it.
func TestNewThreadFromThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Books")
	coord := b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerSpawn})

	from := kit.StartThread(t, app, pr.Id, "start: invoices")
	kit.WaitFinished(t, app, from.Id, 1)

	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{FromThread: from.Id, Goal: "  "}}); !errors.As(err, &re) || re.Code != "bad_request" {
		t.Fatalf("empty goal: %v", err)
	}
	d := app.Do(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{FromThread: from.Id, Goal: "follow up: email the totals. Use the usual list."}}).GetThreadDetail()
	th := d.Thread
	app.Subscribe("thread:" + th.Id)
	if th.Title != "follow up: email the totals" || th.Project != pr.Id ||
		!strings.Contains(th.Goal, "Context from the thread this one was started from (start: invoices)") ||
		!strings.Contains(th.Goal, "Where it is: Parsed 12 invoices") {
		t.Fatalf("new thread %+v", th)
	}
	app.Wait("chat:"+pr.Id, 30*time.Second, "its own card in chat", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Id == th.Id
	})
	kit.WaitFinished(t, app, th.Id, 1)
	stack.Eventually(t, 30*time.Second, "the coordinator hears you started it", func() bool {
		return strings.Contains(coord.Calls(), "the person started this thread from start: invoices")
	})
	for _, ev := range app.Events("thread:" + from.Id) {
		if s := ev.GetThreadStarted(); s != nil && s.Thread.Id == th.Id {
			t.Fatal("the new thread shows inside the thread it came from")
		}
	}
}

// New thread from the Overview starts a thread in the project from its first message: its own card in chat, named after
// the message, and the coordinator hears who started it.
func TestNewThreadInProject(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Books")
	coord := b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerSpawn})

	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: "pr-none", Goal: "x"}}); !errors.As(err, &re) || re.Code != "not_found" {
		t.Fatalf("unknown project: %v", err)
	}
	if _, err := app.Try(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: pr.Id, Goal: " "}}); !errors.As(err, &re) || re.Code != "bad_request" {
		t.Fatalf("empty goal: %v", err)
	}
	th := app.Do(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: pr.Id, Goal: "follow up: email the totals. Use the usual list."}}).GetThreadDetail().Thread
	app.Subscribe("thread:" + th.Id)
	if th.Title != "follow up: email the totals" || th.Project != pr.Id || th.Goal != "follow up: email the totals. Use the usual list." {
		t.Fatalf("new thread %+v", th)
	}
	app.Wait("chat:"+pr.Id, 30*time.Second, "its own card in chat", func(ev *pb.StreamEvent) bool {
		s := ev.GetThreadStarted()
		return s != nil && s.Thread.Id == th.Id
	})
	kit.WaitFinished(t, app, th.Id, 1)
	stack.Eventually(t, 30*time.Second, "the coordinator hears you started it", func() bool {
		return strings.Contains(coord.Calls(), "the person started this thread from the Overview")
	})
}

// One thread may have at most 8 open threads it started; the 9th sessions_spawn is refused with the count.
func TestSpawnLimitPerThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Import")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerSpawn})

	lead := kit.StartThread(t, app, pr.Id, "start: fan out")
	kit.WaitFinished(t, app, lead.Id, 1)
	var ok, refused int
	var msg string
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if c["tool"] != "sessions_spawn" {
			continue
		}
		if c["is_error"] == true {
			refused++
			msg = fmt.Sprint(c["result"])
		} else {
			ok++
		}
	}
	if ok != 8 || refused != 1 || !strings.Contains(msg, "8 open threads you started") {
		t.Fatalf("spawns ok=%d refused=%d %q", ok, refused, msg)
	}
}
