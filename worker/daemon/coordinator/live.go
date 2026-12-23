package coordinator

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// toolBound is how long a tool call waits for its ToolCall in the host's output.
const toolBound = 10 * time.Second

// maxBatch is how many events go out in one request.
const maxBatch = 200

// liveOut sends the host's thinking, text and tool calls to the project side in order, for the project chat. It
// keeps them while there is no connection. It numbers them from 1: a batch sent twice is then stored once, and a tool
// call can wait until its ToolCall and all before it are there.
type liveOut struct {
	log   *slog.Logger
	bound time.Duration
	after func(time.Duration) <-chan time.Time
	done  chan struct{}

	mu sync.Mutex
	// queue holds the events the project side does not have yet; the first is number sent+1.
	queue []*pb.StreamEvent
	sent  int64
	// last is set once nothing more comes; refused, once the project side takes nothing more.
	last, refused bool
	calls         []toolMark
	marks         map[string]bool
	// notify is closed and replaced on every change, so whoever waits looks again.
	notify chan struct{}
}

// toolMark is a ToolCall that started a call: the call that claims it goes on once the project side has number seq.
type toolMark struct {
	seq     int64
	tool    string
	claimed bool
}

// forward starts sending turn t's live output. A project side that does not take it has given the turn up: it stops.
func (s *Service) forward(ctx context.Context, t *turn, w *pb.Wake) *liveOut {
	l := newLiveOut(s.log.With("wake", w.Id))
	go l.run(func(first int64, batch []*pb.StreamEvent) error {
		evs := &pb.CoordEvents{Wake: w.Id, Events: batch, Attempt: w.Attempt}
		if w.Attempt > 0 {
			evs.First = first
		}
		err := s.deliver(ctx, &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: evs}})
		if err != nil && ctx.Err() == nil {
			l.log.Warn("the project does not take this turn's output, so the turn stops", "err", err)
			t.stop()
		}
		return err
	})
	return l
}

func newLiveOut(log *slog.Logger) *liveOut {
	return &liveOut{
		done: make(chan struct{}), log: log, bound: toolBound, after: time.After,
		marks: map[string]bool{}, notify: make(chan struct{}),
	}
}

// run sends what is queued, each batch with send, until close or an error.
func (l *liveOut) run(send func(first int64, batch []*pb.StreamEvent) error) {
	defer close(l.done)
	for {
		l.mu.Lock()
		first, batch := l.sent+1, l.queue[:min(len(l.queue), maxBatch)]
		last, notify := l.last, l.notify
		l.mu.Unlock()
		if len(batch) == 0 {
			if last {
				return
			}
			<-notify
			continue
		}
		err := send(first, batch)
		l.mu.Lock()
		l.queue, l.sent = l.queue[len(batch):], l.sent+int64(len(batch))
		if err != nil {
			l.queue, l.refused = nil, true
		}
		l.wakeAll()
		l.mu.Unlock()
		if err != nil {
			return
		}
	}
}

func (l *liveOut) add(ev *pb.StreamEvent) {
	if ev == nil {
		return
	}
	switch ev.Body.(type) {
	case *pb.StreamEvent_Thought, *pb.StreamEvent_AgentMessage, *pb.StreamEvent_ToolCall:
	default:
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.refused {
		return
	}
	l.queue = append(l.queue, ev)
	l.mark(ev)
	l.wakeAll()
}

// mark notes a ToolCall that starts a coordinator's tool call, just queued. l.mu is held.
func (l *liveOut) mark(ev *pb.StreamEvent) {
	tc := ev.GetToolCall()
	if tc == nil || tc.Status == "completed" || tc.Status == "failed" {
		return
	}
	tool := coordTool(tc.GetTool().GetNative())
	if tool == "" {
		tool = coordTool(tc.GetTool().GetTitle())
	}
	if tool == "" {
		return
	}
	// A host may write a call's start more than once (ACP's updates); the first one stands for it.
	if ev.Id != "" {
		if l.marks[ev.Id] {
			return
		}
		l.marks[ev.Id] = true
	}
	l.calls = append(l.calls, toolMark{seq: l.sent + int64(len(l.queue)), tool: tool})
}

// wakeAll lets everyone who waits look again. l.mu is held.
func (l *liveOut) wakeAll() {
	close(l.notify)
	l.notify = make(chan struct{})
}

// claim holds a tool call until the project side has its ToolCall from the host's output, and with it all the host wrote
// before: the call comes on its own path and can be faster. It takes the oldest ToolCall that names the tool and no call
// took yet. When none comes within the bound the call goes on, says so in the log and returns false.
func (l *liveOut) claim(ctx context.Context, tool string) bool {
	timer := l.after(l.bound)
	target := int64(-1)
	for {
		l.mu.Lock()
		if target < 0 {
			for i := range l.calls {
				if c := &l.calls[i]; !c.claimed && c.tool == tool {
					c.claimed, target, timer = true, c.seq, nil
					break
				}
			}
		}
		there, refused, notify := target >= 0 && l.sent >= target, l.refused, l.notify
		l.mu.Unlock()
		if there || refused {
			return there
		}
		select {
		case <-notify:
		case <-ctx.Done():
			return false
		case <-timer:
			l.log.Warn("a coordinator tool call went on before its ToolCall was in the host's output", "tool", tool, "bound", l.bound)
			return false
		}
	}
}

var toolList = sync.OnceValue(func() []string {
	var out []string
	for _, t := range Tools() {
		out = append(out, t.Name)
	}
	return out
})

// coordTool is the coordinator tool a host's name for a call stands for, or "". Hosts say list_threads,
// mcp__coordinator__list_threads, coordinator_list_threads or "list_threads (coordinator)".
func coordTool(name string) string {
	best := ""
	for _, t := range toolList() {
		if len(t) > len(best) && names(name, t) {
			best = t
		}
	}
	return best
}

func names(name, tool string) bool {
	if tool == "" {
		return false
	}
	for i := 0; ; {
		j := strings.Index(name[i:], tool)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(tool)
		if (start == 0 || !word(name[start-1], false)) && (end == len(name) || !word(name[end], true)) {
			return true
		}
		i = start + 1
	}
}

// word says whether b continues a name; before a tool, '_' separates a prefix such as coordinator_.
func word(b byte, after bool) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || after && b == '_'
}

// close waits until the project side has all of it, or takes no more: the turn's end never passes its text.
func (l *liveOut) close() {
	l.mu.Lock()
	l.last = true
	l.wakeAll()
	l.mu.Unlock()
	<-l.done
}
