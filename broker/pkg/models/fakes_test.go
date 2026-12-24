package models

import (
	"context"
	"errors"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// settings stands in for the database: the settings table as a map, which is all the catalog reads and writes.
type settings struct {
	mu     sync.Mutex
	rows   map[string][]byte
	putErr error
	// meanwhile happens before and after each time that a row is read or written.
	meanwhile func()
}

func (s *settings) during() func() {
	if s.meanwhile == nil {
		return func() {}
	}
	s.meanwhile()
	return s.meanwhile
}

func (s *settings) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	after := s.during()
	defer after()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.putErr != nil {
		return pgconn.CommandTag{}, s.putErr
	}
	s.rows[args[0].(string)] = args[1].([]byte)
	return pgconn.CommandTag{}, nil
}

func (s *settings) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("the catalog lists no rows")
}

func (s *settings) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	after := s.during()
	defer after()
	s.mu.Lock()
	defer s.mu.Unlock()
	return row{value: s.rows[args[0].(string)]}
}

func (s *settings) get(key string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[key]
}

func (s *settings) put(key string, value []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[key] = value
}

type row struct{ value []byte }

func (r row) Scan(dest ...any) error {
	if r.value == nil {
		return pgx.ErrNoRows
	}
	*dest[0].(*[]byte) = r.value
	return nil
}

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

type audited struct{ actor, action string }

// host is the rest of the broker as the catalog sees it.
type host struct {
	mu sync.Mutex
	// machine is the one online computer with the harness; nil when there is none.
	machine   *computers.Machine
	askedOnly []string
	providers map[string]string
	emits     []emitted
	audits    []audited
}

func (h *host) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.emits = append(h.emits, emitted{stream, ev})
	return ev
}

func (h *host) Audit(_ context.Context, actor, action string, _ any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, audited{actor, action})
}

func (h *host) MachineWith(_ context.Context, _, only string) *computers.Machine {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.askedOnly = append(h.askedOnly, only)
	return h.machine
}

func (h *host) ProviderOf(_, model string) string { return h.providers[model] }

// link is a computer's socket: it keeps the events pushed down it.
type link struct {
	mu      sync.Mutex
	pushed  []*pb.Event
	pushErr error
}

func (l *link) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.pushErr != nil {
		return l.pushErr
	}
	l.pushed = append(l.pushed, ev)
	return nil
}

func (l *link) Close(string) {}

func (l *link) events() []*pb.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]*pb.Event(nil), l.pushed...)
}
