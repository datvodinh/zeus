package agents

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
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

// refuse has the project side take no lines of a run, or of any.
func refuse(run string, err error) func(*pb.Request) error {
	return func(req *pb.Request) error {
		if slices.ContainsFunc(req.GetRunLines().GetLines(), func(l *pb.AgentLine) bool { return run == "" || l.Run == run }) {
			return err
		}
		return nil
	}
}

var isAway = &wire.Error{Code: "unavailable", Message: "it is offline", Reason: "away"}

// The project side hears that a program runs before anything of it, how much a turn used before that it ended, and that
// the stay is over after everything else. The folder is saved once the end of the turn is known.
func TestWhatTheProjectSideHears(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"at once", "with the next connection", "once it is back"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			v := newServer(t)
			y := newStory(t, v, quick, 1)
			v.all.Store("http", func(r *http.Request) {
				y.mu.Lock()
				defer y.mu.Unlock()
				y.heard = append(y.heard, r.Method+" "+strings.Replace(r.URL.Path, y.runs[0], "<run>", 1))
			})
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
			saved := "PUT /v1/checkpoints/<run>"
			is := func() bool {
				y.mu.Lock()
				defer y.mu.Unlock()
				return slices.Contains(y.heard, saved)
			}
			for k := 0; k < 5000 && !is(); k++ {
				time.Sleep(time.Millisecond) // a daemon that ends takes its upload with it
			}
			y.end()
			got := slices.DeleteFunc(slices.Clone(y.heard), func(what string) bool { return what == "RunLines" || what == "LeaseGet" || what == "AgentTool" })
			if last := y.heard[len(y.heard)-1]; last != "RunFinish" && last != saved {
				t.Errorf("the last thing is %s", last)
			}
			if at := slices.Index(got, saved); at < slices.Index(got, "RunLines the end of a turn") {
				t.Errorf("the folder is not saved after the end of the turn is known: %q", got)
			}
			got = slices.Compact(slices.DeleteFunc(got, func(what string) bool { return what == saved }))
			if want := []string{"RunAccept", "UsageReport", "RunLines the end of a turn", "RunFinish"}; !slices.Equal(got, want) {
				t.Errorf("it hears %q, not %q", got, want)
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
				case req.GetRunLines() != nil && away && there["question"] == "" && y.text() != "":
					return isAway
				case req.GetRunLines() != nil:
					time.Sleep(10 * time.Millisecond)
				}
				return nil
			}
			y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 40}, harnesstest.Say("two"), used("allowed", "5h"), used("limited", "5h"),
				harnesstest.Say("three"), used("limited", "week"), harnesstest.Say("four"), step{Do: "sleep", Ms: 5}, step{Do: "step", Text: "yes"}))
			y.settle()
			y.end()
			want := map[string]string{"allowed 5h": "one, two", "limited 5h": "one, two", "limited week": "one, two, three", "question": "one, two, three, four"}
			if away {
				want["question"] = "one"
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
	for range 2000 {
		y.mu.Lock()
		over := len(y.lines) > 0 && !y.lines[len(y.lines)-1].More
		y.mu.Unlock()
		if over {
			break
		}
		time.Sleep(time.Millisecond)
	}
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
	if want := "could not start gemini-cli: No Gemini key on this computer: set GEMINI_API_KEY in the daemon's environment"; y.failed != want {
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
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 20}, harnesstest.Say("two")))
	y.until("one")
	y.mu.Lock()
	y.before = refuse(y.runs[0], wire.Errf("bad_request", "it is no journal"))
	y.mu.Unlock()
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
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 20}, harnesstest.Say("two"), step{Do: "sleep", Ms: 60_000}))
	y.until("one")
	y.mu.Lock()
	y.before = refuse("", wire.Errf("not_found", "no such run"))
	y.paused = true
	y.mu.Unlock()
	for end := time.Now().Add(10 * time.Second); len(y.at.now.s.IDs()) > 0; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("its agent goes on")
		}
	}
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
	for end := time.Now().Add(5 * time.Second); other.Alive(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("nobody ends it")
		}
	}
	y.end()
}

// Nothing is left of a project that was deleted, and everything of the others.
func TestADeletedProject(t *testing.T) {
	t.Parallel()
	y := one(t)
	s, talks := y.at.now.s, filepath.Join(y.at.dir, "talks")
	y.say(message("i1", harnesstest.Say("one"), step{Do: "sleep", Ms: 60_000}))
	for !strings.Contains(y.text(), "one") {
		time.Sleep(time.Millisecond)
	}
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
	if len(y.runs) != 2 || !y.has(2, "LeaseGet") || !strings.HasSuffix(y.text(), "39, then") {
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
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		if _, err := os.Stat(first); err != nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("it keeps all")
		}
	}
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
		has := true
		for end := time.Now().Add(time.Second); has && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if has, err = c.now.s.db.Has(y.thread.Id); err != nil {
				t.Fatal(err)
			}
		}
		if has != k.here {
			t.Errorf("after %v it is here: %v", k.old, has)
		}
		time.Sleep(20 * time.Millisecond)
		if _, err := os.Stat(talk); (err == nil) != k.here {
			t.Errorf("after %v the talk is here: %v", k.old, err)
		}
	}
	y.lines = nil
	y.end()
}

// A keeper reaches the broker's push gate through the daemon that is there.
func TestThePushGate(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	y := newStory(t, v, quick, 1)
	pushed := make(chan string, 1)
	v.all.Store("http", func(r *http.Request) {
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			pushed <- r.URL.Path + " " + string(b)
		}
	})
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	for range 2 { // each daemon has it at the same path
		c := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", gatePath(y.at.dir))
		}}}
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://gate/github.com/o/r.git/git-receive-pack", strings.NewReader("pack"))
		req.SetBasicAuth("x", "a permit")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if got := <-pushed; got != "/v1/push/o/r/git-receive-pack pack" {
			t.Errorf("the broker gets %q", got)
		}
		y.at.stop(false)
		// A daemon that is killed leaves it there.
		if err := os.WriteFile(gatePath(y.at.dir), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		y.at.boot()
	}
	y.end()
	if path := gatePath("/" + strings.Repeat("a long way/", 20)); len(path) > 100 {
		t.Errorf("no socket can be at %s", path)
	}
}

// Only what an agent did here is on this computer: a daemon that never had one has no journals.
func TestNoAgentNoJournals(t *testing.T) {
	t.Parallel()
	y := one(t)
	c := y.at
	c.now.s.Forget("p1")
	if c.now.s.Input(&pb.RunInput{Run: "r1"}) || c.now.s.Cancel("r1", "moved") {
		t.Error("it knows of a run that is not here")
	}
	c.now.s.Close()
	c.now.s.Close()
	c.now.s.Assigned(&pb.RunAssigned{Run: &pb.Run{Id: "r1"}, Thread: y.thread, Agent: &pb.AgentStay{}})
	c.drop()
	if es, _ := os.ReadDir(c.dir); slices.ContainsFunc(es, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), "agents.db") }) {
		t.Errorf("there is %v", es)
	}
	_ = os.RemoveAll(c.dir)
}
