package agents

import (
	"bytes"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// A program goes on while there is no daemon. The next one hears what it said meanwhile, and tells the project side only
// what is new to that.
func TestAProgramOutlivesItsDaemon(t *testing.T) {
	t.Parallel()
	for _, killed := range []bool{false, true} {
		t.Run(fmt.Sprintf("killed %v", killed), func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.say(message("i1", harnesstest.Say("one"), y.wait("alone"), harnesstest.Say("two"), y.wait("again"), step{Do: "usage"}, harnesstest.Say("three")))
			y.until("one")
			y.at.stop(killed)
			y.goOn("alone")
			eventually(t, "said", y.says("two"))
			y.at.boot()
			y.goOn("again")
			y.settle()
			y.end()
			if n := y.programs(); n != 1 || y.text() != "one, two, three" {
				t.Errorf("%d programs say %q", n, y.text())
			}
			if y.count("RunAccept") != 1 || len(y.runs) != 1 || y.given != 1 {
				t.Errorf("the project side hears %q", y.heard)
			}
			if len(y.errors) > 0 {
				t.Errorf("errors: %q", y.errors)
			}
		})
	}
}

// What a person has not answered yet is asked again at once, by the next daemon or over the next line to the keeper.
func TestAQuestionThatNobodyAnswered(t *testing.T) {
	t.Parallel()
	for what, ends := range map[string]func(y *story){
		"its daemon ends": func(y *story) { y.at.next(false) },
		"its line breaks": func(y *story) { y.at.inside(func(l *life) { l.box.line.Close() }) },
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			var asked atomic.Int32
			gone := make(chan struct{})
			y.before = func(req *pb.Request) error {
				if req.GetApprovalAsk() != nil && asked.Add(1) == 1 {
					<-gone
				}
				return nil
			}
			y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 5}, step{Do: "step", Text: "yes"}, harnesstest.Say("two")))
			eventually(t, "asked", func() bool { return asked.Load() == 1 })
			from := time.Now()
			ends(y)
			eventually(t, "asked again", func() bool { return asked.Load() == 2 })
			if took := time.Since(from); took >= moment {
				t.Errorf("it is asked again after %v", took)
			}
			close(gone)
			y.settle()
			y.end()
			if want := "one, step: allow , two"; y.text() != want || len(y.runs) != 1 {
				t.Errorf("in %d runs it says %q, not %q", len(y.runs), y.text(), want)
			}
		})
	}
}

// The next daemon tells what a program uses with what it runs on, which was settled when it started.
func TestWhatAProgramRunsOn(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "key-0123456789")
	y := one(t)
	y.harness, y.login = "gemini-cli", "api_key"
	y.say(message("i1", harnesstest.Say("one"), y.wait("the next"), step{Do: "usage", Text: "5h"}, harnesstest.Say("two")))
	y.until("one")
	y.at.next(false)
	y.goOn("the next")
	y.settle()
	y.end()
	if y.programs() != 1 || y.used != "5h" {
		t.Errorf("%d programs used %q", y.programs(), y.used)
	}
}

// What a program said before it ended is not lost, whether a daemon was there or not. The next one does the rest.
func TestTheLastWordsOfAProgram(t *testing.T) {
	t.Parallel()
	for _, alone := range []bool{false, true} {
		t.Run(fmt.Sprintf("alone %v", alone), func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.say(message("i1", harnesstest.Say("one"), y.wait("alone"), step{Do: "sleep", Text: "two", Ms: 60_000, Once: y.thread.Id}, harnesstest.Say("three")))
			if y.until("one"); alone {
				y.at.stop(false)
			}
			y.goOn("alone")
			eventually(t, "written down", func() bool { return strings.Contains(y.text(), "two") || y.at.kept("two") })
			y.at.lasts[0]()
			if alone {
				y.at.boot()
			}
			y.settle()
			y.end()
			if want := "one, two, one, three"; y.text() != want || len(y.runs) != 1 {
				t.Errorf("in %d runs it says %q, not %q", len(y.runs), y.text(), want)
			}
			// A daemon that is there can hear that the line ended before the keeper has.
			if alone && len(y.errors) > 0 {
				t.Errorf("errors: %q", y.errors)
			}
		})
	}
}

// What was said while the computer was off is in the first turn of the program that goes on there, also when the project
// side is not back yet.
func TestWhatWasSaidWhileItWasOff(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000, Once: y.thread.Id}))
	y.until("one")
	y.at.stop(true)
	y.at.lasts[0]()
	y.say(message("i2", harnesstest.Say("two")))
	y.mu.Lock()
	y.away = 5
	y.mu.Unlock()
	y.at.boot()
	y.until("two") // it is not sent once more until then
	y.settle()
	y.end()
	var takes [][]string
	for _, w := range y.lines {
		if l := agentLine(w); l.Kind == agent.KindTurn {
			takes = append(takes, l.Takes)
		}
	}
	if want := [][]string{{"i1"}, {"i1", "i2"}}; !reflect.DeepEqual(takes, want) {
		t.Errorf("its turns take %v, not %v", takes, want)
	}
}

// The next daemon asks what the agent's connections give, for as long as nobody can say it. Until then no tool runs, as
// it could show one of their values, and then everything goes on.
func TestTheNextDaemonAsksWhatConnectionsGive(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), y.wait("alone"), step{Do: "call", Text: "do", Args: []byte(`"it"`)}, step{Do: "die", Once: y.thread.Id}, harnesstest.Say("two")))
	y.until("one")
	y.at.stop(false)
	y.goOn("alone")
	var back atomic.Bool
	y.first(leases(func() error {
		if back.Load() {
			return nil
		}
		return isAway
	}))
	y.at.boot()
	time.Sleep(100 * time.Millisecond)
	y.mu.Lock()
	did := len(y.done)
	y.mu.Unlock()
	back.Store(true)
	y.settle()
	y.end()
	if want := "one, call: did it, one, call: did it, two"; did > 0 || y.text() != want {
		t.Errorf("%d calls are done before, and it says %q, not %q", did, y.text(), want)
	}
}

// A program finds in its file what its connections give. What they give later is there at once: after the person allowed
// one, also while the next program is made ready, and when another daemon goes on.
func TestWhatItsConnectionsGive(t *testing.T) {
	t.Parallel()
	for _, when := range []string{"the person allows it", "the person allows it between two programs", "another daemon goes on"} {
		t.Run(when, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			give := func(value string) {
				y.mu.Lock()
				defer y.mu.Unlock()
				y.gives = map[string]string{"TOKEN": value}
			}
			if when == "another daemon goes on" {
				give("the first")
			} else {
				y.thread.Needs = &pb.Needs{Secrets: []string{"github"}}
			}
			between := make(chan struct{})
			answer := sync.OnceFunc(func() { close(between) })
			if when != "the person allows it between two programs" {
				answer()
			}
			y.first(func(req *pb.Request) error {
				switch {
				case strings.HasPrefix(req.GetApprovalAsk().GetCall(), "keep:"):
					y.goOn("asked")
					<-between
					give("the second")
				case req.GetAgentTool().GetTool() == "memory_brief" && y.count("ApprovalAsk") > 0: // the next program is made ready
					answer()
					for end := time.Now().Add(never); y.count("LeaseGet") < 2 && time.Now().Before(end); {
						time.Sleep(time.Millisecond)
					}
					time.Sleep(20 * time.Millisecond) // until the keeper has it
				}
				return nil
			})
			if when == "another daemon goes on" {
				y.goOn("asked") // nobody is
			}
			y.say(message("i1", harnesstest.Say("one"), y.wait("asked"), step{Do: "die", Once: y.thread.Id}, step{Do: "sleep", Text: "two", Ms: 60_000}))
			if y.until("two"); when == "another daemon goes on" {
				y.at.stop(false)
				give("the second")
				y.at.boot()
			}
			eventually(t, "in its file", func() bool {
				b, _ := os.ReadFile(doors.File(y.runs[0] + ".p2"))
				return bytes.Contains(b, []byte("the second"))
			})
			y.pause()
			y.settle()
			y.end()
			for id, times := range y.asked {
				if times != 1 {
					t.Errorf("%s is asked %d times", id, times)
				}
			}
		})
	}
}

// What a program calls a tool with can have a value of its connections in it. The tool has that. No line that the
// program had a part in does.
func TestAValueInACall(t *testing.T) {
	t.Parallel()
	const token = "tok-0123456789"
	y := one(t)
	y.gives = map[string]string{"TOKEN": token}
	y.say(message("i1", step{Do: "call", Text: "do", Args: []byte(`"` + token + `"`)}))
	y.settle()
	y.end()
	if did := slices.Collect(maps.Values(y.done)); !slices.Equal(did, []string{"did " + token}) {
		t.Errorf("the tool %q", did)
	}
	for _, l := range y.lines {
		if b, _ := proto.Marshal(l); agentLine(l).Item == nil && bytes.Contains(b, []byte(token)) {
			t.Errorf("line %d has it: %s", l.N, l.Body)
		}
	}
}

// A daemon that ends while it makes a place for an agent leaves that to the next one: nothing failed.
func TestADaemonThatEndsBeforeThePlaceIsReady(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.first(leases(func() error { return isAway }))
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "asked", func() bool { return y.count("LeaseGet") > 0 })
	for range 12 {
		y.at.next(false)
		time.Sleep(5 * time.Millisecond)
	}
	y.first(nil)
	y.settle()
	y.end()
	if y.failed != "" || y.text() != "one" || len(y.runs) != 1 {
		t.Errorf("it failed with %q and says %q in %d runs", y.failed, y.text(), len(y.runs))
	}
}

// What ends before it could say that a program runs leaves that to the next one, also when nothing is left to do.
func TestAProgramThatNobodyKnowsOf(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		done bool // it has done its work by then
		ends func(y *story)
	}{
		"its daemon is killed": {false, func(y *story) { y.at.next(true) }},
		"its line breaks":      {false, func(y *story) { y.at.breaks() }},
		"its computer loses power": {true, func(y *story) {
			y.at.stop(true)
			y.at.lasts[0]()
			_ = os.RemoveAll(filepath.Join(y.at.dir, "boxes"))
			y.at.boot()
		}},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.first(func(req *pb.Request) error {
				if req.GetRunAccept() != nil {
					return isAway
				}
				return nil
			})
			steps := []step{y.wait("then"), harnesstest.Say("one")}
			if c.done {
				steps = steps[1:]
			}
			y.say(message("i1", steps...))
			eventually(t, "that far", func() (far bool) {
				y.at.inside(func(l *life) {
					s := l.core.State()
					far = s.Program.Session != "" && s.InTurn != c.done
				})
				return far
			})
			c.ends(y)
			y.first(nil)
			y.goOn("then")
			y.settle()
			y.end()
			if !y.runsOn || y.programs() != 1 || y.text() != "one" {
				t.Errorf("it is known to run: %v, and %d programs say %q", y.runsOn, y.programs(), y.text())
			}
		})
	}
}

// Nobody can say whether a tool was carried out that leaves no trace, when its daemon was killed in the middle of it.
// The agent is told so.
func TestAToolThatWasBegun(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	y := newStory(t, v, quick, 1)
	begun, over := make(chan struct{}, 9), make(chan struct{})
	v.all.Store("http", func(r *http.Request) {
		if strings.Contains(r.URL.Path, "artifact") {
			begun <- struct{}{}
			<-over
		}
	})
	y.say(message("i1", step{Do: "call", Text: "artifact_reply", Args: []byte(`{"artifact":"a1","comment":"c1","text":"done"}`)}))
	select {
	case <-begun:
	case <-time.After(never):
		t.Error("it never begins")
	}
	y.at.next(true)
	close(over)
	y.settle()
	y.end()
	if !strings.HasPrefix(y.text(), "call: Nobody knows whether this was done") {
		t.Errorf("it is told %q", y.text())
	}
}

// A computer that gets an old disk back does not go on with what it has, as others know more of that by now.
func TestAnOldDisk(t *testing.T) {
	t.Parallel()
	y := one(t)
	c := y.at
	y.say(message("i1", harnesstest.Say("one"), y.wait("the next"), step{Do: "sleep", Text: "two", Ms: 60_000, Once: y.thread.Id}, harnesstest.Say("three")))
	y.until("one")
	c.stop(false)
	c.save()
	c.boot()
	y.goOn("the next")
	y.until("two")
	c.kill()
	c.lasts[0]()
	c.lose(c.saved)
	c.boot()
	y.settle()
	y.end()
	if y.failed != "" || len(y.runs) != 2 || y.text() != "one, two, one, three" {
		t.Errorf("it failed with %q and says %q in %d runs", y.failed, y.text(), len(y.runs))
	}
}

// An agent that rests there is gone at once, though it has nothing to say by which that would be found.
func TestAnOldDiskOfAnAgentThatRests(t *testing.T) {
	t.Parallel()
	limits := quick
	limits.Idle = 100_000
	y := newStory(t, newServer(t), limits, 1)
	c := y.at
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "done", y.rests("one"))
	c.stop(false)
	c.save()
	c.boot()
	y.say(&pb.AgentItem{Id: "i2", From: "human", Do: "model", Model: "another"})
	eventually(t, "received", y.received)
	c.kill()
	c.lose(c.saved)
	c.boot()
	y.settle()
	y.end()
	if y.text() != "one" || len(y.runs) != 1 {
		t.Errorf("it says %q in %d runs", y.text(), len(y.runs))
	}
}

// The journal of an old disk is another one, also when it is as long as the project's by the time that it hears how long
// that is, and whatever comes before the two are compared.
func TestAnOldDiskThatHasAsMuch(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"it hears that", "the project side goes away", "the next daemon hears it too"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			limits := quick
			limits.Word = 1 // it goes on before it hears from the project side
			y := newStory(t, newServer(t), limits, 1)
			c := y.at
			steps := []step{harnesstest.Say("one"), y.wait("the next"), harnesstest.Say("two"), y.wait("the last")}
			for k := range 9 {
				steps = append(steps, harnesstest.Say(fmt.Sprint(k)))
			}
			y.say(message("i1", append(steps, harnesstest.Say("three"))...))
			y.until("one")
			c.stop(false)
			c.save()
			c.boot()
			y.goOn("the next")
			y.until("two")
			y.say(message("i2", harnesstest.Say("four")))
			eventually(t, "received", y.received)
			c.kill()
			c.lose(c.saved)
			var has atomic.Uint64
			var asked atomic.Int32
			var held atomic.Bool
			held.Store(what != "it hears that")
			y.first(func(req *pb.Request) error {
				if req.GetRunLines() == nil {
					return nil
				}
				if asked.Load() == 0 && len(req.GetRunLines().Lines) > 0 {
					return isAway // the next one has none, so that nothing is compared yet
				}
				for end := time.Now().Add(never); has.Load() < 20 && time.Now().Before(end); time.Sleep(time.Millisecond) {
					if stays := c.now.s.IDs(); len(stays) > 0 {
						c.now.s.find(stays[0]).do(func(l *life) error { has.Store(l.core.State().N); return nil })
					}
				}
				if asked.Add(1) == 1 || !held.Load() {
					return nil
				}
				held.Store(what != "the project side goes away")
				return isAway
			})
			c.boot()
			y.goOn("the last")
			if what == "the next daemon hears it too" {
				eventually(t, "answered", func() bool { return asked.Load() > 1 })
				c.inside(func(*life) {})
				c.stop(false)
				held.Store(false)
				c.boot()
			}
			y.settle()
			y.end()
			if y.failed != "" || len(y.runs) != 2 || !strings.HasSuffix(y.text(), "8, three, four") {
				t.Errorf("it failed with %q and says %q in %d runs", y.failed, y.text(), len(y.runs))
			}
		})
	}
}
