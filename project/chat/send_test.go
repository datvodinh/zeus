package chat

import (
	"context"
	"testing"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestSendRefusesAMessageWithNoTextAndNoFile(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for _, text := range []string{"", "  ", "\n"} {
		id, err := s.Send(context.Background(), who.Identity{Name: "Ada"}, &pb.ChatSend{Project: "p1", Text: text})
		if codeOf(err) != "bad_request" || id != "" {
			t.Errorf("text %q: got %q, %v; want bad_request", text, id, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("an empty message reached the chat: %+v", h.emits)
	}
}
