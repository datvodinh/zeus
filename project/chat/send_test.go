package chat

import (
	"context"
	"testing"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestUserChatRefusesAMessageWithNoTextAndNoFile(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for _, text := range []string{"", "  ", "\n"} {
		id, err := s.UserChat(context.Background(), who.Identity{Name: "Ada"}, "p1", text, "")
		if codeOf(err) != "bad_request" || id != "" {
			t.Errorf("text %q: got %q, %v; want bad_request", text, id, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("an empty message reached the chat: %+v", h.emits)
	}
}

func TestUserChatRefusesAProjectThatDoesNotExist(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	cases := map[string][]*pb.ChatAttachment{"text": nil, "": {{Ref: &pb.ChatAttachment_Path{Path: "a.txt"}}}}
	for text, atts := range cases {
		id, err := s.UserChat(context.Background(), who.Identity{Name: "Ada"}, "nowhere", text, "", atts...)
		if codeOf(err) != "not_found" || id != "" {
			t.Errorf("text %q: got %q, %v; want not_found", text, id, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("a message for an unknown project reached a chat: %+v", h.emits)
	}
}
