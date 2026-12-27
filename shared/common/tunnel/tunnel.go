// Package tunnel pairs the messages the broker and a computer that holds projects' records send each other
// (pb.HostFrame): a call waits for its reply, and a frame from the other end is served and answered. Both
// ends use it, each with its own way to send.
package tunnel

import (
	"context"
	"errors"
	"sync"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// The kinds of frame.
const (
	// Reply answers a call.
	Reply = "reply"
	// KindHello is a computer saying its project side runs: body is a Struct with "schema".
	KindHello = "hello"
	// KindMirror is the broker's copy of what the project side reads from the control side: body is a Struct with
	// "machines" (rows), "settings" (by key, each value as its JSON text), "online" (the connected computers: id, name,
	// and box, the computer's sealed-message key) and "spent" (what each key has cost today on the other computers).
	KindMirror = "mirror"
	// KindControl is the project side asking the control side (shared/seam/remote): body is the question.
	KindControl = "control.call"
	// KindMachineEvent is an Event from the project side for the computer in machine.
	KindMachineEvent = "machine.event"
	// KindMachineRequest is a Request the computer in machine made, for the project side to answer with a Response.
	KindMachineRequest = "machine.request"
	// KindMachineLost says that the computer in machine was removed: its runs move. body is why, in words.
	KindMachineLost = "machine.lost"
	// KindEmit is a StreamEvent the project side appended to its log, for the apps that follow stream.
	KindEmit = "emit"
	// KindStreamHead asks for the newest seq of stream (the answer is the number as text); KindStreamReplay asks for
	// its events in a window (body is a Window as JSON, the answer is the events one after another, each with its
	// length before it).
	KindStreamHead   = "stream.head"
	KindStreamReplay = "stream.replay"
	// KindOwns asks whether the records hold a thing: body is "kind:id" (project, thread, run, wake, approval,
	// question or schedule), the answer "yes" or "no".
	KindOwns = "owns"
	// KindRunInfo asks for a run the records hold (body is its id): the answer is a RunInfo as JSON. The broker
	// shows a run's screen itself and needs to know which computer and thread the run is on.
	KindRunInfo = "run.info"
	// KindAppend has the project side append an event (body, a StreamEvent) to stream, as the broker would to its
	// own log: who drives a run's screen is the thread's news, and the thread is kept there. Nothing answers it.
	KindAppend = "stream.append"
	// KindWatched: every stream an app follows now, as a JSON list of names. The broker sends it when the list
	// changes and when a computer's project side starts, so that computer knows what is on someone's screen.
	KindWatched = "stream.watched"
)

// Tables is where each kind of thing a request can name is kept, for KindOwns.
var Tables = map[string]string{
	"project": "projects", "thread": "threads", "run": "runs", "wake": "wakes",
	"approval": "approvals", "question": "questions", "schedule": "schedules",
}

// Window is the part of a stream a replay asks for: the events after After, up to Upto.
type Window struct {
	After uint64 `json:"after"`
	Upto  uint64 `json:"upto"`
}

// Tunnel is one end.
type Tunnel struct {
	send    func(ctx context.Context, f *pb.HostFrame) error
	serve   func(ctx context.Context, f *pb.HostFrame) ([]byte, error)
	timeout time.Duration

	mu      sync.Mutex
	waiting map[string]chan *pb.HostFrame
	// inOrder holds the frames nothing answers, served one at a time in the order they came.
	inOrder chan *pb.HostFrame
	done    chan struct{}
	once    sync.Once
}

// New makes an end that sends with send and answers the other end's frames with serve. A call waits timeout for
// its reply (15 s when zero).
func New(send func(ctx context.Context, f *pb.HostFrame) error, serve func(ctx context.Context, f *pb.HostFrame) ([]byte, error), timeout time.Duration) *Tunnel {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	t := &Tunnel{
		send: send, serve: serve, timeout: timeout, waiting: map[string]chan *pb.HostFrame{},
		inOrder: make(chan *pb.HostFrame, 4096), done: make(chan struct{}),
	}
	go func() {
		for {
			select {
			case <-t.done:
				return
			case f := <-t.inOrder:
				_, _ = t.serve(context.Background(), f)
			}
		}
	}()
	return t
}

// Close ends the tunnel: frames still waiting to be served are dropped, and calls still waiting for a reply end.
func (t *Tunnel) Close() { t.once.Do(func() { close(t.done) }) }

// Send sends a frame nothing answers.
func (t *Tunnel) Send(ctx context.Context, f *pb.HostFrame) error {
	f.Id = ""
	return t.send(ctx, f)
}

// Call sends a frame and waits for the body of its reply. It is unavailable when the other end does not answer.
func (t *Tunnel) Call(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	return t.CallFor(ctx, f, t.timeout)
}

// CallFor is Call with its own wait, for a question whose answer may take a person's time.
func (t *Tunnel) CallFor(ctx context.Context, f *pb.HostFrame, wait time.Duration) ([]byte, error) {
	f.Id = ids.New("hf")
	ch := make(chan *pb.HostFrame, 1)
	t.mu.Lock()
	t.waiting[f.Id] = ch
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		delete(t.waiting, f.Id)
		t.mu.Unlock()
	}()
	if err := t.send(ctx, f); err != nil {
		return nil, &wire.Error{Code: "unavailable", Message: "the other end is away", Reason: "away"}
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case r := <-ch:
		return answer(r)
	case <-timer.C:
		return nil, &wire.Error{Code: "unavailable", Message: "the other end did not answer", Reason: "timeout"}
	case <-t.done:
		select {
		case r := <-ch:
			return answer(r)
		default:
		}
		return nil, &wire.Error{Code: "unavailable", Message: "the other end is away", Reason: "away"}
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// answer is what a reply gives the call that waited for it.
func answer(r *pb.HostFrame) ([]byte, error) {
	if r.ErrorCode != "" {
		return nil, &wire.Error{Code: r.ErrorCode, Message: r.ErrorMessage, Reason: r.ErrorReason, Counts: r.ErrorCounts}
	}
	return r.Body, nil
}

// Got takes a frame from the other end. A reply goes to the call that waits for it. A frame that asks for an answer
// is served in its own goroutine and answered. A frame nothing answers is served after the ones before it, so
// what one end sends in order the other handles in order.
func (t *Tunnel) Got(ctx context.Context, f *pb.HostFrame) {
	if f.Kind == Reply {
		t.mu.Lock()
		ch := t.waiting[f.Id]
		delete(t.waiting, f.Id)
		t.mu.Unlock()
		if ch != nil {
			ch <- f
		}
		return
	}
	if f.Id == "" {
		select {
		case t.inOrder <- f:
		case <-t.done:
		case <-ctx.Done():
		}
		return
	}
	go func() {
		body, err := t.serve(ctx, f)
		r := &pb.HostFrame{Kind: Reply, Id: f.Id, Body: body}
		if err != nil {
			r.Body, r.ErrorCode, r.ErrorMessage = nil, "internal", err.Error()
			if we, ok := errors.AsType[*wire.Error](err); ok {
				r.ErrorCode, r.ErrorMessage, r.ErrorReason, r.ErrorCounts = we.Code, we.Message, we.Reason, we.Counts
			}
		}
		_ = t.send(ctx, r)
	}()
}
