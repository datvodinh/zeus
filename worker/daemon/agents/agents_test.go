package agents

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/harness/harnesstest"
)

func one(t *testing.T) *story {
	t.Helper()
	return newStory(t, newServer(t), quick, 1)
}

func message(id string, steps ...step) *pb.AgentItem {
	return &pb.AgentItem{Id: id, From: "human", Text: harnesstest.Script(steps...)}
}

// refuse has the project side take no lines of a run.
func refuse(run string, err error) func(*pb.Request) error {
	return func(req *pb.Request) error {
		if slices.ContainsFunc(req.GetRunLines().GetLines(), func(l *pb.AgentLine) bool { return l.Run == run }) {
			return err
		}
		return nil
	}
}

var isAway = &wire.Error{Code: "unavailable", Message: "it is offline", Reason: "away"}

// The project side hears that a program runs before anything of it, how much a turn used before that it ended, and that
// the stay is over after everything else. The folder is saved once, when the end of the turn is known.
func TestWhatTheProjectSideHears(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"at once", "with the next connection", "once it is back"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			var kinds sync.Map
			accepted := make(chan struct{})
			y.before = func(req *pb.Request) error {
				if _, was := kinds.LoadOrStore(fmt.Sprintf("%T", req.Params), true); was {
					return nil
				}
				if req.GetUsageReport() != nil {
					time.Sleep(30 * time.Millisecond) // it uses more meanwhile
				}
				if req.GetRunAccept() != nil {
					close(accepted)
				}
				if how == "once it is back" {
					return isAway
				}
				return nil
			}
			y.say(message("i1", step{Do: "sleep", Ms: 40}, harnesstest.Say("one"), step{Do: "usage", Text: "some"}, step{Do: "sleep", Ms: 10}, step{Do: "usage", Text: "more"}))
			if <-accepted; how == "with the next connection" {
				time.Sleep(10 * time.Millisecond)
				y.at.drop()
				time.Sleep(60 * time.Millisecond)
				y.at.connect()
			}
			y.settle()
			y.end()
			got := slices.DeleteFunc(slices.Clone(y.heard), func(what string) bool { return what == "RunLines" || what == "LeaseGet" || what == "memory_brief" })
			if want := []string{"RunAccept", "UsageReport", "RunLines the end of a turn", "PUT of the work", "RunFinish"}; !slices.Equal(slices.Compact(got), want) || y.count("PUT of the work") != 1 {
				t.Errorf("it hears %q, not %q", got, want)
			}
			if last := y.heard[len(y.heard)-1]; last != "RunFinish" {
				t.Errorf("the last thing is %s", last)
			}
			if y.used != "more" {
				t.Errorf("the last it hears of what was used is %q", y.used)
			}
		})
	}
}

// A person is asked after what the agent said before it asked, unless that does not get there. A limit is told between
// what was said before it and after it, and after what was used before it, which says that the limit is a new one.
func TestWhatIsToldInItsPlace(t *testing.T) {
	t.Parallel()
	used := func(status, window string) step {
		return step{Do: "usage", Text: window, Args: fmt.Appendf(nil, "%q", status)}
	}
	for _, away := range []bool{false, true} {
		t.Run(fmt.Sprintf("the lines get there: %v", !away), func(t *testing.T) {
			t.Parallel()
			y := one(t)
			var mu sync.Mutex
			there := map[string]string{} // what the project side had by then
			y.before = func(req *pb.Request) error {
				mu.Lock()
				defer mu.Unlock()
				switch {
				case req.GetApprovalAsk() != nil:
					there["question"] = y.text()
				case req.GetUsageReport() != nil:
					u := req.GetUsageReport().Usage
					there[u.Status+" "+u.Window] = y.text()
				case away && there["question"] == "" && slices.ContainsFunc(req.GetRunLines().GetLines(), func(l *pb.AgentLine) bool { return l.Event.GetAgentMessage().GetText() == "four" }):
					return isAway
				case req.GetRunLines() != nil:
					time.Sleep(10 * time.Millisecond)
				}
				return nil
			}
			y.say(message("i1", harnesstest.Say("one"), harnesstest.Say("two"), used("allowed", "5h"), used("limited", "5h"),
				harnesstest.Say("three"), used("limited", "week"), harnesstest.Say("four"), step{Do: "sleep", Ms: 5}, step{Do: "step", Text: "yes"}))
			y.settle()
			y.end()
			want := map[string]string{"allowed 5h": "one, two", "limited 5h": "one, two", "limited week": "one, two, three", "question": "one, two, three, four"}
			if away {
				want["question"] = "one, two, three"
			}
			if !maps.Equal(there, want) {
				t.Errorf("the project side had %q, not %q", there, want)
			}
		})
	}
}

// An open editor follows who has the folder, the agent or the person.
func TestWhoHasTheFolder(t *testing.T) {
	t.Parallel()
	y := one(t)
	var mu sync.Mutex
	var busy []bool
	s := y.at.now.s
	s.cfg.OnTurn = func(thread string) {
		mu.Lock()
		defer mu.Unlock()
		busy = append(busy, s.Busy(thread))
	}
	y.say(message("i1", harnesstest.Say("one")))
	eventually(t, "at the end of the turn", func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		return len(y.lines) > 0 && !y.lines[len(y.lines)-1].More
	})
	y.say(message("i2", harnesstest.Say("two")))
	y.settle()
	y.say(message("i3", harnesstest.Say("three"), step{Do: "sleep", Ms: 60_000}))
	y.until("three")
	y.pause()
	y.settle()
	y.end()
	if want := []bool{true, false, true, false, true, false}; !slices.Equal(busy, want) {
		t.Errorf("the agent works: %v, not %v", busy, want)
	}
}

// A program that there cannot be fails the thread at once, and says why in the words the person gets today.
func TestAProgramThatThereCannotBe(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	y := one(t)
	y.harness = "gemini-cli"
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	y.end()
	if want := "could not start gemini-cli: No Gemini key on this machine: set GEMINI_API_KEY in the daemon's environment"; y.failed != want {
		t.Errorf("it failed with %q, not %q", y.failed, want)
	}
	if n := y.programs(); n != 1 {
		t.Errorf("it was tried with %d programs", n)
	}
}

// Lines that the project side does not take are not sent again by the next stay, and nothing else is left of this one.
func TestAJournalThatIsRefused(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), y.wait("refused"), harnesstest.Say("two")))
	y.until("one")
	y.first(refuse(y.runs[0], wire.Errf("bad_request", "it is no journal")))
	y.goOn("refused")
	y.settle()
	if stays, err := y.at.now.s.db.Stays(); len(stays) > 0 || err != nil || len(y.at.boxes()) > 0 {
		t.Errorf("left are %d stays (%v) and %v", len(stays), err, y.at.boxes())
	}
	if want := "fake cannot go on: the project does not take its journal: it is no journal"; y.failed != want {
		t.Errorf("it failed with %q, not %q", y.failed, want)
	}
	y.mu.Lock()
	y.failed = ""
	y.mu.Unlock()
	y.say(message("i2", harnesstest.Say("three")))
	y.settle()
	y.end()
	if words := y.text(); !strings.HasSuffix(words, "three") {
		t.Errorf("the next one says %q", words)
	}
}

// Nobody takes the lines of a thread that was deleted. Its agent ends, and nothing is told of it.
func TestADeletedThread(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
	y.until("one")
	y.first(func(req *pb.Request) error {
		if req.GetRunLines() != nil {
			return wire.Errf("not_found", "no such run")
		}
		return nil
	})
	y.mu.Lock()
	y.paused = true
	y.mu.Unlock()
	y.at.drop()
	y.at.connect()
	y.gone(t)
	y.lines = nil
	y.end()
	if y.failed != "" || slices.Contains(y.heard, "RunFinish") {
		t.Errorf("it failed with %q after %q", y.failed, y.heard)
	}
}

// What belongs to one agent of a computer is nothing to another one.
func TestAnotherAgentsBox(t *testing.T) {
	t.Parallel()
	y := one(t)
	c := y.at
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	other, err := c.keep(t.Context(), filepath.Join(c.dir, "boxes"), "another", "r1")
	if err != nil {
		t.Fatal(err)
	}
	line, err := other.Open(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer line.Close()
	y.say(message("i2", harnesstest.Say("two")))
	y.settle()
	if !other.Alive() {
		t.Error("its keeper was ended")
	}
	c.next(false) // nobody has it now
	eventually(t, "ended", func() bool { return !other.Alive() })
	y.end()
}

// Nothing is left of a project that was deleted, and everything of the others.
func TestADeletedProject(t *testing.T) {
	t.Parallel()
	y := one(t)
	s, talks := y.at.now.s, filepath.Join(y.at.dir, "talks")
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
	y.until("one")
	d := s.db.Agent("other")
	d.Begins(&disk.Stay{Project: "p2", Run: "r1", Assigned: []byte("it")})
	err := errors.Join(d.Replace(0, []agent.Line{{N: 1, Stay: "r1", Kind: agent.KindStay}}), d.Over(), os.MkdirAll(talks, 0o700))
	for _, name := range []string{y.thread.Id, "other", "nobody"} {
		err = errors.Join(err, os.WriteFile(filepath.Join(talks, name+".md"), []byte("a talk"), 0o600))
	}
	if err != nil {
		t.Fatal(err)
	}
	s.Forget("") // that is the project of the story
	if ids := s.IDs(); len(ids) > 0 {
		t.Errorf("%v still go on", ids)
	}
	if es, _ := os.ReadDir(talks); len(es) != 1 || es[0].Name() != "other.md" {
		t.Errorf("left of the talks: %v", es)
	}
	for name, want := range map[string]bool{y.thread.Id: false, "other": true} {
		if has, err := s.db.Has(name); has != want || err != nil {
			t.Errorf("the journal of %s is here: %v (%v)", name, has, err)
		}
	}
	y.mu.Lock()
	y.paused = true
	y.stop("")
	y.lines = nil
	y.mu.Unlock()
	y.end()
}

// On a computer that was removed the agents end though nobody is there to hear it, and the next daemon has none of them.
func TestEveryAgentEndsForGood(t *testing.T) {
	t.Parallel()
	for _, connected := range []bool{false, true} {
		y := one(t)
		y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
		y.until("one")
		if !connected {
			y.at.drop()
		}
		s := y.at.now.s
		from := time.Now()
		s.End()
		if took := time.Since(from); took > 30*time.Second {
			t.Errorf("connected %v: it took %v", connected, took)
		}
		if left := y.at.boxes(); len(left) > 0 {
			t.Errorf("connected %v: %v are left", connected, left)
		}
		if err := s.Open(t.Context()); err != nil {
			t.Fatal(err)
		}
		if ids := s.IDs(); len(ids) > 0 {
			t.Errorf("connected %v: %v go on", connected, ids)
		}
		if has, err := s.db.Has(y.thread.Id); !has || err != nil {
			t.Errorf("connected %v: its journal is here: %v (%v)", connected, has, err)
		}
		s.Close()
	}
}

// A journal goes to the project side in pieces that a connection takes.
func TestALongJournalGoesInPieces(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.at.drop()
	for k := range 12 {
		y.say(message(fmt.Sprint("i", k), harnesstest.Say(fmt.Sprint(k)+strings.Repeat(" long", 200_000))))
	}
	y.at.connect()
	y.settle()
	y.end()
	if y.most > 5<<20 {
		t.Errorf("one piece has %d bytes", y.most)
	}
	if words, _ := y.words(); len(words) != 12 {
		t.Errorf("%d of 12 words arrived", len(words))
	}
}

// A computer that an agent comes to has its whole journal at once.
func TestALongJournalComesInPieces(t *testing.T) {
	t.Parallel()
	y := newStory(t, newServer(t), quick, 2)
	var words []step
	for k := range 40 {
		words = append(words, harnesstest.Say(fmt.Sprint(k)))
	}
	y.say(message("i1", words...))
	y.settle()
	y.move(y.pcs[1])
	y.say(message("i2", harnesstest.Say("then")))
	y.settle()
	y.end()
	if len(y.runs) != 2 || y.count("LeaseGet") != 2 || !strings.HasSuffix(y.text(), "39, then") {
		t.Errorf("after %d runs it has said %q", len(y.runs), y.text())
	}
}

// A keeper hears how far the journal has what it wrote down, and does not keep that.
func TestWhatAKeeperKeeps(t *testing.T) {
	t.Parallel()
	y := one(t)
	long := harnesstest.Say(strings.Repeat("long ", 100_000))
	y.say(message("i1", long, long, long, long, harnesstest.Say("end"), step{Do: "sleep", Ms: 60_000}))
	y.until("end")
	first := filepath.Join(y.at.dir, "boxes", y.at.boxes()[0], fmt.Sprintf("%020d", 1))
	eventually(t, "given up", func() bool {
		_, err := os.Stat(first)
		return err != nil
	})
	y.pause()
	y.settle()
	y.end()
}

// A talk that is too long to be told whole is in a file for the next program, and it goes with the journal.
func TestALongTalkIsKept(t *testing.T) {
	t.Parallel()
	y := newStory(t, newServer(t), quick, 2)
	y.say(message("i1", harnesstest.Say("the start"+strings.Repeat(" and so on", 40_000))))
	y.settle()
	y.move(y.pcs[1])
	y.say(message("i2", harnesstest.Say("two")))
	y.settle()
	talk, err := os.ReadFile(filepath.Join(y.pcs[1].dir, "talks", y.thread.Id+".md"))
	if err != nil || !bytes.Contains(talk, []byte("the start and so on")) {
		t.Errorf("the talk is %d bytes long (%v)", len(talk), err)
	}
	y.end()
}

// A journal is here for a week after its agent's last stay, and a long talk as long as the journal.
func TestAnOldJournalGoes(t *testing.T) {
	t.Parallel()
	y := one(t)
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	c := y.at
	path, talk := filepath.Join(c.dir, "agents.db"), filepath.Join(c.dir, "talks", y.thread.Id+".md")
	if err := errors.Join(os.MkdirAll(filepath.Dir(talk), 0o700), os.WriteFile(talk, []byte("a talk"), 0o600)); err != nil {
		t.Fatal(err)
	}
	for _, k := range []struct {
		old  time.Duration
		here bool
	}{{kept - time.Hour, true}, {kept + time.Hour, false}} {
		c.now.s.Close()
		c.drop()
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE stays SET at = ?`, time.Now().Add(-k.old).UnixMilli()); err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
		c.boot()
		here := func() (journal, long bool) {
			journal, err := c.now.s.db.Has(y.thread.Id)
			if err != nil {
				t.Fatal(err)
			}
			_, err = os.Stat(talk)
			return journal, err == nil
		}
		if !k.here {
			eventually(t, "gone", func() bool { journal, long := here(); return !journal && !long })
			continue
		}
		time.Sleep(time.Second)
		if journal, long := here(); !journal || !long {
			t.Errorf("after %v the journal is here: %v, and the talk: %v", k.old, journal, long)
		}
	}
	y.lines = nil
	y.end()
}

// A project side of before 1.30 gives a run without an agent, and waits until it hears of that.
func TestARunWithoutAnAgentFails(t *testing.T) {
	t.Parallel()
	y := one(t)
	why := make(chan string, 1)
	y.before = func(req *pb.Request) error {
		why <- req.GetRunFinish().GetError()
		return wire.Errf("conflict", "it is over")
	}
	y.at.now.s.Assigned(&pb.RunAssigned{Run: &pb.Run{Id: "r1", Harness: "codex"}, Thread: y.thread})
	if got := <-why; !strings.HasPrefix(got, "could not start codex: the project's machine has an older version") {
		t.Errorf("it failed with %q", got)
	}
	if ids := y.at.now.s.IDs(); len(ids) != 0 {
		t.Errorf("the heartbeat has %q", ids)
	}
	y.end()
}

// Only what an agent did here is on this computer: a daemon that never had one has no journals.
func TestNoAgentNoJournals(t *testing.T) {
	t.Parallel()
	y := one(t)
	c := y.at
	c.now.s.Forget("p1")
	c.now.s.Input(&pb.RunInput{Run: "r1"})
	c.now.s.Cancel("r1", "moved")
	c.now.s.Close()
	c.now.s.Close()
	c.now.s.Assigned(&pb.RunAssigned{Run: &pb.Run{Id: "r1"}, Thread: y.thread, Agent: &pb.AgentStay{}})
	c.drop()
	if es, _ := os.ReadDir(c.dir); slices.ContainsFunc(es, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), "agents.db") }) {
		t.Errorf("there is %v", es)
	}
	_ = os.RemoveAll(y.dir)
}
