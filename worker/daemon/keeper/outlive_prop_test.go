package keeper

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/agents/agent"
)

// Property: a program does what it is told and hears its answers while its daemons are replaced at any moment, however
// little of what they heard is in the journal. The daemons together hear everything, in order, and each is told what
// is still open. An order is carried out once, whatever number of daemons give it again.
func TestAProgramOutlivesItsDaemon(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		r := start(t, fake{})
		defer func() { r.stop(); <-r.over }()
		orders := []agent.Order{{ID: "start:" + r.p, Do: agent.Start, Program: r.p, Harness: "fake"}}
		var want []string
		for n := range rapid.IntRange(1, 5).Draw(rt, "turns") {
			var steps []step
			for k := range rapid.IntRange(0, 4).Draw(rt, "steps") {
				mark := fmt.Sprintf("%d.%d", n, k)
				switch rapid.IntRange(0, 2).Draw(rt, "step") {
				case 0:
					steps = append(steps, say(mark))
					want = append(want, mark)
				case 1:
					steps = append(steps, step{Do: "sleep", Ms: rapid.IntRange(0, 3).Draw(rt, "ms")})
				case 2:
					steps = append(steps, step{Do: "call", Text: "do", Args: json.RawMessage(fmt.Sprintf("%q", mark))})
					want = append(want, "call: did "+mark)
				}
			}
			orders = append(orders, agent.Order{ID: fmt.Sprintf("turn:%d", n), Do: agent.Send, Program: r.p, Text: script(steps...)})
		}

		var journal []agent.Record
		given, d := 0, r.daemon
		lines := []*Line{d.l}
		defer func() {
			for _, l := range lines {
				l.Close()
			}
		}()
		heard := func() []agent.Record { return append(slices.Clone(journal), d.records...) }
		for daemons := 1; ; daemons++ {
			// What nothing in the journal says was done is given again, and now and then something else is too.
			for k := range orders[:given] {
				did := slices.ContainsFunc(journal, func(r agent.Record) bool { return r.Did == orders[k].ID })
				if !did || rapid.Bool().Draw(rt, "again") {
					d.l.Order(orders[k], &Opening{Cwd: t.TempDir()})
				}
			}
			life, silent := rapid.IntRange(0, 25).Draw(rt, "hears so many times"), 0
			for n := 0; (n < life || daemons > 8) && !done(heard(), len(orders)-1); n++ {
				if given < len(orders) {
					d.l.Order(orders[given], &Opening{Cwd: t.TempDir()})
					given++
				}
				some, ok := d.hear(10 * time.Millisecond)
				if !ok {
					rt.Fatalf("the line broke: %v", d.l.Err())
				}
				if silent++; some {
					silent = 0
				}
				if silent > 500 {
					rt.Fatalf("nothing more comes after\n%s", &daemon{records: heard()})
				}
				if d.now != nil {
					if err := rightNow(heard(), d.now); err != "" {
						rt.Fatal(err)
					}
					d.now = nil
				}
				for _, c := range openCalls(heard()) {
					if !some || rapid.Bool().Draw(rt, "answers") {
						var mark string
						_ = json.Unmarshal([]byte(c.Args), &mark)
						d.l.Order(agent.Order{ID: "reply:" + c.ID, Do: agent.Reply, Program: r.p, Call: c.ID, Answer: agent.Answer{Text: "did " + mark}}, nil)
					}
				}
			}
			if done(heard(), len(orders)-1) {
				journal = heard()
				break
			}
			journal = append(journal, d.records[:rapid.IntRange(0, len(d.records)).Draw(rt, "the journal has so many")]...)
			if rapid.Bool().Draw(rt, "it is gone before the next one comes") {
				d.l.Close()
			}
			d = connect(t, r.b, uint64(len(journal)))
			lines = append(lines, d.l)
		}
		all := &daemon{records: journal}
		for k := range journal {
			if journal[k].N != uint64(k)+1 {
				rt.Fatalf("record %d has number %d", k+1, journal[k].N)
			}
		}
		if got := all.said(); !slices.Equal(got, want) {
			rt.Fatalf("it said\n%q\nand not\n%q\nin\n%s", got, want, all)
		}
	})
}

// done says that so many texts were read and that nothing goes on.
func done(heard []agent.Record, texts int) bool {
	state := ""
	for k := range heard {
		if s := heard[k].Event.GetSessionState(); s != nil {
			state = s.State
		}
		if heard[k].Took != "" {
			texts--
		}
	}
	return texts == 0 && state == "idle"
}

// openCalls have no end yet in what was heard.
func openCalls(heard []agent.Record) (calls []agent.Call) {
	for k := range heard {
		if c := heard[k].Call; c != nil {
			calls = append(calls, *c)
		}
		calls = slices.DeleteFunc(calls, func(c agent.Call) bool { return c.ID == heard[k].Asked })
	}
	return calls
}

// rightNow says what is wrong with what a keeper says is open, for one who heard all of its records.
func rightNow(heard []agent.Record, now *Now) string {
	var waits, unread []string
	took := map[string]bool{}
	for _, c := range openCalls(heard) {
		waits = append(waits, c.ID)
	}
	for k := range heard {
		took[heard[k].Took] = true
	}
	for k := range heard {
		if id := heard[k].Did; strings.HasPrefix(id, "turn:") && !took[id] {
			unread = append(unread, id)
		}
	}
	if !slices.Equal(now.Waits, waits) {
		return fmt.Sprintf("it says that %q wait, and those are %q", now.Waits, waits)
	}
	for _, id := range now.Unread {
		if took[id] {
			return fmt.Sprintf("it says that %s is not read, and it was", id)
		}
	}
	for _, id := range unread {
		if !slices.Contains(now.Unread, id) {
			return fmt.Sprintf("%s is not read, and it says only %q", id, now.Unread)
		}
	}
	return ""
}
