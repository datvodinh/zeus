//go:build integration

package chat

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	"example.com/app/shared/seam"
)

// outboxWorld is projects p1, p2 and p3 on a real database, and a coordinator over it whose host the test drives.
func outboxWorld(t testing.TB) (*pgxpool.Pool, *fakeHost) {
	t.Helper()
	pool := dbtest.Pool(t)
	if _, err := pool.Exec(context.Background(), `INSERT INTO projects (id, name) VALUES ('p1', 'One'), ('p2', 'Two'), ('p3', 'Three')`); err != nil {
		t.Fatal(err)
	}
	h := &fakeHost{away: map[string]bool{}, projects: []seam.ProjectName{{ID: "p1", Name: "One"}, {ID: "p2", Name: "Two"}, {ID: "p3", Name: "Three"}}}
	return pool, h
}

// dbCoordinator is a coordinator over pool; made again, it is a restarted project side.
func dbCoordinator(pool *pgxpool.Pool, h *fakeHost) *Coordinator {
	q := store.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewCoordinator(q, eventlog.New(pool), computers.NewOnline(), logger, Parts{Messages: NewMessages(q, nil, nil, nil, h), Logins: &fakeLogins{}}, h)
}

func (h *fakeHost) setAway(project string, away bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.away[project] = away
}

func (h *fakeHost) texts() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, m := range h.sent {
		out = append(out, m.To+":"+m.Text)
	}
	return out
}

func (h *fakeHost) lines(stream string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.emits {
		if e.stream == stream && e.ev.GetQuietLine() != nil {
			out = append(out, e.ev.GetQuietLine().Text)
		}
	}
	return out
}

func waiting(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM project_outbox`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// T3.5: a message to a project whose computer is away waits and the tool says so; it counts against the limits when
// written, not again when it goes; one written after it to the same project waits behind it; one that waited past
// 7 days, or is refused when it goes, is dropped with a line in the sender's chat.
func TestTheOutboxExpiresAndCounts(t *testing.T) {
	ctx := context.Background()
	pool, h := outboxWorld(t)
	s := dbCoordinator(pool, h)
	s.wakes.Store("wk_auto", &wakeTurn{kind: "thread.message", start: time.Now()})
	h.setAway("p2", true)
	for i := range acrossRounds {
		out, err := s.messageProject(ctx, "wk_auto", "p1", "p2", "held "+string(rune('1'+i)))
		if err != nil || out != `{"ok":true,"held":true}` {
			t.Fatalf("message %d to an away project: %q, %v", i+1, out, err)
		}
	}
	if _, err := s.messageProject(ctx, "wk_auto", "p1", "p2", "one more"); codeOf(err) != "rate_limited" {
		t.Fatalf("a sixth message after five held ones: %v, want rate_limited", err)
	}
	if out, err := s.messageProject(ctx, "wk_auto", "p1", "p3", "straight"); err != nil || out != `{"ok":true}` {
		t.Fatalf("a message to a project that is there: %q, %v", out, err)
	}
	if n := waiting(t, pool); n != acrossRounds {
		t.Fatalf("%d messages wait, want %d", n, acrossRounds)
	}

	s.SendOutbox(ctx, time.Now())
	if got := h.texts(); len(got) != 1 || waiting(t, pool) != acrossRounds {
		t.Fatalf("a pass while p2 is still away sent %v and left %d", got, waiting(t, pool))
	}
	h.setAway("p2", false)
	s = dbCoordinator(pool, h)
	s.wakes.Store("wk_person", &wakeTurn{kind: "chat.message", start: time.Now()})
	if out, err := s.messageProject(ctx, "wk_person", "p1", "p2", "after"); err != nil || out != `{"ok":true,"held":true}` {
		t.Fatalf("a message behind waiting ones: %q, %v, want it to wait in line", out, err)
	}
	s.SendOutbox(ctx, time.Now())
	want := []string{"p3:straight", "p2:held 1", "p2:held 2", "p2:held 3", "p2:held 4", "p2:held 5", "p2:after"}
	if got := h.texts(); !slices.Equal(got, want) || waiting(t, pool) != 0 {
		t.Fatalf("after the pass: sent %v, %d wait; want %v and none", got, waiting(t, pool), want)
	}
	if n := len(s.across.sent["p1"]); n != 1 {
		t.Fatalf("%d messages counted this minute after a restart and a pass, want only the one written", n)
	}

	h.setAway("p2", true)
	if _, err := s.messageProject(ctx, "wk_person", "p1", "p2", "too late"); err != nil {
		t.Fatal(err)
	}
	s.SendOutbox(ctx, time.Now().Add(outboxKeep-time.Minute))
	if waiting(t, pool) != 1 {
		t.Fatal("a message under 7 days old was dropped")
	}
	s.SendOutbox(ctx, time.Now().Add(outboxKeep+time.Minute))
	if waiting(t, pool) != 0 || slices.Contains(h.texts(), "p2:too late") {
		t.Fatalf("a message past 7 days: %d wait, sent %v", waiting(t, pool), h.texts())
	}
	if lines := h.lines("chat:p1"); !slices.Equal(lines, []string{"A message to Two was not delivered: its computer was away for 7 days"}) {
		t.Fatalf("the sender's chat says %q", lines)
	}

	if _, err := s.messageProject(ctx, "wk_person", "p1", "p2", "refused"); err != nil {
		t.Fatal(err)
	}
	h.setAway("p2", false)
	h.sendErr = wire.Errf("not_found", "no such project")
	s.SendOutbox(ctx, time.Now())
	if lines := h.lines("chat:p1"); waiting(t, pool) != 0 || len(lines) != 2 || lines[1] != "A message to Two was not delivered: no such project" {
		t.Fatalf("a refused message: %d wait, the chat says %q", waiting(t, pool), lines)
	}
}
