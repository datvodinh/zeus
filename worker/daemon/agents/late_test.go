package agents

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness/harnesstest"
	"example.com/app/worker/daemon/keeper/apart"
)

func beside(text string) *pb.StreamEvent {
	return &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}
}

func (y *story) gone(t *testing.T) {
	t.Helper()
	eventually(t, "gone", func() bool { return len(y.at.now.s.IDs()) == 0 })
}

// What is said to an agent, or done in its name, while it has no core is for the next one. Otherwise it is there at once.
func TestWhatComesBetweenTwoLives(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), y.wait("later"), harnesstest.Say("two")))
	y.until("one")
	here := y.at.stay()
	here.say(beside("at once"))
	y.until("at once")
	y.at.breaks()
	here.take([]*pb.AgentItem{message("i2", harnesstest.Say("three"))})
	here.say(beside("later"))
	y.goOn("later")
	y.settle()
	y.end()
	if words := y.text(); words != "one, at once, later, two, three" {
		t.Errorf("it says %q", words)
	}
}

// An assignment that comes again brings what waits by then.
func TestAnAssignmentThatComesAgain(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), y.wait("again")))
	y.until("one")
	again := proto.CloneOf(y.run)
	again.Agent = &pb.AgentStay{Items: []*pb.AgentItem{message("i2", harnesstest.Say("two"))}}
	y.at.now.s.Assigned(again)
	y.goOn("again")
	y.settle()
	y.end()
	if words := y.text(); words != "one, two" {
		t.Errorf("it says %q", words)
	}
}

// A run that another one has replaced before it was here leaves nothing, and nothing is told of it.
func TestAnAssignmentThatIsLate(t *testing.T) {
	t.Parallel()
	y := one(t)
	run := &pb.Run{Id: "late", Harness: "fake", Machine: y.at.name}
	y.at.now.s.Assigned(&pb.RunAssigned{Run: run, Thread: y.thread, Agent: &pb.AgentStay{Lines: 3}})
	y.gone(t)
	y.end()
	told := slices.DeleteFunc(y.heard, func(what string) bool {
		return slices.Contains([]string{"LeaseGet", "JournalGet", "memory_brief"}, what)
	})
	if len(told) > 0 || len(y.errors) > 0 {
		t.Errorf("the project side hears %q after %q", told, y.errors)
	}
}

// A thread's folder is there while its journal is still being opened: a person can open an editor on it at once, however
// slow the disk is.
func TestAFolderDoesNotWaitForTheJournal(t *testing.T) {
	t.Parallel()
	y := one(t)
	other, err := apart.Lock(filepath.Join(y.at.dir, "agents.db.lock"))
	if other == nil {
		t.Fatalf("the journals: %v", err)
	}
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "a folder", func() bool {
		_, err := os.Stat(filepath.Join(y.at.dir, "work", y.thread.Id))
		return err == nil
	})
	if err := other.Close(); err != nil {
		t.Fatal(err)
	}
	y.settle()
	y.end()
	if words := y.text(); words != "one" {
		t.Errorf("it says %q", words)
	}
}

// A life that ends while the folder is being made, as when the journal cannot be written for a while, ends that too. The
// next one has it made from the beginning.
func TestAFolderThatALifeLeftUnmade(t *testing.T) {
	t.Parallel()
	y := one(t)
	held := make(chan struct{})
	y.first(leases(func() error { <-held; return nil }))
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "asked", func() bool { return y.count("LeaseGet") > 0 && y.received() })
	journals, err := sql.Open("sqlite", filepath.Join(y.at.dir, "agents.db")+"?_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = journals.Close() }()
	if _, err := journals.Exec(`CREATE TRIGGER full BEFORE INSERT ON lines BEGIN SELECT RAISE(ABORT, 'the disk is full'); END`); err != nil {
		t.Fatal(err)
	}
	y.say(message("i2", harnesstest.Say("two")))
	eventually(t, "without a life", func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		return len(y.errors) > 0
	})
	if _, err := journals.Exec(`DROP TRIGGER full`); err != nil {
		t.Fatal(err)
	}
	close(held)
	y.settle()
	y.end()
	if words := y.text(); words != "one, two" || y.failed != "" {
		t.Errorf("it says %q, and failed with %q", words, y.failed)
	}
}

// A run that the project side ended, before it heard that its program runs, ends here too. Its lines are still told.
func TestARunThatIsOver(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.first(func(req *pb.Request) error {
		if req.GetRunAccept() == nil {
			return nil
		}
		y.mu.Lock()
		defer y.mu.Unlock()
		y.runsOn = true
		return wire.Errf("conflict", "the run has ended")
	})
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
	eventually(t, "begun", func() bool { return len(y.at.now.s.IDs()) > 0 })
	y.gone(t)
	y.pause()
	y.end()
	if words := y.text(); words != "one" && words != "" {
		t.Errorf("it says %q", words)
	}
}

// Bug: a run whose agent another one had sent its lines again and again until it was over here, which takes a while on a
// computer that is busy: hundreds of requests a second.
func TestARunWhoseAgentAnotherOneHas(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), y.wait("more"), harnesstest.Say("two")))
	y.until("one")
	s, busy, sent := y.at.stay(), make(chan struct{}), atomic.Int32{}
	y.first(func(req *pb.Request) error {
		if len(req.GetRunLines().GetLines()) == 0 {
			return nil
		}
		sent.Add(1)
		s.do(func(*life) error { <-busy; return nil })
		return wire.Errf("conflict", "another run has the agent now")
	})
	y.mu.Lock()
	y.paused = true
	y.mu.Unlock()
	y.goOn("more")
	eventually(t, "sent", func() bool { return sent.Load() > 0 })
	time.Sleep(50 * time.Millisecond)
	if n := sent.Load(); n != 1 {
		t.Errorf("its lines were sent %d times", n)
	}
	close(busy)
	y.gone(t)
	y.lines = nil
	y.end()
}

// A person can end a thread whose place cannot be made ready, as when the project side is away.
func TestAStayThatEndsBeforeItsPlaceIsReady(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.first(leases(func() error { return isAway }))
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "asked", func() bool { return y.count("LeaseGet") > 1 })
	y.pause()
	y.gone(t)
	y.end()
}

// A new connection brings the project side the lines that it lost, as one does that goes on with older records than
// before, and no others.
func TestLinesThatTheProjectSideLost(t *testing.T) {
	t.Parallel()
	limits := quick
	limits.Idle = 100_000
	y := newStory(t, newServer(t), limits, 1)
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "said", y.rests("one"))
	for _, lost := range []int{0, 4} {
		eventually(t, "told", func() bool {
			var has uint64
			y.at.inside(func(l *life) { has, _ = l.disk.Stored() })
			y.mu.Lock()
			defer y.mu.Unlock()
			return has == uint64(len(y.lines))
		})
		y.at.drop()
		y.fall(lost)
		first, asked, has := uint64(len(y.lines)), false, uint64(len(y.lines))
		y.first(func(req *pb.Request) error {
			if l := req.GetRunLines(); l != nil {
				if asked = true; len(l.Lines) > 0 {
					first = min(first, l.After)
				}
			}
			return nil
		})
		y.at.connect()
		eventually(t, "asked", func() bool {
			y.mu.Lock()
			defer y.mu.Unlock()
			return asked
		})
		word := fmt.Sprintf("after %d", lost)
		y.say(message(word, harnesstest.Say(word)))
		eventually(t, "there again", y.rests(word))
		if y.first(nil); first != has || !strings.HasPrefix(y.text(), "one") {
			t.Errorf("without %d lines it gets those after %d, not %d, and has %q", lost, first, has, y.text())
		}
	}
	y.pause()
	y.settle()
	y.end()
}

// A line that breaks now and then is no reason to end a program: each time it was heard before.
func TestALineThatBreaksNowAndThen(t *testing.T) {
	t.Parallel()
	y := one(t)
	var steps []step
	for k := range 6 {
		word := fmt.Sprint("word ", k)
		steps = append(steps, harnesstest.Say(word), y.wait(word))
	}
	y.say(message("i1", steps...))
	for k := range 6 {
		word := fmt.Sprint("word ", k)
		y.until(word)
		y.at.breaks()
		y.goOn(word)
	}
	y.settle()
	y.end()
	if n := y.programs(); n != 1 {
		t.Errorf("%d programs say %q", n, y.text())
	}
}

// A keeper that does not come is asked for again, and one that does not end when it should is ended.
func TestAKeeperThatDoesNotDoItsPart(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.ends = time.Duration(2*shutWait) * 2 * time.Millisecond
	tried := 0
	y.keeps = func() error {
		if tried++; tried < 3 {
			return errors.New("not now")
		}
		return nil
	}
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	y.end()
	if tried != 3 || y.text() != "one" || y.failed != "" || len(y.runs) != 1 {
		t.Errorf("after %d times it says %q in %d runs, and failed with %q", tried, y.text(), len(y.runs), y.failed)
	}
	if len(y.errors) > 0 {
		t.Errorf("errors: %q", y.errors)
	}
}

// What git asks for and what a step may do is answered by the project side, also with a no.
func TestWhatIsNotAllowed(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", step{Do: "git", Args: []byte(`{"host":"example.com"}`)}, step{Do: "step", Text: "no that"}, step{Do: "step", Text: "this"}))
	y.settle()
	y.end()
	if want := "git: 0 forbidden: not example.com, step: deny not that, step: allow "; y.text() != want {
		t.Errorf("it is told %q, not %q", y.text(), want)
	}
}

// An order that ends something is not kept waiting by the one before it, also when it was there before that was begun.
func TestAnUrgentOrderDoesNotWait(t *testing.T) {
	b := &box{ctx: t.Context(), orders: []agent.Order{{Do: agent.Start}, {Do: agent.Kill}}}
	if o, ctx, ok := b.next(); !ok || o.Do != agent.Start || ctx.Err() == nil {
		t.Errorf("%s goes on, %v", o.Do, ctx.Err())
	}
}

// A stay begins once the one before it is gone: they have one journal, and that one may still have a keeper made.
func TestAStayWaitsForTheOneBefore(t *testing.T) {
	t.Parallel()
	y := one(t)
	var making sync.Mutex
	made, both := make(chan struct{}, 9), false
	y.keeps = func() error {
		making.Lock()
		defer making.Unlock()
		made <- struct{}{}
		time.Sleep(40 * time.Millisecond)
		return nil
	}
	y.first(func(req *pb.Request) error {
		if req.GetJournalGet() != nil {
			if both = !making.TryLock(); !both {
				making.Unlock()
			}
		}
		return nil
	})
	y.say(message("i1", harnesstest.Say("one")))
	<-made
	eventually(t, "told", func() bool { return y.count("RunLines") > 0 })
	y.move(y.at)
	y.settle()
	y.end()
	if both || y.count("JournalGet") != 1 || y.text() != "one" {
		t.Errorf("both at once %v, the agent says %q and the project side hears %q", both, y.text(), y.heard)
	}
}

// Why there cannot be a program is said once, with its end, and not of one that the keeper had started before.
func TestWhyThereIsNoProgram(t *testing.T) {
	const why = "nobody signed in"
	other, did, end := &agent.Record{Session: "s1"}, &agent.Record{Did: "start:p1"}, &agent.Record{Ended: true}
	for _, c := range []struct {
		what string
		is   []*agent.Record
		want []string
	}{
		{"it never was", []*agent.Record{other, end, end}, []string{"", why, ""}},
		{"it was there", []*agent.Record{other, did, end}, []string{"", "", ""}},
	} {
		b := &box{}
		b.refuse(why)
		var got []string
		for _, r := range c.is {
			got = append(got, b.refused(r))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s, and it says %q", c.what, got)
		}
	}
}

// files is the list of what its project has: nothing.
func (y *story) files(w http.ResponseWriter) {
	y.mu.Lock()
	y.heard = append(y.heard, "files")
	y.mu.Unlock()
	_, _ = w.Write([]byte(`{"files":[]}`))
}

// What is said to an agent can be about a file that its project has only since then. So the project's files are asked for
// again before it hears that, however it came here, and before a program that begins after an answer.
func TestWhatIsSaidComesWithTheProjectsFiles(t *testing.T) {
	t.Parallel()
	limits := quick
	limits.Idle = 100_000
	y := newStory(t, newServer(t), limits, 1)
	y.thread.Project = "prj_1"
	hears := func(word string, want int, how func(i *pb.AgentItem), steps ...step) {
		t.Helper()
		how(message(word, append(steps, harnesstest.Say(word))...))
		eventually(t, "said "+word, y.rests(word))
		// The clock of Windows stands still for moments, and what may be from before is asked for again.
		if n := y.count("files"); n < want || n > want && runtime.GOOS != "windows" {
			t.Errorf("they are asked for %d times until it says %q, not %d", n, word, want)
		}
	}
	hears("with the stay", 1, y.say)
	hears("later", 2, y.say)
	hears("with the answer to its lines", 3, func(i *pb.AgentItem) {
		y.mu.Lock()
		y.items, y.mail = append(y.items, i), append(y.mail, i)
		y.mu.Unlock()
		y.at.stay().say(beside("a line"))
	})
	hears("in the next program", 5, y.say, step{Do: "call", Text: "mark", Args: []byte(`"it"`)}, step{Do: "die", Text: "gone", Once: y.thread.Id})
	y.pause()
	y.settle()
	y.end()
}
