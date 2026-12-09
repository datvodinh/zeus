package memory

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type wake struct{ project, kind, id, subject, body string }

// fakeHost records what memory asks of the rest of the broker.
type fakeHost struct {
	mu        sync.Mutex
	wakes     []wake
	merged    []int
	mergeErr  error
	loc       *time.Location
	approvals []*pb.Approval
	schedules []*pb.Schedule
	// hidden are the threads no other thread may see.
	hidden map[string]bool
}

func newHost() *fakeHost { return &fakeHost{loc: time.UTC, hidden: map[string]bool{}} }

func (h *fakeHost) Wake(_ context.Context, project, kind, id, subject, body string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.wakes = append(h.wakes, wake{project, kind, id, subject, body})
}

func (h *fakeHost) woke() []wake {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.wakes)
}

func (h *fakeHost) TimeZone(context.Context) *time.Location { return h.loc }

// Env reads a thread's environment from its goal, which these tests set to it.
func (h *fakeHost) Env(t store.Thread) string { return t.Goal }

func (h *fakeHost) VisibleTo(_ context.Context, _, to store.Thread) bool { return !h.hidden[to.ID] }

func (h *fakeHost) PendingApprovals(context.Context) ([]*pb.Approval, error) {
	return h.approvals, nil
}

func (h *fakeHost) Schedules(context.Context, string) ([]*pb.Schedule, error) {
	return h.schedules, nil
}

func (h *fakeHost) MergeProposal(_ context.Context, _ string, number int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.merged = append(h.merged, number)
	return h.mergeErr
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// newService is memory with no database: for what answers before the store is asked.
func newService(h *fakeHost) *Service { return New(nil, nil, h, nil, quiet()) }

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
	if we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func TestMemoryJSONShowsAnEntryAsToolsSeeIt(t *testing.T) {
	t.Parallel()
	day := time.Date(2026, 3, 1, 23, 30, 0, 0, time.FixedZone("west", -5*3600))
	full := memoryJSON(store.MemoryEntry{
		ID: "mem_1", ProjectID: pgtype.Text{String: "p1", Valid: true}, Env: "prod", Kind: "commitment", Subject: "deploy", Body: "Ship Friday",
		Pinned: true, Status: "active", Version: 3, Supersedes: "mem_0", SupersededBy: "mem_2", Actor: "coordinator", ThreadID: "thr_1",
		UpdatedAt: ts(day), DueAt: ts(day), ExpiresAt: ts(day.Add(time.Hour)),
	})
	want := map[string]any{
		"id": "mem_1", "kind": "commitment", "subject": "deploy", "text": "Ship Friday", "status": "active", "version": int32(3), "pinned": true,
		"scope": "project", "by": "coordinator", "updated": "2026-03-02", "env": "prod", "thread": "thr_1", "superseded_by": "mem_2",
		"supersedes": "mem_0", "due": "2026-03-02T04:30:00Z", "expires_at": "2026-03-02T05:30:00Z",
	}
	if len(full) != len(want) {
		t.Errorf("fields = %d, want %d: %v", len(full), len(want), full)
	}
	for k, v := range want {
		if full[k] != v {
			t.Errorf("%s = %v, want %v", k, full[k], v)
		}
	}
}

func TestMemoryJSONLeavesOutWhatAnEntryDoesNotHave(t *testing.T) {
	t.Parallel()
	m := memoryJSON(store.MemoryEntry{ID: "mem_1", Kind: "fact", Subject: "s", Body: "b", Status: "active"})
	if m["scope"] != "workspace" {
		t.Errorf("scope = %v, want workspace for an entry with no project", m["scope"])
	}
	for _, k := range []string{"env", "thread", "superseded_by", "supersedes", "due", "expires_at"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s is there with no value", k)
		}
	}
}

func TestVisibleKeepsAnEnvironmentsEntriesToItsOwnThreads(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	prod, dev := &store.Thread{Goal: "prod"}, &store.Thread{Goal: "dev"}
	cases := []struct {
		name string
		env  string
		t    *store.Thread
		want bool
	}{
		{"the coordinator sees everything", "prod", nil, true},
		{"an entry for every environment", "", dev, true},
		{"the same environment", "prod", prod, true},
		{"another environment", "prod", dev, false},
	}
	for _, c := range cases {
		if got := s.Visible(store.MemoryEntry{Env: c.env}, c.t); got != c.want {
			t.Errorf("%s: visible = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMemArgsTrimsAndTakesAPathAsTheSubject(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                string
		args                map[string]any
		kind, subject, text string
	}{
		{"trimmed", map[string]any{"kind": " fact ", "subject": " deploy ", "text": "\nShip\n"}, "fact", "deploy", "Ship"},
		{"a path stands in for the subject", map[string]any{"path": "deploy.md", "text": "Ship"}, "", "deploy", "Ship"},
		{"the subject wins over the path", map[string]any{"subject": "a", "path": "b.md"}, "", "a", ""},
		{"wrong types read as empty", map[string]any{"kind": 1, "subject": []any{"x"}, "text": true}, "", "", ""},
		{"nothing", nil, "", "", ""},
	}
	for _, c := range cases {
		kind, subject, text := memArgs(c.args)
		if kind != c.kind || subject != c.subject || text != c.text {
			t.Errorf("%s: got %q %q %q, want %q %q %q", c.name, kind, subject, text, c.kind, c.subject, c.text)
		}
	}
}

func TestCheckMemoryAcceptsEveryKind(t *testing.T) {
	t.Parallel()
	for _, kind := range memoryKinds {
		if err := checkMemory(kind, "deploy", strings.Repeat("é", memoryBodyMax)); err != nil {
			t.Errorf("%s with a full-length text refused: %v", kind, err)
		}
	}
	if err := checkMemory("fact", strings.Repeat("s", 80), "x"); err != nil {
		t.Errorf("an 80-character subject refused: %v", err)
	}
}

func TestCheckMemoryRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, kind, subject, text, want string }{
		{"an unknown kind", "note", "s", "x", "kind is one of"},
		{"no kind", "", "s", "x", "kind is one of"},
		{"no subject", "fact", "", "x", "subject is 1 to 80"},
		{"a subject too long", "fact", strings.Repeat("s", 81), "x", "subject is 1 to 80"},
		{"no text", "fact", "s", "", "text is empty"},
		{"a text too long", "fact", "s", strings.Repeat("x", memoryBodyMax+1), "over 600 characters"},
		{"a token", "fact", "s", "the key is ghp_" + strings.Repeat("a", 20), "looks like a secret"},
		{"a private key", "pointer", "s", "-----BEGIN RSA PRIVATE KEY-----", "looks like a secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkMemory(c.kind, c.subject, c.text)
			wantCode(t, err, "bad_request")
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to say %q", err, c.want)
			}
		})
	}
}

func TestAnyStringsKeepsOnlyTheStrings(t *testing.T) {
	t.Parallel()
	if got := anyStrings([]any{"a", 1, nil, "b", []any{"c"}}); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("anyStrings = %q", got)
	}
	for _, v := range []any{nil, "a", []string{"a"}, map[string]any{}, 3} {
		if got := anyStrings(v); got != nil {
			t.Errorf("anyStrings(%v) = %q, want nothing", v, got)
		}
	}
}

func TestTakeProposalsReturnsThemOnce(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	run := "run_take_" + t.Name()
	memProposals.Store(run, &runProposals{ids: []string{"mem_a", "mem_b"}})
	if got := s.TakeProposals(run); !slices.Equal(got, []string{"mem_a", "mem_b"}) {
		t.Errorf("first take = %q", got)
	}
	if got := s.TakeProposals(run); got != nil {
		t.Errorf("second take = %q, want nothing", got)
	}
	if got := s.TakeProposals("run_never_proposed"); got != nil {
		t.Errorf("a run with no proposals gave %q", got)
	}
}
