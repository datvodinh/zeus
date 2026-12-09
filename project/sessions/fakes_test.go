package sessions

import (
	"context"
	"errors"
	"sync"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

type woken struct{ project, kind, env string }

// fakeHost records what sessions tell the rest of the broker.
type fakeHost struct {
	mu       sync.Mutex
	settings *pb.Settings
	wakes    []woken
	emits    int
	audits   int
}

func (h *fakeHost) Emit(_ context.Context, _ string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.emits++
	return ev
}

func (h *fakeHost) Audit(context.Context, string, string, any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits++
}

func (h *fakeHost) Settings(context.Context) *pb.Settings {
	if h.settings != nil {
		return h.settings
	}
	return &pb.Settings{}
}

func (h *fakeHost) Wake(_ context.Context, project, kind, env string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wakes = append(h.wakes, woken{project, kind, env})
}

func (h *fakeHost) Envelope(kind, id, from, trust, name, text string) string {
	return kind + "|" + id + "|" + from + "|" + trust + "|" + name + "|" + text
}

// newTestService has no store, hub, nodes or inbox behind it: only what answers before those is reachable.
func newTestService(host *fakeHost) *Service { return New(nil, nil, nil, nil, nil, host) }

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error %v is not a wire error", err)
	}
	return we.Code
}
