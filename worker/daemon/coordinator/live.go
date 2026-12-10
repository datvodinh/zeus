package coordinator

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// toolBound is how long a tool call waits for its ToolCall in the host's output, and for the broker to have it.
const toolBound = 10 * time.Second

// liveOut sends the host's thinking, text and tool calls to the broker as they come, in order, for the project chat.
// Every event gets a sequence number, so a tool call can wait until the broker has its ToolCall and all before it.
type liveOut struct {
	ch    chan numbered
	done  chan struct{}
	log   *slog.Logger
	bound time.Duration
	after func(time.Duration) <-chan time.Time

	mu    sync.Mutex
	added int64 // the last number queued
	acked int64 // the last number the sender is done with
	calls []toolMark
	marks map[string]bool
	// notify is closed and replaced on every start and every send, so a waiting claim looks again.
	notify chan struct{}
}

type numbered struct {
	ev  *pb.StreamEvent
	seq int64
}

// toolMark is a ToolCall that started a call: the call that claims it goes on once the broker has number seq.
type toolMark struct {
	seq     int64
	tool    string
	claimed bool
}

func forward(ctx context.Context, conn *wire.Conn, wake string, log *slog.Logger) *liveOut {
	l := newLiveOut(1024, log.With("wake", wake))
	go l.run(func(batch []*pb.StreamEvent) {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		_, err := conn.Call(cctx, &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: wake, Events: batch}}})
		cancel()
		if err != nil {
			log.Warn("live events", "wake", wake, "err", err)
		}
	})
	return l
}

func newLiveOut(size int, log *slog.Logger) *liveOut {
	return &liveOut{
		ch: make(chan numbered, size), done: make(chan struct{}), log: log, bound: toolBound, after: time.After,
		marks: map[string]bool{}, notify: make(chan struct{}),
	}
}

// run sends what is queued in batches of up to 200, each with send, until close.
func (l *liveOut) run(send func([]*pb.StreamEvent)) {
	defer close(l.done)
	for n := range l.ch {
		batch, last := []*pb.StreamEvent{n.ev}, n.seq
	more:
		for len(batch) < 200 {
			select {
			case n, ok := <-l.ch:
				if !ok {
					break more
				}
				batch, last = append(batch, n.ev), n.seq
			default:
				break more
			}
		}
		send(batch)
		l.mu.Lock()
		l.acked = last
		l.wake()
		l.mu.Unlock()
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
	select {
	case l.ch <- numbered{ev: ev, seq: l.added + 1}:
		l.added++
	default:
		// Past the queue the event is dropped; a call that claims it waits only for what came before.
	}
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
	l.calls = append(l.calls, toolMark{seq: l.added, tool: tool})
	l.wake()
}

// wake lets every waiting claim look again. l.mu is held.
func (l *liveOut) wake() {
	close(l.notify)
	l.notify = make(chan struct{})
}

// claim holds a tool call until the broker has the call's ToolCall from the host's output, and so everything the host
// wrote before it: the call comes on its own path and can arrive before that text is read. It takes the oldest ToolCall
// that names the tool and no call took yet. Past the bound it goes on, says so in the log and returns false.
func (l *liveOut) claim(ctx context.Context, tool string) bool {
	timer := l.after(l.bound)
	target := int64(-1)
	for {
		l.mu.Lock()
		if target < 0 {
			for i := range l.calls {
				if c := &l.calls[i]; !c.claimed && c.tool == tool {
					c.claimed, target = true, c.seq
					break
				}
			}
		}
		if target >= 0 && l.acked >= target {
			l.mu.Unlock()
			return true
		}
		notify := l.notify
		l.mu.Unlock()
		select {
		case <-notify:
		case <-ctx.Done():
			return false
		case <-timer:
			l.log.Warn("a coordinator tool call went on before the broker had the text before it", "tool", tool, "event_seen", target >= 0, "bound", l.bound)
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

// close sends what is left before the wake reports done.
func (l *liveOut) close() {
	close(l.ch)
	select {
	case <-l.done:
	case <-time.After(15 * time.Second):
	}
}
