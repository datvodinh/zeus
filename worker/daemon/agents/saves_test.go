package agents

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// saved says that the project side has a folder with exactly these.
func (y *story) saved(marks ...string) func() bool {
	return func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		s := y.newest()
		return s != nil && slices.Equal(s.marks, marks)
	}
}

// puts is how often one was sent.
func (y *story) puts() int {
	y.mu.Lock()
	defer y.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(y.heard), func(h string) bool { return !strings.HasPrefix(h, "PUT of the work") }))
}

// put changes the folder, as a person does in an editor.
func (y *story) put(more []byte) {
	y.t.Helper()
	if err := os.WriteFile(filepath.Join(y.at.dir, "work", y.thread.Id, "more"), more, 0o600); err != nil {
		y.t.Fatalf("%v", err)
	}
}

// A folder that does not get to the project side is sent again until it does, and the stay is over only then.
func TestAFolderIsSavedUntilItIsKept(t *testing.T) {
	t.Parallel()
	for what, faults := range map[string][]string{
		"it breaks off":              {"cut", "cut", "cut", "cut"},
		"the project side cannot":    {"500", "503", "500", "503"},
		"it is kept, and not said":   {"half"},
		"everything, more than once": {"half", "cut", "500", "half", "503", "cut"},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.fault(faults...)
			y.say(message("i1", write("a"), write("b")))
			y.settle()
			y.end()
			if s := y.newest(); s == nil || !slices.Equal(s.marks, []string{"a", "b"}) || len(y.faults) > 0 {
				t.Errorf("after %q the project side has %+v", y.heard, s)
			}
		})
	}
}

// One that is refused is not sent again until more was done. One that never gets through, though the project side is there,
// is given up, and tried a last time when the stay is over.
func TestAFolderThatNobodyTakes(t *testing.T) {
	t.Parallel()
	for no, c := range map[string]struct{ each, last int }{"413": {1, 0}, "500": {10, 10}, "503": {10, 10}} {
		t.Run(no, func(t *testing.T) {
			t.Parallel()
			y, sent := one(t), 0
			y.lost = true
			y.at.now.s.cfg.Limits.Idle = 100_000
			y.fault(slices.Repeat([]string{no}, 100)...)
			for _, mark := range []string{"a", "b"} {
				y.say(message("i"+mark, write(mark)))
				sent += c.each
				eventually(t, "sent", func() bool { return y.count("PUT of the work "+no) == sent })
			}
			y.pause()
			y.settle()
			y.end()
			if n := y.count("PUT of the work " + no); n != sent+c.last {
				t.Errorf("it is sent %d times: %q", n, y.heard)
			}
		})
	}
}

// What a daemon did not get to the project side the next one does, also when the stay was over by then.
func TestTheNextDaemonSavesTheFolder(t *testing.T) {
	t.Parallel()
	for _, over := range []bool{false, true} {
		for _, killed := range []bool{false, true} {
			t.Run(fmt.Sprintf("over %v, killed %v", over, killed), func(t *testing.T) {
				t.Parallel()
				y := one(t)
				y.fault(slices.Repeat([]string{"503"}, 1000)...)
				if over {
					y.say(message("i1", write("a"), step{Do: "sleep", Ms: 60_000}))
					y.until("wrote a")
					y.pause()
				} else {
					y.at.now.s.cfg.Limits.Idle = 100_000
					y.say(message("i1", write("a")))
				}
				eventually(t, "tried", func() bool { return y.count("PUT of the work 503") > 0 })
				y.at.stop(killed)
				y.fault()
				y.at.boot()
				eventually(t, "saved", func() bool { return y.count("PUT of the work") > 0 })
				y.pause()
				y.settle()
				y.end()
				if s := y.newest(); s == nil || !slices.Equal(s.marks, []string{"a"}) {
					t.Errorf("the project side has %+v", s)
				}
			})
		}
	}
}

// A stay that is over before it had its folder does not wait for ever for work that the one before it could not save. The
// next one saves it.
func TestAStayWithoutItsFolder(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.lost = true
	y.fault("413")
	y.say(message("i1", write("a")))
	y.settle()
	held := make(chan struct{})
	y.first(leases(func() error { <-held; return nil }))
	y.say(message("i2", harnesstest.Say("one")))
	eventually(t, "asked", func() bool { return y.count("LeaseGet") > 1 })
	y.pause()
	y.settle()
	close(held)
	y.resume("i3")
	y.settle()
	y.end()
	if s := y.newest(); s == nil || !slices.Equal(s.marks, []string{"a"}) || y.text() != "wrote a, one" {
		t.Errorf("the project side has %+v after %q", s, y.text())
	}
}

// A folder that the project side has is not sent once more, by the next daemon or the next stay, nor before its time.
func TestAFolderIsSavedOnce(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", write("a"), y.wait("end")))
	y.until("wrote a")
	time.Sleep(50 * time.Millisecond)
	y.goOn("end")
	y.settle()
	y.at.next(false)
	y.say(message("i2", step{Do: "end", Text: "completed"}))
	y.settle()
	y.end()
	if n := y.puts(); n != 1 || len(y.runs) != 2 {
		t.Errorf("in %d runs it is sent %d times", len(y.runs), n)
	}
}

// Nor is it when more is said before the answer comes.
func TestAFolderIsSavedOnceWhileMoreIsSaid(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.at.now.s.cfg.Limits.Idle = 100_000
	late := make(chan struct{})
	answer := sync.OnceFunc(func() { close(late) })
	defer answer()
	y.late = func() { <-late }
	y.fault("late")
	y.say(message("i1", write("a")))
	eventually(t, "sent", y.saved("a"))
	y.say(message("i2", harnesstest.Say("one"), y.wait("end")))
	y.until("one")
	answer()
	time.Sleep(30 * time.Millisecond)
	y.goOn("end")
	eventually(t, "sent again", func() bool { return y.puts() > 1 })
	y.pause()
	y.settle()
	y.end()
	if n := y.puts(); n != 2 {
		t.Errorf("after two turns it is sent %d times", n)
	}
}

// A project side that lost lines may have lost what was saved after them, so that is sent again.
// Bug: it was not when the answer to the first time came after the lines were lost.
func TestAProjectSideThatLostTheFolder(t *testing.T) {
	t.Parallel()
	for what, faults := range map[string][]string{"it has answered": nil, "it answers later": {"late"}} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.at.now.s.cfg.Limits.Idle = 100_000
			late := make(chan struct{})
			answer := sync.OnceFunc(func() { close(late) })
			defer answer()
			y.late = func() { <-late }
			y.fault(faults...)
			saved := func() bool { y.mu.Lock(); defer y.mu.Unlock(); return y.newest() != nil }
			y.say(message("i1", write("a")))
			eventually(t, "saved", saved)
			y.fall(1000)
			y.at.drop()
			y.at.connect()
			eventually(t, "the lines are sent again", func() bool { return y.text() != "" })
			answer()
			eventually(t, "saved again", saved)
			y.pause()
			y.settle()
			y.end()
			if s := y.newest(); s == nil || !slices.Equal(s.marks, []string{"a"}) {
				t.Errorf("the project side has %+v", s)
			}
		})
	}
}

// What an agent does in a long turn is saved on its way, so a computer that does not come back takes little of it with it.
// The save at the end of the turn comes all the same.
func TestALongTurnIsSavedOnItsWay(t *testing.T) {
	t.Parallel()
	for _, gone := range []bool{true, false} {
		t.Run(fmt.Sprintf("the computer is gone %v", gone), func(t *testing.T) {
			t.Parallel()
			limits := quick
			limits.Save = 20
			y := newStory(t, newServer(t), limits, 2)
			first, second := y.pcs[0], y.pcs[1]
			begins := step{Do: "sleep", Ms: 50}
			y.say(message("i1", begins, write("a"), y.wait("more"), write("b"), step{Do: "sleep", Ms: 60_000, Once: y.thread.Id}, write("c")))
			eventually(t, "saved", y.saved("a"))
			y.goOn("more")
			eventually(t, "saved once more", y.saved("a", "b"))
			if gone {
				first.drop()
			}
			y.move(second)
			eventually(t, "done elsewhere", func() bool { y.quiet(); return strings.Contains(y.text(), "wrote c") })
			if gone {
				first.connect()
			}
			y.settle()
			y.end()
			run := y.runs[len(y.runs)-1]
			if had := y.based[run]; !slices.Equal(had, []string{"a", "b"}) || y.told("lost with it") {
				t.Errorf("the next computer begins with %q, and the agent is told of what is lost: %v", had, y.told("lost with it"))
			}
			if k := slices.IndexFunc(y.saves, func(s *save) bool { return s.run == run }); len(y.saves[k].marks) == 2 {
				t.Error("the next computer saves the folder before anything was done there")
			}
		})
	}
}

// One that is on its way when the turn or the stay is over gives way to the last one, which others wait for.
func TestTheLastSaveWaitsForNoOther(t *testing.T) {
	t.Parallel()
	for _, paused := range []bool{false, true} {
		t.Run(fmt.Sprintf("paused in the middle %v", paused), func(t *testing.T) {
			t.Parallel()
			limits := quick
			limits.Save, limits.Idle = 2, 100_000
			y := newStory(t, newServer(t), limits, 1)
			held := make(chan struct{})
			defer close(held)
			y.late = func() { <-held }
			y.fault("late")
			y.say(message("i1", write("a"), y.wait("more"), write("b")))
			eventually(t, "saved on its way", y.saved("a"))
			if !paused {
				y.goOn("more")
				eventually(t, "saved when it is over", y.saved("a", "b"))
			}
			y.pause()
			y.settle()
			y.end()
		})
	}
}

// The next one does not come at once when the last was large or was refused.
func TestSavesOnTheWayAreFew(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		bytes int
		fault string
	}{"large": {20_000, ""}, "refused": {0, "413"}} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			limits := quick
			limits.Save = 2
			y := newStory(t, newServer(t), limits, 1)
			y.fault(c.fault)
			y.say(message("i1", write("a"), y.wait("more"), write("b"), y.wait("end")))
			y.until("wrote a")
			more := make([]byte, c.bytes)
			_, _ = rand.Read(more)
			y.put(more)
			eventually(t, "sent", func() bool {
				y.mu.Lock()
				defer y.mu.Unlock()
				s := y.newest()
				return s != nil && len(s.raw) > c.bytes || slices.Contains(y.heard, "PUT of the work 413")
			})
			n := y.puts()
			y.goOn("more")
			y.until("wrote b")
			time.Sleep(100 * time.Millisecond)
			if next := y.puts() - n; next > 0 {
				t.Errorf("%d more are sent at once", next)
			}
			y.goOn("end")
			y.settle()
			y.end()
		})
	}
}

// silent has the project side not answer some requests until it is back.
func (y *story) silent(to func(req *pb.Request) bool) (back func()) {
	var is atomic.Bool
	y.first(func(req *pb.Request) error {
		if is.Load() || !to(req) {
			return nil
		}
		return &wire.Error{Code: "unavailable", Message: "not now", Reason: "away"}
	})
	return func() { is.Store(true) }
}

// What was done before the agent asked a person is saved while it waits: the answer can come hours later.
func TestAFolderIsSavedWhileAPersonIsAsked(t *testing.T) {
	t.Parallel()
	limits := quick
	limits.Save = 100
	y := newStory(t, newServer(t), limits, 1)
	answer := y.silent(func(req *pb.Request) bool { return req.GetApprovalAsk() != nil })
	y.say(message("i1", write("a"), step{Do: "step", Text: "yes it"}))
	eventually(t, "saved", y.saved("a"))
	answer()
	y.settle()
	y.end()
}

// One is made only after a line that the project side has.
func TestASaveOnTheWayWaitsForItsLine(t *testing.T) {
	t.Parallel()
	limits := quick
	limits.Save = 2
	y := newStory(t, newServer(t), limits, 1)
	back := y.silent(func(req *pb.Request) bool { return len(req.GetRunLines().GetLines()) > 0 })
	y.say(message("i1", write("a"), y.wait("end")))
	eventually(t, "written", y.says("wrote a"))
	time.Sleep(100 * time.Millisecond)
	if n := y.puts(); n > 0 {
		t.Errorf("%d are sent", n)
	}
	back()
	eventually(t, "saved", y.saved("a"))
	y.goOn("end")
	y.settle()
	y.end()
}

// It takes a long turn: neither the time before the turn counts, nor that after the stay is over or without a daemon.
func TestNoSaveOnTheWayInAShortTurn(t *testing.T) {
	t.Parallel()
	hourAgo := func(y *story) { y.at.inside(func(l *life) { l.mid.last = time.Now().Add(-time.Hour) }) }
	for what, c := range map[string]struct {
		before, after func(t *testing.T, y *story)
		sent          int
	}{
		"the turn before was long ago": {before: func(t *testing.T, y *story) {
			t.Helper()
			y.say(message("i1", write("a")))
			eventually(t, "saved", y.saved("a"))
			hourAgo(y)
		}, sent: 1},
		"the stay is over": {after: func(t *testing.T, y *story) {
			t.Helper()
			y.pause()
			eventually(t, "saved", y.saved("b"))
			y.put([]byte("more"))
			hourAgo(y)
		}, sent: 1},
		"the daemon is another one": {after: func(_ *testing.T, y *story) { y.at.next(false) }},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.at.now.s.cfg.Limits.Idle = 100_000
			hear := y.silent(func(req *pb.Request) bool { return req.GetRunFinish() != nil })
			if c.before != nil {
				c.before(t, y)
			}
			y.say(message("i2", write("b"), y.wait("end")))
			y.until("wrote b")
			if c.after != nil {
				c.after(t, y)
			}
			time.Sleep(50 * time.Millisecond)
			if n := y.puts(); n != c.sent {
				t.Errorf("%d are sent", n)
			}
			hear()
			y.goOn("end")
			y.pause()
			y.settle()
			y.end()
		})
	}
}
