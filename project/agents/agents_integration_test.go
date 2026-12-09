//go:build integration

package agents

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type recHost struct {
	mu       sync.Mutex
	audits   []string
	replaced chan struct{}
}

func (h *recHost) Audit(_ context.Context, actor, action string, _ any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, actor+" "+action)
}

func (h *recHost) ReplacePaused(context.Context) { h.replaced <- struct{}{} }

func (h *recHost) waitReplaced(t *testing.T) {
	t.Helper()
	select {
	case <-h.replaced:
	case <-time.After(10 * time.Second):
		t.Fatal("paused threads were not placed again within 10s")
	}
}

var you = who.Identity{UserID: "u1"}

func TestSetAddsChangesAndDeleteRemovesAnAgent(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	h := &recHost{replaced: make(chan struct{}, 8)}
	s := New(q, h)
	ctx := context.Background()

	if got := s.List(ctx); len(got) != 0 {
		t.Fatalf("a new workspace has agents: %v", got)
	}
	a, err := s.Set(ctx, you, &pb.Agent{Harness: "codex", Model: "gpt", AutoTests: true})
	if err != nil {
		t.Fatal(err)
	}
	h.waitReplaced(t)
	if a.Id == "" || a.MaxParallel != 2 {
		t.Errorf("new agent = %v, want an id and the default of 2 in parallel", a)
	}
	b, err := s.Set(ctx, you, &pb.Agent{Harness: "claude-code", MaxParallel: 5, Machines: []string{"mac"}})
	if err != nil {
		t.Fatal(err)
	}
	h.waitReplaced(t)

	a.Model, a.AutoTests = "gpt-next", false
	if _, err := s.Set(ctx, you, a); err != nil {
		t.Fatal(err)
	}
	h.waitReplaced(t)
	// A second service reads what the first stored: the list is in the database, not in memory.
	list := New(q, h).List(ctx)
	if len(list) != 2 || list[0].Id != a.Id || list[0].Model != "gpt-next" || list[0].AutoTests || list[1].Id != b.Id ||
		list[1].MaxParallel != 5 || !slices.Equal(list[1].Machines, []string{"mac"}) {
		t.Fatalf("List = %v", list)
	}

	_, err = s.Set(ctx, you, &pb.Agent{Id: "ag_gone", Harness: "codex"})
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "not_found" {
		t.Errorf("Set on an unknown id: %v, want not_found", err)
	}

	if err := s.Delete(ctx, you, a.Id); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, you, "ag_gone"); err != nil {
		t.Errorf("Delete of an unknown agent: %v", err)
	}
	if list := s.List(ctx); len(list) != 1 || list[0].Id != b.Id {
		t.Fatalf("after the delete, List = %v", list)
	}
	want := []string{"u1 agent.set", "u1 agent.set", "u1 agent.set", "u1 agent.delete", "u1 agent.delete"}
	if !slices.Equal(h.audits, want) {
		t.Errorf("audits = %v, want %v", h.audits, want)
	}
}

func TestListSkipsWhatIsNotAnAgent(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	s := New(q, &recHost{replaced: make(chan struct{}, 1)})
	ctx := context.Background()
	for _, stored := range []string{`"not a list"`, `{"harness":"codex"}`, `null`} {
		if err := q.PutSetting(ctx, store.PutSettingParams{Key: "agents", Value: []byte(stored)}); err != nil {
			t.Fatal(err)
		}
		if got := s.List(ctx); len(got) != 0 {
			t.Errorf("List over %s = %v, want none", stored, got)
		}
	}
	mixed := `[{"id":"ag_1","harness":"codex","someNewField":true}, 7, "x", {"id":"ag_2","harness":"opencode"}, {"maxParallel":"many"}]`
	if err := q.PutSetting(ctx, store.PutSettingParams{Key: "agents", Value: []byte(mixed)}); err != nil {
		t.Fatal(err)
	}
	got := s.List(ctx)
	if len(got) != 2 || got[0].Id != "ag_1" || got[1].Id != "ag_2" {
		t.Fatalf("List = %v, want the two entries that are agents", got)
	}
}
