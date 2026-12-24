package agents

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// programs is how many the agent has had.
func (y *story) programs() (n int) {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, l := range y.lines {
		if agentLine(l).Kind == agent.KindOpen {
			n++
		}
	}
	return n
}

// A program goes on when only the line to its keeper breaks, and what is done in the agent's name meanwhile is not lost.
// A keeper whose lines break again and again without a word is ended, and the next program does what that one did not.
func TestALineThatBreaks(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		times, programs int
		wait            func(y *story) step
	}{
		"once":            {1, 1, func(y *story) step { return y.wait("then") }},
		"again and again": {3, 2, func(y *story) step { return step{Do: "sleep", Ms: 60_000, Once: y.thread.Id} }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.say(message("i1", harnesstest.Say("one"), c.wait(y), step{Do: "call", Text: "do", Args: []byte(`"it"`)}, harnesstest.Say("two")))
			y.until("one")
			for range c.times {
				y.at.breaks()
				y.at.stay().say(beside("beside"))
			}
			y.goOn("then")
			y.settle()
			y.end()
			if n := y.programs(); n != c.programs {
				t.Errorf("%d programs, not %d", n, c.programs)
			}
			want := "one" + strings.Repeat(", beside", c.times) + strings.Repeat(", one", c.programs-1) + ", call: did it, two"
			if words := y.text(); words != want {
				t.Errorf("it says %q, not %q", words, want)
			}
		})
	}
}

// leases has what an agent's connections give come later, or with an error.
func leases(first func() error) func(*pb.Request) error {
	return func(req *pb.Request) error {
		if req.GetLeaseGet() == nil {
			return nil
		}
		return first()
	}
}

// waiting is a story in which a program waits for what it is started with, until held is closed.
func waiting(t *testing.T, limits agent.Limits) (y *story, held chan struct{}) {
	t.Helper()
	y, held = newStory(t, newServer(t), limits, 1), make(chan struct{})
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000, Once: y.thread.Id}, harnesstest.Say("two")))
	y.until("one")
	y.at.stop(false)
	y.at.lasts[len(y.at.lasts)-1]()
	n := y.programs()
	y.first(leases(func() error { <-held; return nil }))
	y.at.boot()
	eventually(t, "begun", func() bool { return y.programs() > n })
	return y, held
}

// Another order that ends a program before it was started says nothing against it: it is tried again.
func TestAStartThatIsEnded(t *testing.T) {
	t.Parallel()
	y, held := waiting(t, quick)
	n := y.programs()
	y.at.inside(func(l *life) { l.Order(agent.Order{ID: "end it", Do: agent.Kill, Program: l.core.State().Program.ID}) })
	eventually(t, "tried again", func() bool { return y.programs() > n })
	close(held)
	y.settle()
	y.end()
	if words := y.text(); y.failed != "" || !strings.HasSuffix(words, "two") {
		t.Errorf("it says %q, and failed with %q", words, y.failed)
	}
}

// What a program is started with can take as long as it takes: a person may have to sign in. The person can end that.
func TestAStartThatWaits(t *testing.T) {
	t.Parallel()
	for _, paused := range []bool{false, true} {
		t.Run(fmt.Sprintf("paused %v", paused), func(t *testing.T) {
			t.Parallel()
			limits := quick
			limits.Start = 200
			y, held := waiting(t, limits)
			c := y.at
			time.Sleep(3 * time.Duration(limits.Start) * time.Millisecond)
			y.mu.Lock()
			if last := agentLine(y.lines[len(y.lines)-1]); last.Kind != agent.KindOpen {
				t.Errorf("it does not wait:\n%s", y)
			}
			y.mu.Unlock()
			if paused {
				y.pause()
				for end := time.Now().Add(5 * time.Second); len(c.now.s.IDs()) > 0; time.Sleep(time.Millisecond) {
					if time.Now().After(end) {
						t.Fatal("the stay does not end")
					}
				}
				close(held)
			} else {
				close(held)
				y.settle()
				if words := y.text(); !strings.HasSuffix(words, "two") {
					t.Errorf("it says %q", words)
				}
			}
			y.end()
		})
	}
}

// A project side that is away when a stay begins is waited for: until it is back, nobody could be told that the thread
// failed. One that is there and cannot do what a stay needs has a while, and then the thread says why nothing happens.
func TestAProjectSideThatCannot(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		wait   time.Duration
		err    error
		failed string
	}{
		"is away":     {time.Second, isAway, ""},
		"cannot now":  {100 * time.Millisecond, wire.Errf("unavailable", "its keys cannot be read"), ""},
		"has a fault": {100 * time.Millisecond, wire.Errf("internal", "something broke"), ""},
		"cannot":      {time.Second, wire.Errf("unavailable", "its keys cannot be read"), "could not start fake: unavailable: its keys cannot be read"},
		"may not":     {0, wire.Errf("forbidden", "not this one"), "could not start fake: forbidden: not this one"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			till := time.Now().Add(c.wait)
			y.mu.Lock()
			y.before = leases(func() error {
				if c.wait > 0 && time.Now().After(till) {
					return nil
				}
				return c.err
			})
			y.mu.Unlock()
			y.say(message("i1", harnesstest.Say("one")))
			y.settle()
			y.end()
			if y.failed != c.failed || (y.text() == "one") != (c.failed == "") {
				t.Errorf("it failed with %q and says %q", y.failed, y.text())
			}
		})
	}
}

// A project side that is away in the middle of a turn is asked again and again, so that it has everything soon after it is
// back. Until then it is asked with nothing: what waits for it can be megabytes.
func TestAProjectSideThatGoesAway(t *testing.T) {
	t.Parallel()
	y := one(t)
	var away atomic.Bool
	var asked, lines atomic.Int32
	y.first(func(req *pb.Request) error {
		if !away.Load() {
			return nil
		}
		if asked.Add(1); len(req.GetRunLines().GetLines()) > 0 {
			lines.Add(1)
		}
		return isAway
	})
	y.say(message("i1", harnesstest.Say("one"), y.wait("away"), harnesstest.Say("two")))
	y.until("one")
	away.Store(true)
	y.goOn("away")
	eventually(t, "asked again", func() bool { return asked.Load() > 20 })
	away.Store(false)
	y.settle()
	y.end()
	if y.text() != "one, two" || lines.Load() > 1 {
		t.Errorf("it says %q, and its lines were sent %d times to nobody", y.text(), lines.Load())
	}
}

// A computer that cannot keep a journal says so, and an agent begins there once it can.
func TestJournalsThatCannotBeKept(t *testing.T) {
	t.Parallel()
	y := one(t)
	path := filepath.Join(y.at.dir, "agents.db")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	if !strings.HasPrefix(y.failed, "could not start fake: ") {
		t.Errorf("it failed with %q", y.failed)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	y.mu.Lock()
	y.failed = ""
	y.mu.Unlock()
	y.settle()
	y.end()
	if words := y.text(); words != "one" {
		t.Errorf("then it says %q", words)
	}
}

// A core that fails again and again ends its stay and its program, and the thread says why. What it left goes with the
// next daemon.
func TestACoreThatCannotGoOn(t *testing.T) {
	t.Parallel()
	y := one(t)
	c := y.at
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
	y.until("one")
	c.now.s.db.Close()
	y.say(message("i2", harnesstest.Say("two")))
	y.settle()
	if !strings.HasPrefix(y.failed, "fake cannot go on: ") {
		t.Errorf("it failed with %q", y.failed)
	}
	if left := c.boxes(); len(left) > 0 {
		t.Errorf("left of its boxes: %v", left)
	}
	c.next(false)
	y.settle()
	y.end()
}

// A daemon that reads a journal once more asks again what waits, also when the project side has every line of it: no
// program is started before that is known.
func TestAJournalThatIsReadOnceMore(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), step{Do: "die", Once: y.thread.Id + "a"}, step{Do: "die", Once: y.thread.Id + "b"}, harnesstest.Say("two")))
	eventually(t, "between two programs", func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		return len(y.lines) > 0 && agentLine(y.lines[len(y.lines)-1]).Kind == agent.KindGone && strings.Count(y.String(), " gone ") == 2
	})
	y.at.stay().do(func(*life) error { return errors.New("it is read again") })
	y.settle()
	y.end()
	if want := "one, one, one, two"; y.text() != want {
		t.Errorf("it says %q, not %q", y.text(), want)
	}
}

// A daemon that cannot read its journals when it starts gives up on none of them: the next stay goes on with its own, and
// so does the same one, when the project side has not heard yet that it runs. A person can end it like any other.
func TestJournalsThatCanBeReadLater(t *testing.T) {
	t.Parallel()
	for heard, runs := range map[bool]int{true: 2, false: 1} {
		t.Run(fmt.Sprintf("heard of it %v", heard), func(t *testing.T) {
			t.Parallel()
			y := one(t)
			c := y.at
			if !heard {
				y.first(func(req *pb.Request) error {
					if req.GetRunAccept() != nil {
						return isAway
					}
					return nil
				})
			}
			y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 50}, harnesstest.Say("two")))
			if eventually(t, "said", y.says("one")); heard {
				y.until("one")
			}
			c.stop(false)
			path := filepath.Join(c.dir, "agents.db")
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			c.boot()
			if ids := c.now.s.IDs(); heard && len(ids) > 0 {
				t.Errorf("%v go on without a journal", ids)
			}
			y.quiet() // with a heartbeat it is known that nobody has the run
			y.quiet()
			eventually(t, "said", y.says("two")) // its turn is over then, and its end is told like any other
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			y.first(nil)
			y.say(message("i2", harnesstest.Say("three"), step{Do: "sleep", Ms: 60_000}))
			y.until("three")
			y.pause()
			y.settle()
			y.end()
			if words := y.text(); !strings.HasSuffix(words, "one, two, three") || y.given != 2 || len(y.runs) != runs {
				t.Errorf("after %d assignments of %d runs it says %q", y.given, len(y.runs), words)
			}
		})
	}
}
