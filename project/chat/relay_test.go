package chat

import (
	"context"
	"testing"
)

func TestMessageThreadRefusesAThreadThatDoesNotExist(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	out, err := unitCoordinator(h).messageThread(context.Background(), "p1", "nowhere", "hello", false)
	if codeOf(err) != "not_found" || out != "" {
		t.Fatalf("got %q, %v; want not_found", out, err)
	}
	if len(h.emits) != 0 {
		t.Fatalf("a relay line was written for a message that went nowhere: %+v", h.emits)
	}
}
