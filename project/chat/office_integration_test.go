//go:build integration

package chat_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/side/sidetest"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// office is a computer that a project's coordinator can be on, as the project side sees one: its daemon takes what it is
// sent, and the coordinator writes lines. Nothing happens by itself, a test says each step.
type office struct {
	w    *sidetest.World
	id   string
	fail func(format string, args ...any)
	d    *computers.Machine // nil while it is away
	l    *sidetest.Link
	sent []*pb.Event // and not heard yet
	was  int         // so many of them were sent before its last heartbeat was answered: they are here by the next one

	log    []*pb.AgentLine // the coordinator's journal as it is here
	stored int             // how far the project side has it, as far as this computer knows
	agent  string
	stay   *pb.RunAssigned // the last one that it was given
	// The project side knows that the stay is here, the stay is over, and the project side knows that.
	accepted, left, finished bool
	// why the stay could not begin or go on.
	broken  string
	noLogin bool
}

// mind is what a journal says of the coordinator. The body of each line here is a word or two for that.
type mind struct {
	known               map[string]bool
	wait, open          []string // what no turn took, and what one took that did not come to its end
	turn, rest, limited bool     // rest: it waits until somebody says something
}

func (o *office) mind() *mind {
	m := &mind{known: map[string]bool{}}
	for _, l := range o.log {
		switch what, how, _ := strings.Cut(string(l.Body), " "); what {
		case "stay":
			m.rest, m.limited = false, false
		case "item":
			m.known[l.Got] = true
			switch how {
			case "", "go on":
				m.wait = append(m.wait, l.Got)
			case "settle":
				m.wait = nil
			}
		case "turn":
			m.turn, m.rest, m.open, m.wait = true, false, append(m.open, m.wait...), nil
		case "own":
			m.turn, m.rest = true, false
		case "end":
			m.turn, m.rest, m.limited = false, how == "error", how == "limited"
			if how == "completed" || how == "interrupted" {
				m.open = nil
			}
		}
	}
	return m
}

// some says that there is something to do.
func (m *mind) some() bool {
	return !m.limited && (m.turn || len(m.wait) > 0 || len(m.open) > 0 && !m.rest)
}

func (o *office) run() string { return o.stay.GetRun().GetId() }

func (o *office) write(l *pb.AgentLine) {
	l.N, l.Run = uint64(len(o.log))+1, o.run()
	if l.Event != nil {
		l.Event.Id = fmt.Sprintf("e%d", l.N)
	}
	o.log = append(o.log, l)
	l.More = o.mind().some()
}

// say is a word of the coordinator, in a turn that begins with it if there is none.
func (o *office) say(text string) {
	if !o.mind().turn {
		o.write(&pb.AgentLine{Body: []byte("turn")})
	}
	o.write(&pb.AgentLine{Body: []byte("said"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}})
}

// begin is a turn that it begins by itself, as something in its background is over. That takes nothing of what waits.
func (o *office) begin() {
	o.write(&pb.AgentLine{Body: []byte("own")})
}

// end ends the turn that runs, or drops what the next one was about to do.
func (o *office) end(reason string) {
	o.write(&pb.AgentLine{
		Body: []byte("end " + reason), Over: &pb.AgentTurnOver{},
		Event: &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason}}},
	})
}

func (o *office) take(items []*pb.AgentItem) {
	for _, i := range items {
		m := o.mind()
		if o.left || m.known[i.Id] {
			continue
		}
		busy := m.turn || len(m.open)+len(m.wait) > 0
		if o.write(&pb.AgentLine{Got: i.Id, Body: []byte(strings.TrimSpace("item " + i.Do))}); busy && i.Do == "settle" {
			o.end("interrupted")
		}
	}
}

// ask is one request to the project side. No answer is one that was stopped in the middle of it.
func (o *office) ask(params any) (res *pb.Response, code string) {
	req := &pb.Request{}
	switch p := params.(type) {
	case *pb.Heartbeat:
		req.Params = &pb.Request_Heartbeat{Heartbeat: p}
	case *pb.RunAccept:
		req.Params = &pb.Request_RunAccept{RunAccept: p}
	case *pb.RunLines:
		req.Params = &pb.Request_RunLines{RunLines: p}
	case *pb.JournalGet:
		req.Params = &pb.Request_JournalGet{JournalGet: p}
	case *pb.RunFinish:
		req.Params = &pb.Request_RunFinish{RunFinish: p}
	case *pb.AgentToolCall:
		req.Params = &pb.Request_AgentTool{AgentTool: p}
	case *pb.UsageReport:
		req.Params = &pb.Request_UsageReport{UsageReport: p}
	}
	res, ok, err := o.w.Side.FromMachine(context.Background(), o.d, req)
	switch {
	case !ok:
		o.fail("%T is for nobody", params)
	case o.w.Hook.Stopped():
		return nil, "stopped"
	case err != nil && codeOf(err) != "conflict":
		o.fail("%T: %v", params, err)
	}
	return res, codeOf(err)
}

// hear has its daemon take the next thing that it was sent.
func (o *office) hear() bool {
	o.sent = append(o.sent, o.l.Pushed()...)
	if o.d == nil || len(o.sent) == 0 {
		return false
	}
	ev := o.sent[0]
	o.sent, o.was = o.sent[1:], max(0, o.was-1)
	switch {
	case ev.GetRunAssigned() != nil:
		o.assigned(ev.GetRunAssigned())
	case ev.GetRunInput() != nil && ev.GetRunInput().Run == o.run():
		o.take(ev.GetRunInput().Items)
	case ev.GetRunCancel() != nil && ev.GetRunCancel().Run == o.run():
		o.leave("")
	}
	return true
}

func (o *office) hearAll() {
	for o.hear() {
	}
}

// leave ends the stay. A turn that runs goes on in the next one. why is for one that failed.
func (o *office) leave(why string) {
	if o.stay == nil || o.left {
		return
	}
	what := "left"
	if why != "" {
		what = "broken"
	}
	o.write(&pb.AgentLine{Body: []byte(what)})
	o.left, o.broken = true, why
}

// assigned begins a stay, after the lines that the project side has and this computer does not.
func (o *office) assigned(a *pb.RunAssigned) {
	if a.Agent.GetWake() == "" {
		o.fail("%s was given %v without a wake", o.id, a)
	}
	if a.Run.Id == o.run() {
		o.take(a.Agent.Items)
		return
	}
	o.leave("")
	if a.Thread.Id != o.agent {
		o.log, o.stored = nil, 0
	}
	after := o.stored
	if int(a.Agent.Lines) < after {
		after = 0
	}
	var theirs []*pb.AgentLine
	for more := true; more; {
		res, code := o.ask(&pb.JournalGet{Run: a.Run.Id, After: uint64(after + len(theirs))})
		if code != "" {
			return // another computer has it by now
		}
		theirs, more = append(theirs, res.GetAgentLines().Lines...), res.GetAgentLines().More
	}
	same := after
	for same < min(len(o.log), after+len(theirs)) && proto.Equal(o.log[same], theirs[same-after]) {
		same++
	}
	if news := theirs[same-after:]; len(news) > 0 {
		o.log = append(o.log[:same:same], news...)
	}
	o.stay, o.agent, o.stored = a, a.Thread.Id, after+len(theirs)
	o.accepted, o.left, o.finished, o.broken, o.noLogin = false, false, false, "", false
	o.write(&pb.AgentLine{Body: []byte("stay " + a.Run.Harness)})
	o.take(a.Agent.Items)
}

// post sends the next lines, and what else the project side has to know of the stay. Unless it is heard the answer got
// lost on the way, so this computer sends all of it again.
func (o *office) post(most int, heard bool) {
	if o.d == nil || o.stay == nil || o.finished {
		return
	}
	if !o.accepted {
		switch _, code := o.ask(&pb.RunAccept{Run: o.run(), NativeSession: "native"}); code {
		case "stopped":
			return
		case "conflict":
			o.leave("")
		}
		o.accepted = heard
	}
	if len(o.log) > o.stored {
		var lines []*pb.AgentLine
		for _, l := range o.log[o.stored:min(len(o.log), o.stored+most)] {
			lines = append(lines, proto.CloneOf(l))
		}
		res, code := o.ask(&pb.RunLines{Run: o.run(), After: uint64(o.stored), Lines: lines})
		if code == "conflict" {
			o.leave("")
			o.finished = true
		}
		if code != "" || !heard {
			return
		}
		o.stored = int(res.GetRunLinesAck().Upto)
		o.take(res.GetRunLinesAck().Items)
	}
	if o.left && o.stored == len(o.log) {
		f := &pb.RunFinish{Run: o.run(), State: "finished", NativeSession: "native", Error: o.broken, NoLogin: o.noLogin}
		if o.broken != "" {
			f.State = "failed"
		}
		_, code := o.ask(f)
		o.finished = code == "" && heard
	}
}

// beat is a heartbeat: it says which stays are here.
func (o *office) beat() {
	if o.d == nil {
		return
	}
	for o.was > 0 {
		o.hear()
	}
	var runs []string
	if o.stay != nil && !o.finished {
		runs = []string{o.run()}
	}
	o.sent = append(o.sent, o.l.Pushed()...)
	o.was = len(o.sent)
	o.ask(&pb.Heartbeat{Runs: runs})
}

// away drops its connection. What was on its way to it is lost.
func (o *office) away() {
	if o.d != nil {
		o.w.Online.Remove(o.d)
		o.w.Side.MachineGone(context.Background(), o.id)
		o.d = nil
	}
}

func (o *office) back() {
	if o.d == nil {
		o.sent, o.was, o.l = nil, 0, sidetest.NewLink()
		o.d = computers.NewMachine(o.id, o.id, o.l)
		o.w.Online.Add(o.d)
		o.w.Side.MachineOnline(context.Background(), o.d)
	}
}

// offices is a world with two computers, m1 and m2, and three hosts for the coordinator.
func offices(t *testing.T) *sidetest.World {
	t.Helper()
	w := sidetest.New(t)
	w.Again(t)
	for _, id := range []string{"m1", "m2"} {
		w.Machine(t, id, id, "claude-code", "codex", "opencode")
	}
	set(t, w, `INSERT INTO settings (key, value) VALUES ('workspace', $1)`,
		`{"coordinatorHosts": [{"harness": "claude-code", "model": "a"}, {"harness": "codex", "model": "b"}, {"harness": "opencode", "model": "c"}]}`)
	return w
}

// signedIn has the computers say whether the first host is signed in there.
func signedIn(t *testing.T, w *sidetest.World, state string) {
	t.Helper()
	set(t, w, `UPDATE machines SET facts = facts || jsonb_build_object('signIns', jsonb_build_array(jsonb_build_object('harness', 'claude-code', 'state', $1::text)))`, state)
}

// told is what a chat says of who the coordinator runs on, each time that changed.
func told(evs []*pb.StreamEvent) []string {
	var out []string
	for _, ev := range evs {
		if h := ev.GetHostChanged(); h != nil {
			out = append(out, h.Harness+": "+h.Reason)
		} else if text := ev.GetQuietLine().GetText(); strings.HasPrefix(text, "Coordinator on ") {
			out = append(out, text)
		}
	}
	return out
}

// hosted adds a project with its coordinator on m1.
func hosted(t *testing.T, w *sidetest.World, id string) {
	t.Helper()
	w.Project(t, id, id)
	set(t, w, `UPDATE projects SET coordinator_machine = 'm1' WHERE id = $1`, id)
}

func set(t *testing.T, w *sidetest.World, sql string, args ...any) {
	t.Helper()
	if _, err := w.Pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// opened is an approved, connected computer that can have the coordinator.
func opened(w *sidetest.World, id string, fail func(string, ...any)) *office {
	o := &office{w: w, id: id, fail: fail}
	o.back()
	return o
}

// words are what a journal says in the chat.
func words(log []*pb.AgentLine) []string {
	var out []string
	for _, l := range log {
		if m := l.Event.GetAgentMessage(); m != nil {
			out = append(out, m.Text)
		}
	}
	return out
}

// tried is what a journal has of a wake: whether a turn that took it came to its end, on which host, and how many tries at
// it there were at most until then. What the agent did by itself after that is none.
type tried struct {
	took, done bool
	by         string
	most       int
}

// tries are the wakes in a journal. One that is in it twice is an error.
func tries(log []*pb.AgentLine) (map[string]*tried, error) {
	all, now, before, host := map[string]*tried{}, &tried{done: true}, 0, ""
	for _, l := range log {
		if id, _, ok := strings.Cut(l.Got, ":"); ok && strings.HasPrefix(id, "wk_") {
			if all[id] != nil {
				return nil, fmt.Errorf("%s was heard twice", id)
			}
			now, before = &tried{most: 1 + before}, 0
			all[id] = now
		}
		if on, ok := strings.CutPrefix(string(l.Body), "stay "); ok {
			host = on
		}
		switch what := string(l.Body); what {
		case "turn":
			now.took = true
		case "end completed":
			if now.took && !now.done {
				now.done, now.by = true, host
			}
		case "end error", "end limited", "broken":
			if !now.done {
				now.most++
			}
			if what != "end error" {
				before++ // the next wake may be given to that stay before its project hears of this
			}
		}
	}
	return all, nil
}

// in is what a journal has, for a test that fails.
func in(log []*pb.AgentLine) string {
	var b strings.Builder
	for _, l := range log {
		fmt.Fprintf(&b, "%d %s: %s %s\n", l.N, l.Run, l.Body, l.Got)
	}
	return b.String()
}
