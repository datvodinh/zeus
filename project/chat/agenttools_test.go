package chat

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

var (
	unitRun    = store.Run{ID: "run_1", ThreadID: "t1"}
	unitThread = store.Thread{ID: "t1", ProjectID: "p1", Title: "Fix login"}
)

func TestAgentToolRefusesAnUnknownTool(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for _, tool := range []string{"", "nonsense", "post_message", "session_send"} {
		out, err := s.AgentTool(context.Background(), unitRun, unitThread, &pb.AgentToolCall{Tool: tool, ArgsJson: "{}"})
		if codeOf(err) != "not_found" || out != "" {
			t.Errorf("tool %q: got %q, %v; want not_found", tool, out, err)
		}
	}
}

func TestAgentToolTakesArgumentsItCannotReadAsMissing(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for _, args := range []string{"", "{", `{"text":`, "not json", `{"text":7}`, `{"text":"   "}`, "[1,2]", "\x00"} {
		out, err := s.AgentTool(context.Background(), unitRun, unitThread, &pb.AgentToolCall{Tool: "message_coordinator", ArgsJson: args})
		if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), "text is empty") || out != "" {
			t.Errorf("args %q: got %q, %v; want the empty text refusal", args, out, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("an empty message reached a stream: %+v", h.emits)
	}
}

func TestAgentToolReportOutput(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, args, kind, url string
	}{
		{"a link by default", `{"name":"PR","url":"https://example.com/pr/1"}`, "link", "https://example.com/pr/1"},
		{"a pull request", `{"kind":"pr","name":"#1","url":"https://example.com/acme/web/pull/1"}`, "pr", "https://example.com/acme/web/pull/1"},
		{"nothing given", `{}`, "link", ""},
		{"not JSON", `{"kind":`, "link", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := &fakeHost{}
			out, err := unitCoordinator(h).AgentTool(context.Background(), unitRun, unitThread, &pb.AgentToolCall{Tool: "report_output", ArgsJson: c.args})
			if err != nil || out != `{"ok":true}` {
				t.Fatalf("got %q, %v", out, err)
			}
			if len(h.emits) != 1 || h.emits[0].stream != "thread:t1" {
				t.Fatalf("got %+v, want one event on the thread", h.emits)
			}
			ev := h.emits[0].ev
			o := ev.GetOutputAdded().GetOutput()
			if o == nil || o.Id == "" || ev.Id != "out:"+o.Id {
				t.Fatalf("event %q does not carry its output's id: %v", ev.Id, o)
			}
			if o.Kind != c.kind || o.Url != c.url || o.GetFile() != nil {
				t.Errorf("got kind %q url %q file %v", o.Kind, o.Url, o.GetFile())
			}
		})
	}
}

func outputOf(e emitted) *pb.Output { return e.ev.GetOutputAdded().GetOutput() }
