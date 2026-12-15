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
		out, err := s.AgentTool(context.Background(), unitRun, unitThread, tool, "{}")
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
		out, err := s.AgentTool(context.Background(), unitRun, unitThread, "message_coordinator", args)
		if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), "text is empty") || out != "" {
			t.Errorf("args %q: got %q, %v; want the empty text refusal", args, out, err)
		}
	}
	if len(h.emits) != 0 {
		t.Fatalf("an empty message reached a stream: %+v", h.emits)
	}
}

func TestAgentToolKeepsAPostInTheChatShort(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	long := `{"text":"` + strings.Repeat("é", PostLimit+1) + `"}`
	out, err := s.AgentTool(context.Background(), unitRun, unitThread, "message_coordinator", long)
	if codeOf(err) != "bad_request" || !strings.Contains(err.Error(), "this one has 281") || out != "" {
		t.Fatalf("got %q, %v; want the length refusal naming 281 characters", out, err)
	}
	if len(h.emits) != 0 {
		t.Fatalf("a post over the limit reached a stream: %+v", h.emits)
	}
}

func TestAgentToolPostsAThreadsMessageInTheChatAndItsOwnStream(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	text := strings.Repeat("é", PostLimit)
	out, err := s.AgentTool(context.Background(), unitRun, unitThread, "message_coordinator", `{"text":"  `+text+`  "}`)
	if err != nil || out != `{"ok":true}` {
		t.Fatalf("got %q, %v", out, err)
	}
	if len(h.emits) != 2 {
		t.Fatalf("got %d events, want the chat post and the thread's relay line", len(h.emits))
	}
	post := h.emits[0].ev.GetChatMessage()
	if h.emits[0].stream != "chat:p1" || post.GetAuthor() != "thread" || post.GetText() != text || post.GetThread() != "t1" || post.GetThreadTitle() != "Fix login" {
		t.Errorf("chat post on %s: %v", h.emits[0].stream, post)
	}
	if h.emits[1].stream != "thread:t1" || h.emits[1].ev.GetRelay().GetText() != text {
		t.Errorf("relay line on %s: %v", h.emits[1].stream, h.emits[1].ev)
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
			out, err := unitCoordinator(h).AgentTool(context.Background(), unitRun, unitThread, "report_output", c.args)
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

// A thread's result is a pull request or a link: a file goes in a pull request, so the kind is refused (D16).
func TestAgentToolReportOutputRefusesFiles(t *testing.T) {
	t.Parallel()
	for _, args := range []string{
		`{"kind":"file","name":"Report","url":"project:reports/q3.md"}`,
		`{"kind":"file","name":"Report","url":"report.txt"}`,
		`{"kind":"screenshot","name":"Screen","url":"shot.png"}`,
		`{"name":"Report","url":"project:reports/q3.md"}`,
	} {
		h := &fakeHost{}
		_, err := unitCoordinator(h).AgentTool(context.Background(), unitRun, unitThread, "report_output", args)
		if err == nil || !strings.Contains(err.Error(), "open_pull_request") || len(h.emits) != 0 {
			t.Errorf("%s: err %v, %d events", args, err, len(h.emits))
		}
	}
}

func TestAgentToolReportOutputGivesEachOutputItsOwnID(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	for range 2 {
		if _, err := s.AgentTool(context.Background(), unitRun, unitThread, "report_output", `{"name":"a","url":"https://example.com"}`); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := h.emits[0].ev.Id, h.emits[1].ev.Id; a == b {
		t.Fatalf("two outputs share the id %s: the second would replace the first", a)
	}
}

func outputOf(e emitted) *pb.Output { return e.ev.GetOutputAdded().GetOutput() }

func TestAgentToolReportOutputKeepsTheNameAsGiven(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	name := strings.Repeat("n", 100000)
	if _, err := unitCoordinator(h).AgentTool(context.Background(), unitRun, unitThread, "report_output", `{"name":"`+name+`"}`); err != nil {
		t.Fatal(err)
	}
	if got := outputOf(h.emits[0]).Name; got != name {
		t.Fatalf("name is %d bytes, want %d", len(got), len(name))
	}
}
