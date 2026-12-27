package threads

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

type audited struct {
	actor, action string
	detail        any
}

// fakeHost records what the hub tells the rest of the broker and answers OwnRun as the test set it.
type fakeHost struct {
	mu       sync.Mutex
	emits    []emitted
	audits   []audited
	settings *pb.Settings
	run      store.Run
	ownErr   error
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.emits = append(h.emits, emitted{stream, ev})
	return ev
}

func (h *fakeHost) EmitWith(ctx context.Context, stream string, ev *pb.StreamEvent, _ func(*store.Queries) error) error {
	h.Emit(ctx, stream, ev)
	return nil
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, audited{actor, action, detail})
}

func (h *fakeHost) Settings(context.Context) *pb.Settings {
	if h.settings != nil {
		return h.settings
	}
	return &pb.Settings{}
}

func (h *fakeHost) DailyLimit(context.Context) (float64, error) { return 0, nil }

func (h *fakeHost) TimeZone(context.Context) *time.Location { return time.UTC }

func (h *fakeHost) QueueWake(context.Context, *store.Queries, string, string, string) error {
	return nil
}

func (h *fakeHost) KickWakes() {}

func (h *fakeHost) Envelope(kind, id, _, _, _, text string) string {
	return kind + " " + id + " " + text
}

func (h *fakeHost) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID}
}

func (h *fakeHost) OwnRun(context.Context, *computers.Machine, string) (store.Run, error) {
	return h.run, h.ownErr
}

func (h *fakeHost) ReplyRef(context.Context, string, string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return nil, nil, errors.New("no such message")
}

func (h *fakeHost) RunAgentTool(context.Context, store.Run, store.Thread, *pb.AgentToolCall) (string, error) {
	return "", nil
}

func (h *fakeHost) SessionFinished(context.Context, store.Thread, string, bool) {}

func (h *fakeHost) CaptionScreen(context.Context, store.Run, []*pb.StreamEvent) {}

func (h *fakeHost) MachineName(context.Context, string) string { return "" }

func (h *fakeHost) EmitThreadState(context.Context, store.Thread) {}

func (h *fakeHost) emitCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.emits)
}

// fakeLink is a connected computer's socket: it keeps what was pushed down it.
type fakeLink struct {
	mu     sync.Mutex
	pushed []*pb.Event
	err    error
}

func (l *fakeLink) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pushed = append(l.pushed, ev)
	return l.err
}

func (l *fakeLink) Close(string) {}

func (l *fakeLink) events() []*pb.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]*pb.Event(nil), l.pushed...)
}

// fakeModels lists exactly the harness/model pairs it holds.
type fakeModels map[string]bool

func (m fakeModels) Lists(_ context.Context, h, id string) bool { return m[h+"/"+id] }

func (m fakeModels) Fits(_ context.Context, h, _, id string) bool { return m[h+"/"+id] }

func (m fakeModels) ForRun(_ context.Context, t store.Thread, _ string) string { return t.Model }

// fakeCerts answers every request as one machine, or refuses with a status.
type fakeCerts struct {
	machine string
	code    int
	why     string
}

func (c fakeCerts) CertMachine(*http.Request) (string, int, string) { return c.machine, c.code, c.why }

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// newTestHub is a hub with no store behind it: only what answers before the store is reachable.
func newTestHub(host *fakeHost, models fakeModels) *Hub {
	return NewHub(nil, nil, nil, computers.NewOnline(), quietLogger(), Parts{Models: models}, host)
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error %v is not a wire error", err)
	}
	return we.Code
}
