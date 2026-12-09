package threads

import (
	"context"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestMessageRefusesWhatItCannotDeliver(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		m    Message
	}{
		{"empty text", Message{Thread: "th_1", Text: ""}},
		{"blank text", Message{Thread: "th_1", Text: " \n\t "}},
		{"a quote without a file", Message{Thread: "th_1", Text: "look", Quote: &pb.Quote{StartLine: 1, EndLine: 1}}},
		{"a quote without lines", Message{Thread: "th_1", Text: "look", Quote: &pb.Quote{Path: "a.go"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			id, err := newTestHub(host, nil).Message(context.Background(), c.m)
			if err == nil || id != "" {
				t.Fatalf("Message = %q, %v, want a refusal", id, err)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if n := host.emitCount(); n != 0 {
				t.Fatalf("a refused message emitted %d events", n)
			}
		})
	}
}
