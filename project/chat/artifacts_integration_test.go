//go:build integration

package chat

import (
	"context"
	"io"
	"log/slog"
	"strings"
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

	if _, err := use(s, "post_message", `{"text":"The plan is up","artifacts":["q4-plan"]}`); err != nil {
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

func TestPostMessageFindsAnArtifactByItsTitleAndNamesWhatTheProjectHas(t *testing.T) {
	pool, h := outboxWorld(t)
	ctx := context.Background()
	q, log := store.New(pool), eventlog.New(pool)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := NewCoordinator(q, log, computers.NewOnline(), logger, Parts{
		Messages: NewMessages(q, log, nil, nil, h), Artifacts: artifacts.New(pool, q, nil, nil, nil, logger), Logins: &fakeLogins{},
	}, h)
	for _, a := range []struct{ name, title string }{{"q4-plan", "Q4 plan"}, {"board-a", "Release board"}, {"board-b", "Release board"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO artifacts (project_id, name, kind, title, version) VALUES ('p1', $1, 'doc', $2, 1)`, a.name, a.title); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO artifact_versions (project_id, name, version, kind, title, entry, files, size, actor)
			VALUES ('p1', $1, 1, 'doc', $2, 'index.md', '[]', 10, 'thread')`, a.name, a.title); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := pool.Exec(ctx, `INSERT INTO coordinator_agents (project_id, agent, wake) VALUES ('p1', 'co_1', 'wk_1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := use(s, "post_message", `{"text":"The plan is up","thread_refs":["t_1"],"artifacts":[" q4 PLAN "]}`); err != nil {
		t.Fatal(err)
	}
	var cm *pb.ChatMessage
	for _, e := range h.emits {
		if e.stream == eventlog.ChatStream("p1") && e.ev.GetChatMessage() != nil {
			cm = e.ev.GetChatMessage()
		}
	}
	if cm == nil || len(cm.Artifacts) != 1 || cm.Artifacts[0].Name != "q4-plan" {
		t.Fatalf("posted %v, want the q4-plan card", cm)
	}
	if r, err := q.GetCoordinatorAgent(ctx, "p1"); err != nil || r.Reply != 1 {
		t.Fatalf("a post that shows an artifact and names its thread is not the wake's reply: %v", err)
	}

	posted := len(h.emits)
	for _, name := range []string{"Release board", "q5-plan"} {
		_, err := use(s, "post_message", `{"text":"Here","artifacts":["`+name+`"]}`)
		if codeOf(err) != "not_found" {
			t.Fatalf("%s: %v, want not_found", name, err)
		}
		for _, has := range []string{name, "q4-plan (Q4 plan)", "board-a (Release board)", "board-b (Release board)"} {
			if !strings.Contains(err.Error(), has) {
				t.Fatalf("%s: the refusal %q does not name %s", name, err, has)
			}
		}
	}
	if len(h.emits) != posted {
		t.Fatal("a refused post reached the chat")
	}
}
