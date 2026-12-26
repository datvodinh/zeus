package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness/harnesstest"
)

type step = harnesstest.Step

// story is a thread as the project side has it, with the computers that it can be on.
type story struct {
	t       rapid.TB
	v       *server
	thread  *pb.Thread
	wake    string // of the coordinator, if it is one
	harness string
	login   string // what its programs run on
	limits  agent.Limits
	dir     string // has that of each computer

	mu     sync.Mutex
	pcs    []*pc
	at     *pc
	items  []*pb.AgentItem // all that was ever said
	mail   []*pb.AgentItem // those that are in no line yet
	lines  []*pb.AgentLine
	run    *pb.RunAssigned // that has the agent, if any
	runs   []string
	given  int  // assignments of them
	runsOn bool // it was accepted
	paused bool
	failed string            // why, when it came to that
	done   map[string]string // calls that were carried out, and what came of them
	asked  map[string]int    // questions, and how often they came
	heard  []string          // what was asked for, in order
	most   int               // bytes in one request
	used   string            // the last that was heard of it
	away   int               // so many requests are not answered: the project side is away
	before func(req *pb.Request) error
	gives  map[string]string // what the agent's connections give
	on     map[string]string // the computer of each run
	had    string            // the last run that was ended here, until its computer says that it is over
	hadAt  time.Time
	saves  []*save
	based  map[string][]string // what was in the folder that a run began with
	faults []string            // of the next requests about the work folder
	late   func()              // comes before the answer to a save that is "late"
	fell   bool                // some of the journal was lost
	behind bool                // and no run brought it again since
	lost   bool                // a save was, for good
	wrong  []string
	errors []string            // that a daemon logged
	vain   map[string]int      // how often a daemon brought lines of a run whose agent another one has
	said   map[string][]string // by program

	keeps func() error  // before there is a keeper
	ends  time.Duration // how long the end of a program takes
}

// logged has the errors that a daemon logs in its story, until it is killed.
type logged struct {
	y *story
	d *daemon
}

func (l logged) Write(line []byte) (int, error) {
	l.y.mu.Lock()
	defer l.y.mu.Unlock()
	if !l.d.dead {
		l.y.errors = append(l.y.errors, string(line))
	}
	return len(line), nil
}

// newStory has a thread on the first of so many computers. A daemon runs on each.
func newStory(t rapid.TB, v *server, limits agent.Limits, computers int) *story {
	t.Helper()
	root := "/dev/shm" // nobody waits for a disk there
	if _, err := os.Stat(root); err != nil {
		root = ""
	}
	dir, err := os.MkdirTemp(root, "ag")
	if err != nil {
		t.Fatal(err)
	}
	y := &story{
		t: t, v: v, dir: dir, thread: &pb.Thread{Id: ids.New("th"), Title: "A thread", Goal: "do it"}, limits: limits, harness: "fake", login: "subscription",
		done: map[string]string{}, asked: map[string]int{}, said: map[string][]string{}, on: map[string]string{}, based: map[string][]string{}, vain: map[string]int{},
	}
	for k := range computers {
		c := &pc{y: y, name: fmt.Sprintf("m%d", k+1)}
		if c.dir = filepath.Join(dir, c.name); os.Mkdir(c.dir, 0o700) != nil {
			t.Fatal("no folder for a computer")
		}
		y.pcs = append(y.pcs, c)
	}
	y.at = y.pcs[0]
	for _, c := range y.pcs {
		c.boot()
	}
	return y
}

func (y *story) hears(program, word string) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.said[program] = append(y.said[program], word)
}

// quick are limits that no test waits for, but for the end of a stay that has nothing to do.
var quick = agent.Limits{Start: 100_000, Quiet: 100_000, Step: 100_000, Cut: 50_000, End: 50_000, Hand: 100_000, Idle: 60, Word: 100_000, Save: 100_000}

func (y *story) bad(format string, args ...any) {
	y.wrong = append(y.wrong, fmt.Sprintf(format, args...))
}

// serve is the project side.
func (d *daemon) serve(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	y := d.c.y
	y.mu.Lock()
	defer y.mu.Unlock()
	if d.dead {
		return nil, wire.Errf("unavailable", "too late")
	}
	if y.away > 0 {
		y.away--
		return nil, &wire.Error{Code: "unavailable", Message: "the project's machine is offline", Reason: "away"}
	}
	what := strings.TrimPrefix(fmt.Sprintf("%T", req.Params), "*protocolv1.Request_")
	if slices.ContainsFunc(req.GetRunLines().GetLines(), func(l *pb.AgentLine) bool { return l.Over != nil }) {
		what += " the end of a turn"
	}
	if tool := req.GetAgentTool().GetTool(); tool == "memory_brief" {
		what = tool
	}
	y.heard, y.most = append(y.heard, what), max(y.most, proto.Size(req))
	if before := y.before; before != nil {
		var err error
		if y.later(func() { err = before(req) }); err != nil {
			return nil, err
		}
	}
	mine := func(run string) error {
		if y.run == nil || y.run.Run.Id != run || y.run.Run.Machine != d.c.name {
			return wire.Errf("conflict", "another run has the agent now")
		}
		return nil
	}
	switch p := req.Params.(type) {
	case *pb.Request_LeaseGet:
		return &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{Env: y.gives}}}, nil
	case *pb.Request_RunAccept:
		if err := mine(p.RunAccept.Run); err != nil {
			return nil, err
		}
		if y.runsOn = true; p.RunAccept.NativeSession == "" {
			y.bad("it runs without a session")
		}
	case *pb.Request_UsageReport:
		u := p.UsageReport
		if y.used = u.Usage.Window; y.runs[len(y.runs)-1] != u.Run || u.Usage.Login != y.harness+":"+y.login {
			y.bad("the usage of %q on %q", u.Run, u.Usage.Login)
		}
	case *pb.Request_JournalGet:
		if !y.last(p.JournalGet.Run) {
			return nil, wire.Errf("conflict", "another run has the agent now")
		}
		page := y.lines[min(int(p.JournalGet.After), len(y.lines)):]
		more := len(page) > 7
		return &pb.Response{Result: &pb.Response_AgentLines{AgentLines: &pb.AgentLines{Lines: page[:min(7, len(page))], More: more}}}, nil
	case *pb.Request_RunLines:
		if !y.last(p.RunLines.Run) {
			if len(p.RunLines.Lines) > 0 {
				y.vain[p.RunLines.Run+" of "+d.id]++
			}
			return nil, wire.Errf("conflict", "another run has the agent now")
		}
		if !y.fits(p.RunLines.Lines) {
			return nil, wire.Errf("conflict", "its journal is another one than here")
		}
		y.take(p.RunLines.Lines)
		return &pb.Response{Result: &pb.Response_RunLinesAck{RunLinesAck: &pb.RunLinesAck{Upto: uint64(len(y.lines)), Items: y.mail}}}, nil
	case *pb.Request_RunFinish:
		if y.had == p.RunFinish.Run {
			y.had = ""
			y.brought(p.RunFinish.Run)
			break
		}
		if err := mine(p.RunFinish.Run); err != nil {
			return nil, err
		}
		y.brought(p.RunFinish.Run)
		if y.run = nil; !y.runsOn && y.ran() {
			y.bad("run %s is over, and nobody knew that it ran", p.RunFinish.Run)
		}
		if p.RunFinish.State == "failed" {
			y.failed = p.RunFinish.Error
		}
	case *pb.Request_AgentTool:
		return y.call(ctx, d.c, p.AgentTool)
	case *pb.Request_GitCredentialGet:
		return nil, wire.Errf("forbidden", "not %s", p.GitCredentialGet.Host)
	case *pb.Request_ApprovalAsk:
		id := p.ApprovalAsk.Call
		if id == "" {
			y.bad("a question without an id: %v", p.ApprovalAsk.Approval)
		}
		y.asked[id]++
		dec := &pb.ApprovalDecision{Decision: "allow"}
		if strings.HasPrefix(p.ApprovalAsk.Approval.Detail, "no ") {
			dec = &pb.ApprovalDecision{Decision: "deny", Reason: "not that"}
		}
		return &pb.Response{Result: &pb.Response_ApprovalDecision{ApprovalDecision: dec}}, nil
	default:
		y.bad("nobody asks for %T", req.Params)
	}
	return &pb.Response{Ok: true}, nil
}

// last says that no run had the agent after this one. It has the agent also when it was ended, until another one does.
func (y *story) last(run string) bool { return len(y.runs) > 0 && y.runs[len(y.runs)-1] == run }

// fits says that the last line that is here already is the same.
func (y *story) fits(lines []*pb.AgentLine) bool {
	for _, l := range slices.Backward(lines) {
		if n := int(l.N); n <= len(y.lines) {
			return l.Run == y.lines[n-1].Run && bytes.Equal(l.Body, y.lines[n-1].Body)
		}
	}
	return true
}

// take stores the lines that are new.
func (y *story) take(lines []*pb.AgentLine) {
	for _, l := range lines {
		switch n := uint64(len(y.lines)); {
		case l.N > n+1:
			return
		case l.N <= n:
			continue
		}
		if !slices.Contains(y.runs, l.Run) {
			y.bad("line %d is of %q", l.N, l.Run)
		}
		y.lines = append(y.lines, proto.CloneOf(l))
		if y.got(l); agentLine(l).Kind == agent.KindStay {
			y.at.old = false
		}
	}
}

// call carries out a call once, when its line is here. An old disk that was put back can have another line there.
func (y *story) call(ctx context.Context, from *pc, c *pb.AgentToolCall) (*pb.Response, error) {
	if c.Tool == "memory_brief" {
		return &pb.Response{Ok: true}, nil
	}
	for uint64(len(y.lines)) < c.Line {
		y.mu.Unlock()
		select {
		case <-time.After(time.Millisecond):
		case <-ctx.Done():
		}
		y.mu.Lock()
		if ctx.Err() != nil {
			return nil, wire.Errf("unavailable", "it is gone")
		}
	}
	if y.runs[len(y.runs)-1] != c.Run {
		return nil, wire.Errf("conflict", "nobody waits for this call")
	}
	if c.Call == "" || agentLine(y.lines[c.Line-1]).Call != c.Call && !from.old {
		y.bad("call %q is not in line %d", c.Call, c.Line)
	}
	was, before := y.done[c.Call]
	if !before {
		var mark string
		_ = json.Unmarshal([]byte(c.ArgsJson), &mark)
		was = "did " + mark
		y.done[c.Call] = was
	}
	return &pb.Response{Result: &pb.Response_AgentToolResult{AgentToolResult: &pb.AgentToolResult{ResultJson: was}}}, nil
}

func agentLine(w *pb.AgentLine) agent.Line {
	l, _ := agent.Unwire(w)
	return l
}

// say is something for the agent.
func (y *story) say(i *pb.AgentItem) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.items, y.mail = append(y.items, i), append(y.mail, i)
	y.tend()
}

// fall has the project side go on without its last lines, as one does that takes over from another.
func (y *story) fall(lines int) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.lines, y.fell, y.behind = y.lines[:max(0, len(y.lines)-lines)], true, true
	y.saves = slices.DeleteFunc(y.saves, func(s *save) bool { return s.line > uint64(len(y.lines)) })
	y.mail = slices.Clone(y.items)
	for _, l := range y.lines {
		y.got(l)
	}
}

// got: what is in a line is not in the mail any more.
func (y *story) got(l *pb.AgentLine) {
	y.mail = slices.DeleteFunc(y.mail, func(i *pb.AgentItem) bool { return i.Id == l.Got })
}

// waits says that the agent has something to do.
func (y *story) waits() bool {
	if y.paused || y.failed != "" {
		return false
	}
	return len(y.lines) > 0 && y.lines[len(y.lines)-1].More ||
		slices.ContainsFunc(y.mail, func(i *pb.AgentItem) bool { return i.Do == "" || i.Do == "go on" })
}

// tend is what the project side does whenever something changed, and with each heartbeat: it has a run for an agent that
// has something to do, sends what waits, and ends what is not wanted any more.
func (y *story) tend() {
	if y.run == nil && y.waits() && !y.leaves() {
		id := ids.New("r")
		y.runs, y.runsOn, y.had, y.on[id] = append(y.runs, id), false, "", y.at.name
		y.run = &pb.RunAssigned{Run: &pb.Run{Id: id, Harness: y.harness, Machine: y.at.name}, Thread: y.thread}
		y.run.Checkpoint = y.checkpoint(y.run.Run)
	}
	for _, c := range y.pcs {
		if d := c.now; d != nil && c.up {
			y.later(func() { y.beat(c, d) })
		}
	}
}

// beat is one heartbeat of a computer.
func (y *story) beat(c *pc, d *daemon) {
	here := d.s.IDs()
	y.mu.Lock()
	run, mail, lines := y.run, slices.Clone(y.mail), uint64(len(y.lines))
	if run != nil && run.Run.Machine == c.name && y.runsOn && !slices.Contains(here, run.Run.Id) && c.now == d && c.up {
		y.run = nil // it is lost
	}
	if y.run == nil || run.Run.Machine != c.name {
		run = nil
	}
	y.mu.Unlock()
	for _, id := range here {
		if run == nil || run.Run.Id != id {
			d.s.Cancel(id, "moved")
		}
	}
	switch {
	case run == nil:
	case !slices.Contains(here, run.Run.Id):
		a := proto.CloneOf(run)
		a.Agent = &pb.AgentStay{Lines: lines, Items: mail, Wake: y.wake}
		y.mu.Lock()
		y.given++
		y.mu.Unlock()
		d.s.Assigned(a)
	case len(mail) > 0:
		d.s.Input(&pb.RunInput{Run: run.Run.Id, Items: mail})
	}
}

// later does something without the lock that the caller has.
func (y *story) later(do func()) {
	y.mu.Unlock()
	defer y.mu.Lock()
	do()
}

// stop ends the run, as the project side does when a person pauses the thread or moves it.
func (y *story) stop(why string) {
	run, c := y.run, y.at
	if run != nil {
		y.had, y.hadAt = run.Run.Id, time.Now()
	}
	if y.run = nil; run != nil && c.up {
		y.later(func() { c.now.s.Cancel(run.Run.Id, why) })
	}
}

func (y *story) pause() {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.paused = true
	y.stop("paused")
}

// move gives the agent to another computer.
func (y *story) move(to *pc) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.stop("moved")
	y.at = to
	y.tend()
}

func (y *story) resume(id string) {
	y.mu.Lock()
	y.paused = false
	y.mu.Unlock()
	y.say(&pb.AgentItem{Id: id, Do: "go on", From: "human"})
}

// quiet says that nothing waits and nobody works.
func (y *story) quiet() bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.tend()
	return y.run == nil && !y.waits() &&
		!slices.ContainsFunc(y.pcs, func(c *pc) bool { return len(c.now.s.IDs()) > 0 })
}

func (y *story) settle() {
	y.t.Helper()
	for end := time.Now().Add(never); !y.quiet(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(end) {
			y.t.Fatalf("it is never done in\n%s\nhere %v, mail %v", y, y.at.now.s.IDs(), y.mail)
		}
	}
}

// words are those the project side has, by program and all of them.
func (y *story) words() (all []string, by map[string][]string) {
	by = map[string][]string{}
	for _, l := range y.lines {
		if m := l.Event.GetAgentMessage(); m != nil {
			all = append(all, m.Text)
			by[agentLine(l).Program] = append(by[agentLine(l).Program], m.Text)
		}
	}
	return all, by
}

// text is all those words.
func (y *story) text() string {
	y.mu.Lock()
	defer y.mu.Unlock()
	all, _ := y.words()
	return strings.Join(all, ", ")
}

// end has nothing of the story go on.
func (y *story) end() {
	for _, c := range y.pcs {
		c.now.s.Close()
		c.drop()
		for _, last := range c.lasts {
			last()
		}
		c.left()
	}
	_ = os.RemoveAll(y.dir)
	for _, w := range y.wrong {
		y.t.Errorf("%s", w)
	}
	for run, n := range y.vain {
		if n > 1 {
			y.t.Errorf("lines of run %s, whose agent another one has, came %d times", run, n)
		}
	}
}

// String is the journal as the project side has it, a line for each.
func (y *story) String() string {
	var b strings.Builder
	for _, w := range y.lines {
		l := agentLine(w)
		what := string(l.Kind)
		switch ev := w.Event; {
		case ev.GetAgentMessage() != nil:
			what += " says " + ev.GetAgentMessage().Text
		case ev.GetTurnEnd() != nil:
			what += " ends " + ev.GetTurnEnd().Reason
		case ev.GetSessionState() != nil:
			what += " is " + ev.GetSessionState().State
		}
		item := ""
		if l.Item != nil {
			item = l.Item.ID
		}
		fmt.Fprintf(&b, "%3d %s %s %s%s %v %s %s %v\n", w.N, w.Run, l.Program, item, what, l.Takes, l.Outcome, l.Text, w.More)
	}
	return b.String()
}
