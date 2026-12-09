package files

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type auditRow struct {
	actor, action string
	detail        any
}

// fakeHost stands in for the rest of the broker and records what files told it.
type fakeHost struct {
	mu      sync.Mutex
	events  []*pb.StreamEvent
	streams []string
	audits  []auditRow

	machine string
	code    int
	why     string
	hidden  map[string]bool
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events, h.streams = append(h.events, ev), append(h.streams, stream)
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, auditRow{actor, action, detail})
}

func (h *fakeHost) TimeZone(context.Context) *time.Location { return time.UTC }

func (h *fakeHost) MemoryVisible(e store.MemoryEntry, _ *store.Thread) bool { return !h.hidden[e.ID] }

func (h *fakeHost) CertMachine(*http.Request) (string, int, string) { return h.machine, h.code, h.why }

// changes lists the file.changed events so far as "change path".
func (h *fakeHost) changes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, ev := range h.events {
		if fc := ev.GetFileChanged(); fc != nil {
			out = append(out, fc.Change+" "+fc.File.Path)
		}
	}
	return out
}

// wantCode fails unless err is a wire error with this code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error with code %s", err, code)
	}
	if we.Code != code {
		t.Fatalf("error code = %s (%s), want %s", we.Code, we.Message, code)
	}
}
