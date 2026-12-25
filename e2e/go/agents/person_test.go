package agents

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// person does things in an app with one thread.
type person struct {
	t       *testing.T
	app     *stack.App
	project string
	thread  string
}

func (p *person) sends(text string) {
	p.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: p.thread, Text: text}})
}

func (p *person) does(action string) {
	p.app.Do(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: p.thread, Action: action}})
}

func (p *person) picks(harness, model string) {
	p.app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: p.thread, Harness: harness, Model: model}})
}

func (p *person) reads(text string) {
	p.t.Helper()
	p.app.Wait("thread:"+p.thread, 30*time.Second, text, func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage().GetText() == text })
}

func (p *person) sees(state string) {
	p.t.Helper()
	kit.WaitState(p.t, p.app, p.project, p.thread, state)
}
func (p *person) waits(turns int) { p.t.Helper(); kit.WaitFinished(p.t, p.app, p.thread, turns) }

// leaves waits until the apps show that each of the thread's programs has ended, some time after its last turn.
func (p *person) leaves() {
	p.t.Helper()
	stack.Eventually(p.t, 20*time.Second, "its runs are over", func() bool {
		for _, ev := range p.app.Latest("thread:"+p.thread, func(ev *pb.StreamEvent) bool { return ev.GetRunPlaced() != nil }) {
			if s := ev.GetRunPlaced().Run.State; s != "finished" && s != "failed" {
				return false
			}
		}
		return true
	})
}

// saved waits until the apps know what the thread has changed: its work is saved a moment after the turn's end.
func (p *person) saved() {
	p.t.Helper()
	p.app.Wait("thread:"+p.thread, 30*time.Second, "what it has changed", func(ev *pb.StreamEvent) bool {
		return ev.GetThreadState().GetThread().GetChanges().GetFiles() > 0
	})
}

// unlike is what differs between two threads that do the same: ids, the names of test repositories and folders, times.
var unlike = regexp.MustCompile(`\b[a-z]{1,3}_[0-9a-z]{16}\b|\bproject-[0-9a-f]{6}\b|/tmp/[^"]*/work/|\b\d\d:\d\d\b`)

// timeless takes the times out of an event.
func timeless(v any) {
	switch v := v.(type) {
	case map[string]any:
		maps.DeleteFunc(v, func(name string, _ any) bool { return strings.HasSuffix(name, "Ms") })
		for _, in := range v {
			timeless(in)
		}
	case []any:
		for _, in := range v {
			timeless(in)
		}
	}
}

// seen is what an app shows of a stream in the end, in order, and every state that a thread went through on the way.
func seen(evs []*pb.StreamEvent) (out []string) {
	f := kit.Fold(evs)
	var marks []string
	for _, k := range f.Order {
		ev := proto.CloneOf(f.Items[k])
		ev.Id, ev.Seq, ev.Turn = "", 0, ""
		var v any
		b, _ := protojson.Marshal(ev)
		_ = json.Unmarshal(b, &v)
		timeless(v)
		b, _ = json.Marshal(v)
		if line := unlike.ReplaceAllString(string(b), "_"); ev.GetSessionState() == nil {
			out = append(out, line)
		} else { // the coordinator can begin its next turn beside what the person does
			marks = append(marks, line)
		}
	}
	var states []string
	for _, ev := range evs {
		// A thread that was just made can have its run before the apps hear of its state for the first time.
		if th := ev.GetThreadState().GetThread(); th != nil && (th.Active || len(states) > 0) {
			states = append(states, fmt.Sprintf("%s, in a turn: %v, %q, %q", th.State, th.Active, unlike.ReplaceAllString(th.Reason, "_"), th.Fix))
		}
	}
	return slices.Concat(out, marks, slices.Compact(states))
}
