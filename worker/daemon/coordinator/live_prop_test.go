package coordinator

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

func liveEvent(kind int, id string) *pb.StreamEvent {
	ev := &pb.StreamEvent{Id: id}
	switch kind {
	case 0:
		ev.Body = &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "t"}}
	case 1:
		ev.Body = &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "m"}}
	case 2:
		ev.Body = &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{}}
	default:
		ev.Body = &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: "running"}} // not live output
	}
	return ev
}

// toolEvent is a host's ToolCall for a coordinator tool, named as each kind of host names it.
func toolEvent(id, tool, status string, form int) *pb.StreamEvent {
	info := &pb.ToolInfo{Native: "mcp__coordinator__" + tool}
	switch form {
	case 1:
		info.Native = tool
	case 2:
		info.Native, info.Title = "other", "coordinator_"+tool
	}
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: status, Tool: info}}}
}

// hostStep is one thing the host writes to its output; a ToolCall's call also goes to the tool handler.
type hostStep struct {
	ev         *pb.StreamEvent
	call       string // the tool, for a ToolCall that starts a call
	text       bool
	readDelay  time.Duration
	callDelay  time.Duration
	endOfGroup bool
}

// Bug: a tool call that came before the host's text was read reached the broker ahead of it (PR 101; the fix claims
// the call's ToolCall). Property: however the output is read, calls arrive and the broker answers, the broker has
// every text written before a call ahead of it, and no call waits out the bound.
func TestEveryTextBeforeAToolCallReachesTheBrokerFirst(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tools := []string{"list_threads", "read_thread", "usage"}
		var steps []hostStep
		delay := func(label string) time.Duration {
			return time.Duration(rapid.IntRange(0, 1500).Draw(t, label)) * time.Microsecond
		}
		n := 0
		for range rapid.IntRange(1, 6).Draw(t, "groups") {
			for range rapid.IntRange(0, 4).Draw(t, "texts") {
				n++
				steps = append(steps, hostStep{ev: liveEvent(rapid.IntRange(0, 1).Draw(t, "kind"), fmt.Sprintf("x%d", n)), text: true, readDelay: delay("read")})
			}
			var group []hostStep
			for range rapid.IntRange(1, 3).Draw(t, "calls") {
				n++
				tool := rapid.SampledFrom(tools).Draw(t, "tool")
				form := rapid.IntRange(0, 2).Draw(t, "form")
				id := fmt.Sprintf("t:%d", n)
				s := hostStep{ev: toolEvent(id, tool, "in_progress", form), call: tool, readDelay: delay("read"), callDelay: delay("call")}
				group = append(group, s)
				steps = append(steps, s)
				if rapid.Bool().Draw(t, "update") {
					steps = append(steps, hostStep{ev: toolEvent(id, tool, "in_progress", form), readDelay: delay("read")})
				}
			}
			steps[len(steps)-1].endOfGroup = true
			for _, s := range group {
				steps = append(steps, hostStep{ev: toolEvent(s.ev.Id, s.call, "completed", 0), readDelay: delay("read")})
			}
		}
		sendDelay := delay("send")

		l := newLiveOut(quiet())
		l.bound = 3 * time.Second
		var mu sync.Mutex
		var seen []string // what the broker received: event ids and "call:<ToolCall id>"
		go l.run(func(_ int64, batch []*pb.StreamEvent) error {
			time.Sleep(sendDelay)
			mu.Lock()
			defer mu.Unlock()
			for _, ev := range batch {
				seen = append(seen, ev.Id)
			}
			return nil
		})
		pipe := make(chan hostStep, len(steps))
		read := make(chan struct{})
		go func() {
			defer close(read)
			for s := range pipe {
				time.Sleep(s.readDelay)
				l.add(s.ev)
			}
		}()
		late := make(chan string, len(steps))
		var calls sync.WaitGroup
		for _, s := range steps {
			pipe <- s
			if s.call != "" {
				calls.Go(func() {
					time.Sleep(s.callDelay)
					if !l.claim(context.Background(), s.call) {
						late <- s.ev.Id
					}
					mu.Lock()
					seen = append(seen, "call:"+s.ev.Id)
					mu.Unlock()
				})
			}
			if s.endOfGroup {
				// A host waits for its calls' results before it writes on.
				calls.Wait()
			}
		}
		close(pipe)
		<-read
		l.close()
		close(late)
		for id := range late {
			t.Fatalf("the call of %s waited out the bound", id)
		}
		mu.Lock()
		defer mu.Unlock()
		var texts []string
		for _, s := range steps {
			if s.text {
				texts = append(texts, s.ev.Id)
			}
		}
		var gotTexts []string
		for _, id := range seen {
			if slices.Contains(texts, id) {
				gotTexts = append(gotTexts, id)
			}
		}
		if !slices.Equal(gotTexts, texts) {
			t.Fatalf("the broker got the texts %v, want %v", gotTexts, texts)
		}
		var before []string
		for _, s := range steps {
			if s.text {
				before = append(before, s.ev.Id)
				continue
			}
			if s.call == "" {
				continue
			}
			at := slices.Index(seen, "call:"+s.ev.Id)
			for _, id := range before {
				if slices.Index(seen, id) > at {
					t.Fatalf("the call of %s reached the broker before %s, written ahead of it: %v", s.ev.Id, id, seen)
				}
			}
		}
	})
}
