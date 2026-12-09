//go:build integration

package chat_test

import (
	"context"
	"errors"
	"testing"

	"example.com/app/project/side/sidetest"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

var ada = who.Identity{UserID: "u1", Name: "Ada"}

func codeOf(err error) string {
	if e, ok := errors.AsType[*wire.Error](err); ok {
		return e.Code
	}
	return ""
}

type wakeRow struct {
	ID, Kind, Envelope, State string
	Attempts                  int32
}

// wakesOf are a project's wakes, the oldest first.
func wakesOf(t *testing.T, w *sidetest.World, project string) []wakeRow {
	t.Helper()
	rows, err := w.Pool.Query(context.Background(), `SELECT id, kind, envelope, state, attempts FROM wakes WHERE project_id = $1 ORDER BY created_at, id`, project)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []wakeRow
	for rows.Next() {
		var r wakeRow
		if err := rows.Scan(&r.ID, &r.Kind, &r.Envelope, &r.State, &r.Attempts); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// message is a message as it stands now in its stream, or nil.
func message(t *testing.T, w *sidetest.World, id string) *pb.StreamEvent {
	t.Helper()
	const stream = "chat:p1"
	for _, ev := range eventlog.Fold(w.Events(t, stream)) {
		if ev.Id == id {
			return ev
		}
	}
	return nil
}

// versions counts how many times an event id was written to a stream.
func versions(t *testing.T, w *sidetest.World, id string) int {
	t.Helper()
	const stream = "chat:p1"
	n := 0
	for _, ev := range w.Events(t, stream) {
		if ev.Id == id {
			n++
		}
	}
	return n
}

// say posts a person's message in the project chat and returns its id.
func say(t *testing.T, w *sidetest.World, text string) string {
	t.Helper()
	const project = "p1"
	id, err := w.Side.Coordinator.UserChat(context.Background(), ada, project, text, "")
	if err != nil {
		t.Fatalf("chat %q: %v", text, err)
	}
	return id
}

// thread starts a thread in a project; with no computer connected it waits, paused.
func thread(t *testing.T, w *sidetest.World, project, title string) *pb.Thread {
	t.Helper()
	th, err := w.Side.Hub.Start(context.Background(), threads.StartArgs{Project: project, Title: title, Goal: "Do " + title})
	if err != nil {
		t.Fatalf("start thread: %v", err)
	}
	return th
}

// coordinatorSays posts a message in the project chat as the coordinator and returns its id.
func coordinatorSays(t *testing.T, w *sidetest.World, project, text string) string {
	t.Helper()
	ev := w.Side.Emit(context.Background(), eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
		Author: "coordinator", AuthorName: "Coordinator", Text: text,
	}}})
	if ev.Id == "" {
		t.Fatal("the coordinator's message got no id")
	}
	return ev.Id
}
