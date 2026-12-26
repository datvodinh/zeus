package chat

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/project/artifacts"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

var errNoStore = errors.New("no store in a unit test")

// emptyDB is a store that holds nothing: every read finds no row and every write fails. A turn may look at things.
type emptyDB struct{}

func (emptyDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errNoStore
}

func (emptyDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, errNoStore }

func (emptyDB) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	if strings.Contains(sql, "CountCoordinatorRead") {
		return row{}
	}
	return row{pgx.ErrNoRows}
}

type row struct{ err error }

func (r row) Scan(...any) error { return r.err }

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

type woken struct{ project, kind, env string }

// fakeHost records what the chat side asks of the rest of the project side.
type fakeHost struct {
	mu          sync.Mutex
	emits       []emitted
	wakes       []woken
	sent        []seam.ProjectMessage
	projects    []seam.ProjectName
	projectsErr error
	sendErr     error
	// away are the projects whose computer is away: a message to one is refused with seam.ErrAway.
	away        map[string]bool
	settings    *pb.Settings
	usages      []*pb.Usage
	connections []*pb.CredentialInfo
	listErr     error
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ev.Id == "" {
		ev.Id = "ev" + string(rune('1'+len(h.emits)))
	}
	h.emits = append(h.emits, emitted{stream, ev})
	return ev
}

func (h *fakeHost) EmitAll(ctx context.Context, stream string, evs []*pb.StreamEvent, _ func(*store.Queries) error) error {
	for _, ev := range evs {
		h.Emit(ctx, stream, ev)
	}
	return errNoStore
}

func (h *fakeHost) ShowAndWake(ctx context.Context, project string, ev *pb.StreamEvent, kind, env string) error {
	h.Emit(ctx, "chat:"+project, ev)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wakes = append(h.wakes, woken{project, kind, env})
	return nil
}

func (*fakeHost) Envelope(kind, id, from, trust, name, text string) string {
	return kind + "|" + id + "|" + from + "|" + trust + "|" + name + "|" + text
}

func (h *fakeHost) Settings(context.Context) *pb.Settings {
	if h.settings != nil {
		return h.settings
	}
	return &pb.Settings{CoordinatorHosts: []*pb.CoordinatorHost{{Harness: "claude-code"}}}
}

func (h *fakeHost) Usages(context.Context) ([]*pb.Usage, error) { return h.usages, h.listErr }

func (h *fakeHost) Connections(context.Context) []*pb.CredentialInfo { return h.connections }

func (*fakeHost) HostChanged(context.Context, string, ...string) {}

func (h *fakeHost) Projects(context.Context) ([]seam.ProjectName, error) {
	return h.projects, h.projectsErr
}

func (h *fakeHost) MessageProject(_ context.Context, m seam.ProjectMessage) error {
	if h.sendErr != nil {
		return h.sendErr
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.away[m.To] {
		return seam.ErrAway
	}
	h.sent = append(h.sent, m)
	return nil
}

type fakeLogins struct{ reports []*pb.LoginReport }

func (l *fakeLogins) CoordinatorReport(_ context.Context, r *pb.LoginReport) {
	l.reports = append(l.reports, r)
}

// unitCoordinator is a coordinator over an empty store, with messages that share its host.
func unitCoordinator(h *fakeHost) *Coordinator {
	q := store.New(emptyDB{})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	msgs := NewMessages(q, nil, nil, nil, h)
	arts := artifacts.New(nil, q, nil, nil, nil, logger)
	return NewCoordinator(q, nil, computers.NewOnline(), logger, Parts{Messages: msgs, Artifacts: arts, Logins: &fakeLogins{}}, h)
}

// codeOf is the protocol error code of err, or "" when it has none.
func codeOf(err error) string {
	if e, ok := errors.AsType[*wire.Error](err); ok {
		return e.Code
	}
	return ""
}
