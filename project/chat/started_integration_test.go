//go:build integration

package chat

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// startedWorld is project p1 with a coordinator whose messages read the real log.
func startedWorld(t *testing.T) (*pgxpool.Pool, *eventlog.Log, *Coordinator) {
	t.Helper()
	pool, h := outboxWorld(t)
	q, log := store.New(pool), eventlog.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return pool, log, NewCoordinator(q, log, computers.NewOnline(), logger, Parts{Messages: NewMessages(q, log, nil, nil, h), Logins: &fakeLogins{}}, h)
}

// chatSays writes one message to p1's chat and returns its id.
func chatSays(t *testing.T, log *eventlog.Log, m *pb.ChatMessage) string {
	t.Helper()
	ev, err := log.Append(context.Background(), eventlog.ChatStream("p1"), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: m}})
	if err != nil {
		t.Fatal(err)
	}
	return ev.Id
}

// wakeFor queues the wake a chat message of the person raises, with the envelope the project side writes.
func wakeFor(t *testing.T, pool *pgxpool.Pool, id, kind, message string) {
	t.Helper()
	env := `{"kind":"` + kind + `","id":"` + message + `","from":"human","trust":"principal","name":"Ada","text":"x"}`
	if _, err := pool.Exec(context.Background(), `INSERT INTO wakes (id, project_id, kind, envelope) VALUES ($1, 'p1', $2, $3)`, id, kind, env); err != nil {
		t.Fatal(err)
	}
}

func TestAThreadTheCoordinatorStartsIsForTheMessageItsWakeAnswers(t *testing.T) {
	pool, log, s := startedWorld(t)
	ctx := context.Background()
	file := &pb.FileRef{Path: "uploads/shot.png", Size: 9, Mime: "image/png"}
	asked := chatSays(t, log, &pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "Fix the export button", Files: []*pb.FileRef{file}})
	wakeFor(t, pool, "wk_1", "chat.message", asked)

	from := s.startedFrom(ctx, "p1", "wk_1", nil)
	if len(from) != 1 {
		t.Fatalf("from = %v, want the one message the wake answers", from)
	}
	m := from[0]
	if m.Id != asked || m.Text != "Fix the export button" || m.AuthorName != "Ada" || m.TsMs == 0 {
		t.Fatalf("copied %v", m)
	}
	if len(m.Files) != 1 || m.Files[0].Path != file.Path || m.Files[0].Size != 9 || m.Files[0].Mime != "image/png" {
		t.Fatalf("files = %v, want the attachment", m.Files)
	}
}

func TestAThreadIsForTheMessagesTheCoordinatorNamesOldestFirstAndOnlyThePersonsOwn(t *testing.T) {
	pool, log, s := startedWorld(t)
	ctx := context.Background()
	first := chatSays(t, log, &pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "The export button does nothing"})
	reply := chatSays(t, log, &pb.ChatMessage{Author: "coordinator", AuthorName: "Coordinator", Text: "On which browser?"})
	second := chatSays(t, log, &pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "Safari"})
	gone := chatSays(t, log, &pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "never mind", Marks: &pb.MessageMarks{Deleted: true}})
	wakeFor(t, pool, "wk_1", "chat.message", second)

	from := s.startedFrom(ctx, "p1", "wk_1", []string{second, reply, first, gone, second, "ev_nothing"})
	if len(from) != 2 || from[0].Id != first || from[1].Id != second {
		t.Fatalf("from = %v, want the person's two messages, oldest first, each once", from)
	}
}

func TestAThreadStartedOutsideAChatTurnQuotesNobody(t *testing.T) {
	pool, log, s := startedWorld(t)
	ctx := context.Background()
	said := chatSays(t, log, &pb.ChatMessage{Author: "human", AuthorName: "Ada", Text: "hello"})
	wakeFor(t, pool, "wk_1", "thread.finished", said)

	if from := s.startedFrom(ctx, "p1", "wk_1", nil); len(from) != 0 {
		t.Fatalf("a wake no message raised gave %v", from)
	}
	if from := s.startedFrom(ctx, "p1", "wk_none", nil); len(from) != 0 {
		t.Fatalf("an unknown wake gave %v", from)
	}
}
