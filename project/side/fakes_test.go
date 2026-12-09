package side

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// fakeDB is a store with no rows but, when setting is set, the workspace's settings. With err set every read
// fails with it instead of finding nothing.
type fakeDB struct {
	setting []byte
	err     error
}

func (d fakeDB) fail() error {
	if d.err != nil {
		return d.err
	}
	return pgx.ErrNoRows
}

func (d fakeDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, d.fail()
}

func (d fakeDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, d.fail() }

func (d fakeDB) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	if d.setting != nil && strings.Contains(sql, "FROM settings") {
		return bytesRow(d.setting)
	}
	return errRow{d.fail()}
}

type errRow struct{ err error }

func (r errRow) Scan(...any) error { return r.err }

type bytesRow []byte

func (r bytesRow) Scan(dest ...any) error {
	*dest[0].(*[]byte) = r
	return nil
}

// fakeControl is the control side as the project side sees it; it records what it is told.
type fakeControl struct {
	mu       sync.Mutex
	changed  [][]string
	projects []seam.ProjectName
	sent     []seam.ProjectMessage
	machines []*pb.Machine
}

func (*fakeControl) CertMachine(*http.Request) (string, int, string) {
	return "", http.StatusUnauthorized, "no certificate"
}

func (*fakeControl) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name}
}

func (c *fakeControl) Machines(context.Context) ([]*pb.Machine, error) { return c.machines, nil }

func (*fakeControl) DecideMachine(context.Context, who.Identity, string, string) error { return nil }

func (c *fakeControl) MachinesChanged(_ context.Context, machines ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed = append(c.changed, machines)
}

func (*fakeControl) SaveRule(context.Context, []byte) error { return nil }

func (*fakeControl) PushApproval(*pb.Approval) {}

func (*fakeControl) PushQuestion(*pb.Question) {}

func (c *fakeControl) Projects(context.Context) ([]seam.ProjectName, error) { return c.projects, nil }

func (c *fakeControl) MessageProject(_ context.Context, m seam.ProjectMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent = append(c.sent, m)
	return nil
}

type fakeStepUp bool

func (f fakeStepUp) SteppedUp(context.Context, who.Identity) bool { return bool(f) }

// unitSide is the project side built over a store with no rows.
func unitSide(db fakeDB) (*Side, *fakeControl) {
	c := &fakeControl{}
	return New(Config{}.WithDefaults(), Deps{
		Q: store.New(db), Online: computers.NewOnline(), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Control: c, StepUp: fakeStepUp(false),
	}), c
}

func codeOf(err error) string {
	if e, ok := errors.AsType[*wire.Error](err); ok {
		return e.Code
	}
	return ""
}

var ada = who.Identity{UserID: "u1", Name: "Ada"}
