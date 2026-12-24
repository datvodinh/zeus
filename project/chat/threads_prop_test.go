//go:build integration

package chat_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/project/chat"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: several of the coordinator's tools took a thread of another project.
// Property: whatever tool names a thread, one that is not the project's own is unknown, and nothing happens to it.
func TestACoordinatorKnowsOnlyItsOwnThreads(t *testing.T) {
	ctx := context.Background()
	w := offices(t)
	durably(t, w, "p1")
	w.Project(t, "p2", "Theirs")
	theirs := thread(t, w, "p2", "Theirs")
	o := opened(w, "m1", t.Fatalf)
	say(t, w, "Go")
	w.Side.Coordinator.Pass(ctx, 0)
	o.hearAll()
	o.say("Let me look.")
	o.post(100, true)
	words := len(w.Events(t, "chat:p1"))
	is := func() string {
		var row, talk string
		if err := w.Pool.QueryRow(ctx, `SELECT to_jsonb(t)::text, (SELECT count(*)::text FROM events WHERE stream LIKE '%' || t.id)
			FROM threads t WHERE id = $1`, theirs.Id).Scan(&row, &talk); err != nil {
			t.Fatal(err)
		}
		return row + talk
	}
	before, n := is(), 0
	rapid.Check(t, func(rt *rapid.T) {
		tool := rapid.SampledFrom(chat.ThreadTools).Draw(rt, "tool")
		id := rapid.SampledFrom([]string{theirs.Id, "th_nowhere", theirs.Id + " "}).Draw(rt, "thread")
		n++
		call := &pb.AgentToolCall{
			Run: o.run(), Call: fmt.Sprint("c", n), Line: uint64(o.stored), Tool: tool,
			ArgsJson: fmt.Sprintf(`{"thread": %q, "text": "hi", "message": "m1", "model": "x", "question": "Which?", "options": ["a", "b"]}`, id),
		}
		res, code := o.ask(call)
		if no := res.GetAgentToolResult().GetRefused(); code != "" || !strings.Contains(no, "no such thread") {
			rt.Fatalf("%s of %q: %v, %s, want no such thread", tool, id, res, code)
		}
		if now := is(); now != before {
			rt.Fatalf("%s changed the other project's thread: %s, was %s", tool, now, before)
		}
	})
	if now := len(w.Events(t, "chat:p1")); now != words {
		t.Errorf("%d new events in its own chat", now-words)
	}
}
