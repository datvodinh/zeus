//go:build integration

package chat

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// line is a computer's connection that keeps what it was sent, or refuses it.
type line struct {
	wakes  []*pb.Wake
	broken bool
}

func (l *line) Push(_ context.Context, ev *pb.Event) error {
	if l.broken {
		return errors.New("the connection ended")
	}
	if w := ev.GetWake(); w != nil {
		l.wakes = append(l.wakes, w)
	}
	return nil
}

func (*line) Close(string) {}

func stateOf(t *testing.T, pool *pgxpool.Pool, wake string) string {
	t.Helper()
	var state string
	if err := pool.QueryRow(context.Background(), `SELECT state FROM wakes WHERE id = $1`, wake).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

// A wake's row follows its turns: a hand-out its computer no longer has is given back and handed out again, only the
// latest one can end it, and once.
func TestAWakeIsHandedOutUntilOneTurnEndsIt(t *testing.T) {
	ctx := context.Background()
	pool, h := outboxWorld(t)
	// The host has a session, so its wake needs no context pack.
	if _, err := pool.Exec(ctx, `INSERT INTO machines (id, name, role, public_key, status) VALUES ('m1', 'one', 'code', 'k', 'approved');
		INSERT INTO coordinator_state (project_id, host_session) VALUES ('p1', 'session');
		UPDATE projects SET coordinator_machine = 'm1' WHERE id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	s := dbCoordinator(pool, h)
	l := &line{broken: true}
	m := computers.NewMachine("m1", "one", l)
	s.online.Add(m)
	ask := func(p any) error {
		req := &pb.Request{}
		switch p := p.(type) {
		case *pb.WakeDone:
			req.Params = &pb.Request_WakeDone{WakeDone: p}
		case *pb.CoordToolCall:
			req.Params = &pb.Request_CoordTool{CoordTool: p}
		case *pb.CoordEvents:
			req.Params = &pb.Request_CoordEvents{CoordEvents: p}
		}
		_, err := s.FromMachine(ctx, m, req)
		return err
	}

	s.Wake(ctx, "p1", "chat.message", `{"text":"hello"}`)
	s.handWake(ctx, "p1")
	if len(l.wakes) != 0 {
		t.Fatal("a broken connection took a wake")
	}
	l.broken = false
	s.handWake(ctx, "p1")
	if len(l.wakes) != 1 || l.wakes[0].Attempt != 2 {
		t.Fatalf("after a push that failed the computer got %v, want the second hand-out", l.wakes)
	}
	wake := l.wakes[0].Id
	s.handWake(ctx, "p1")
	if len(l.wakes) != 1 || stateOf(t, pool, wake) != "running" {
		t.Fatalf("a running wake was handed out again: %v, %s", l.wakes, stateOf(t, pool, wake))
	}

	for range lostAfter {
		s.Reconcile(ctx, "m1", &pb.MachineWakes{})
	}
	if got := stateOf(t, pool, wake); got != "queued" {
		t.Fatalf("a wake its computer does not have is %s, want queued", got)
	}
	s.handWake(ctx, "p1")
	if len(l.wakes) != 2 || l.wakes[1].Attempt != 3 {
		t.Fatalf("the computer got %v, want a third hand-out", l.wakes)
	}

	text := func(n int64, says string) *pb.StreamEvent {
		return &pb.StreamEvent{Id: "t" + string(rune('0'+n)), Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: says}}}
	}
	for _, refused := range []any{
		&pb.CoordEvents{Wake: wake, Attempt: 2, First: 1, Events: []*pb.StreamEvent{text(1, "from the turn that was given up")}},
		&pb.CoordToolCall{Wake: wake, Attempt: 2, Call: 1, Tool: "post_message", ArgsJson: `{"text":"from the turn that was given up"}`},
		&pb.WakeDone{Wake: wake, Attempt: 2, Outcome: "ok"},
	} {
		if err := ask(refused); codeOf(err) != "forbidden" {
			t.Fatalf("%T of the hand-out before: %v, want forbidden", refused, err)
		}
	}
	for _, b := range []*pb.CoordEvents{
		{Wake: wake, Attempt: 3, First: 1, Events: []*pb.StreamEvent{text(1, "one"), text(2, "two")}},
		{Wake: wake, Attempt: 3, First: 1, Events: []*pb.StreamEvent{text(1, "one"), text(2, "two"), text(3, "three")}},
	} {
		if err := ask(b); err != nil {
			t.Fatal(err)
		}
	}
	evs, err := s.log.Last(ctx, eventlog.ChatStream("p1"), []string{"chat.message"}, 100)
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, ev := range evs {
		said = append(said, ev.GetChatMessage().GetText())
	}
	if len(said) != 3 || said[0] != "one" || said[1] != "two" || said[2] != "three" {
		t.Fatalf("the chat has %q, want one, two, three once each", said)
	}

	if err := ask(&pb.WakeDone{Wake: wake, Attempt: 3, Outcome: "ok"}); err != nil {
		t.Fatal(err)
	}
	if err := ask(&pb.WakeDone{Wake: wake, Attempt: 3, Outcome: "error"}); codeOf(err) != "forbidden" {
		t.Fatalf("a second end: %v, want forbidden", err)
	}
	s.MachineGone(ctx, "m1")
	if got := stateOf(t, pool, wake); got != "done" {
		t.Fatalf("a wake that ended is %s, want done", got)
	}
}

// A wake left running for nobody, because writing how its turn ended failed, is queued again: its project runs one
// wake at a time and would never answer. A turn that is ending is not taken for one.
func TestAWakeRunningForNobodyIsQueuedAgain(t *testing.T) {
	ctx := context.Background()
	pool, h := outboxWorld(t)
	s := dbCoordinator(pool, h)
	for _, project := range []string{"p1", "p2"} {
		s.Wake(ctx, project, "chat.message", `{"text":"hello"}`)
	}
	lost, err := s.q.ClaimWakeOf(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	runs, err := s.q.ClaimWakeOf(ctx, "p2")
	if err != nil {
		t.Fatal(err)
	}
	s.handOut(runs, "m1")
	s.sweep(ctx)
	if got := stateOf(t, pool, lost.ID); got != "running" {
		t.Fatalf("after one look the wake is %s, want it left as it is", got)
	}
	s.sweep(ctx)
	if got := stateOf(t, pool, lost.ID); got != "queued" {
		t.Fatalf("a wake that runs for nobody is %s, want queued", got)
	}
	if got := stateOf(t, pool, runs.ID); got != "running" {
		t.Fatalf("a wake a computer runs is %s, want running", got)
	}
}
