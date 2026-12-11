//go:build integration

package fleet

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/pkg/pairing"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// host is the rest of the broker as fleet sees it: it records what it is asked and answers from its fields.
type host struct {
	mu        sync.Mutex
	events    []*pb.StreamEvent
	streams   []string
	calls     []string
	harnesses []string
	hosted    map[string][]string
	active    int
	last      time.Time
	editorOn  bool
	replaced  chan struct{}
	asked     chan store.Machine
}

func newHost() *host {
	return &host{
		harnesses: []string{"claude-code"}, hosted: map[string][]string{},
		replaced: make(chan struct{}, 8), asked: make(chan store.Machine, 8),
	}
}

func (h *host) note(format string, args ...any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls = append(h.calls, fmt.Sprintf(format, args...))
}

func (h *host) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.streams = append(h.streams, stream)
	h.events = append(h.events, ev)
	return ev
}

func (h *host) Audit(_ context.Context, actor, action string, detail any) {
	b, _ := json.Marshal(detail)
	h.note("audit %s %s %s", actor, action, b)
}

func (h *host) MoveRunsOff(_ context.Context, machine, why string) {
	h.note("move runs off %s: %s", machine, why)
}

func (h *host) ComputerRemoved(_ context.Context, machine string) {
	h.note("hand on the projects of %s", machine)
}

func (h *host) ReplacePaused(context.Context) { h.replaced <- struct{}{} }

func (h *host) ClearPairing(_ context.Context, machine, status string) {
	h.note("clear pairing %s %s", machine, status)
}

func (h *host) HostHarnesses(context.Context) []string { return h.harnesses }

func (h *host) HostedProjects(_ context.Context, machine string) []string { return h.hosted[machine] }

func (h *host) Runs(context.Context, string) (int, pgtype.Timestamptz) {
	return h.active, pgval.Tsz(h.last)
}

func (h *host) EditorOn() bool { return h.editorOn }

func (h *host) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name, Status: m.Status}
}

func (h *host) RequestPair(_ context.Context, m store.Machine) { h.asked <- m }

// Facts keeps what the tests read back: the harnesses, the repositories and the description.
func (*host) Facts(_, description string, f *pb.Machine) []byte {
	b, _ := json.Marshal(computers.Facts{Harnesses: f.Harnesses, Repos: f.Repos, Description: description})
	return b
}

func (h *host) has(call string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Contains(h.calls, call)
}

func (h *host) said() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.calls)
}

// lastEvent is the latest event and the stream it went on.
func (h *host) lastEvent(t *testing.T) (string, *pb.StreamEvent) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.events) == 0 {
		t.Fatal("no event was emitted")
	}
	return h.streams[len(h.streams)-1], h.events[len(h.events)-1]
}

func (h *host) eventCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.events)
}

// wait fails the test when nothing arrives on ch in time.
func wait[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

// rig is fleet wired to a real database, with the rest of the broker faked.
type rig struct {
	pool     *pgxpool.Pool
	q        *store.Queries
	ca       *pairing.CA
	online   *computers.Online
	host     *host
	pairing  *Pairing
	installs *Installs
	machines *Machines
}

func newRig(t *testing.T) *rig {
	t.Helper()
	pool := dbtest.Pool(t)
	r := &rig{pool: pool, q: store.New(pool), ca: newCA(t), online: computers.NewOnline(), host: newHost()}
	r.pairing = NewPairing(r.q, r.ca, "wss://daemon.example.com", r.host)
	downloads := t.TempDir()
	signFolder(t, downloads, releaseKey, "1.0.0", map[string]string{"daemon-linux-amd64": "ELF"})
	r.installs = NewInstalls(InstallConfig{PublicURL: "https://app.example.com", DaemonURL: "wss://daemon.example.com", DownloadDir: downloads, ReleaseKey: releasePub}, r.q, r.online, quiet())
	r.machines = NewMachines(r.q, pool, r.ca, r.online, r.pairing, r.installs, r.host)
	return r
}

// add stores a machine with a new key, in the status given.
func (r *rig) add(t *testing.T, id, role, status, facts string) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	if facts == "" {
		facts = "{}"
	}
	ctx := context.Background()
	if _, err := r.q.CreateMachine(ctx, store.CreateMachineParams{ID: id, Name: "name-" + id, Role: role, Os: "linux", Arch: "arm64", Facts: []byte(facts), PublicKey: pub}); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		if _, err = r.q.SetMachineStatus(ctx, store.SetMachineStatusParams{ID: id, Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	return pub
}

func (r *rig) get(t *testing.T, id string) store.Machine {
	t.Helper()
	m, err := r.q.GetMachine(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
