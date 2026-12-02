package chat

import (
	"context"
	"encoding/json"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/threads"
)

// messageThread is the coordinator's message to one of its project's threads. The thread gets it as a note from
// the coordinator, and the chat keeps the coordinator's side: a relay line, "Sent to <thread>" (contract 19).
// A thread of another project is refused as unknown: a coordinator only ever writes inside its own project.
func (s *Coordinator) messageThread(ctx context.Context, project, thread, text string, steer bool) (string, error) {
	t, err := s.q.GetThread(ctx, thread)
	if err != nil || t.ProjectID != project {
		return "", wire.Errf("not_found", "no such thread")
	}
	id, err := s.Hub.Message(ctx, threads.Message{Thread: t.ID, Text: text, Trust: "coordinator", Name: "Coordinator", Steer: steer})
	if err != nil {
		return "", err
	}
	s.host.Emit(ctx, eventlog.ChatStream(project), &pb.StreamEvent{Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{
		Thread: t.ID, ThreadTitle: t.Title, Text: strings.TrimSpace(text),
	}}})
	b, err := json.Marshal(map[string]string{"message": id})
	return string(b), err
}
