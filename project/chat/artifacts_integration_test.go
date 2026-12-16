//go:build integration

package chat

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"example.com/app/project/artifacts"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// The coordinator never makes an artifact: it shows one a thread published, as a card at its live version.
func TestPostMessageShowsAnArtifactAThreadPublishedAtItsLiveVersion(t *testing.T) {
	pool, h := outboxWorld(t)
	ctx := context.Background()
	q, log := store.New(pool), eventlog.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := NewCoordinator(q, log, computers.NewOnline(), logger, Parts{
		Messages: NewMessages(q, log, nil, nil, h), Artifacts: artifacts.New(pool, q, nil, nil, nil, logger), Logins: &fakeLogins{},
	}, h)
	if _, err := pool.Exec(ctx, `INSERT INTO artifacts (project_id, name, kind, title, version) VALUES ('p1', 'q4-plan', 'doc', 'Q4 plan', 2)`); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		n     int
		title string
	}{{1, "Q4 draft"}, {2, "Q4 plan"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO artifact_versions (project_id, name, version, kind, title, entry, files, size, actor)
			VALUES ('p1', 'q4-plan', $1, 'doc', $2, 'index.md', '[]', 10, 'thread')`, v.n, v.title); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := s.coordTool(ctx, call("post_message", `{"text":"The plan is up","artifacts":["q4-plan"]}`)); err != nil {
		t.Fatal(err)
	}
	var cm *pb.ChatMessage
	for _, e := range h.emits {
		if e.stream == eventlog.ChatStream("p1") && e.ev.GetChatMessage() != nil {
			cm = e.ev.GetChatMessage()
		}
	}
	if cm == nil || len(cm.Artifacts) != 1 {
		t.Fatalf("posted %v, want one artifact card", cm)
	}
	if a := cm.Artifacts[0]; a.Name != "q4-plan" || a.Version != 2 || a.Title != "Q4 plan" || a.Kind != "doc" {
		t.Fatalf("card = %v, want q4-plan v2 \"Q4 plan\" doc", a)
	}
}
