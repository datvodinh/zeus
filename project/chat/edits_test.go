package chat

import (
	"context"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestEditRefusesAnEmptyText(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h).Messages
	for _, text := range []string{"", "   ", "\n\t"} {
		err := s.Edit(context.Background(), "Ada", &pb.MessageEdit{Stream: "chat:p1", Message: "m1", Text: text})
		if codeOf(err) != "bad_request" {
			t.Errorf("text %q: got %v, want bad_request", text, err)
		}
	}
	if len(h.emits)+len(h.wakes) != 0 {
		t.Fatal("a refused edit reached the chat or the coordinator")
	}
}

func TestEditDeleteAndForwardRefuseAStreamThatDoesNotExist(t *testing.T) {
	t.Parallel()
	for stream, code := range map[string]string{"chat:nowhere": "not_found", "thread:nowhere": "not_found", "inbox": "bad_request", "": "bad_request"} {
		h := &fakeHost{}
		s := unitCoordinator(h).Messages
		ctx := context.Background()
		if err := s.Edit(ctx, "Ada", &pb.MessageEdit{Stream: stream, Message: "m1", Text: "new"}); codeOf(err) != code {
			t.Errorf("edit on %q: got %v, want %s", stream, err, code)
		}
		if err := s.Delete(ctx, "Ada", &pb.MessageDelete{Stream: stream, Message: "m1"}); codeOf(err) != code {
			t.Errorf("delete on %q: got %v, want %s", stream, err, code)
		}
		id, err := s.Forward(ctx, "Ada", &pb.MessageForward{Stream: stream, Message: "m1", Thread: "t1"})
		if codeOf(err) != code || id != "" {
			t.Errorf("forward on %q: got %q, %v, want %s", stream, id, err, code)
		}
		if len(h.emits)+len(h.wakes) != 0 {
			t.Errorf("%q: a refused change reached the chat or the coordinator", stream)
		}
	}
}
