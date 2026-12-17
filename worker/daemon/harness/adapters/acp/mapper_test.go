package acp

import (
	"encoding/json"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// sink collects what a mapper puts out.
type sink struct {
	mu  sync.Mutex
	evs []*pb.StreamEvent
}

func (s *sink) out(it harness.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evs = append(s.evs, it.Event)
}

func (s *sink) events() []*pb.StreamEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*pb.StreamEvent{}, s.evs...)
}

func newTestMapper(t *testing.T) (*mapper, *sink) {
	t.Helper()
	s := &sink{}
	m := newMapper(s.out, "fake")
	t.Cleanup(m.end)
	return m, s
}

func chunkUpdate(kind, text string) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"sessionUpdate": kind, "content": map[string]any{"type": "text", "text": text}})
	return b
}

// spoken joins the pieces of each message or thought by event id, in the order the ids first appeared. The mapper
// flushes on a timer, so one message may arrive in one piece or several.
func spoken(t *testing.T, evs []*pb.StreamEvent) (ids []string, text map[string]string) {
	t.Helper()
	text = map[string]string{}
	for _, ev := range evs {
		var piece string
		var appended bool
		switch {
		case ev.GetAgentMessage() != nil:
			piece, appended = ev.GetAgentMessage().GetText(), ev.GetAgentMessage().GetAppend()
		case ev.GetThought() != nil:
			piece, appended = ev.GetThought().GetText(), ev.GetThought().GetAppend()
		default:
			continue
		}
		_, seen := text[ev.GetId()]
		if seen != appended {
			t.Errorf("%s: piece %q has append=%v but seen-before=%v", ev.GetId(), piece, appended, seen)
		}
		if !seen {
			ids = append(ids, ev.GetId())
		}
		text[ev.GetId()] += piece
	}
	return ids, text
}

func TestUpdatesTheMapperCannotReadPutNothingOut(t *testing.T) {
	t.Parallel()
	m, s := newTestMapper(t)
	for _, raw := range []string{
		``, `null`, `42`, `"text"`, `[1,2]`, `{`, `{"sessionUpdate":`, `{"sessionUpdate":7}`, `{}`,
		`{"sessionUpdate":"unknown_kind","content":{"type":"text","text":"x"}}`,
		`{"sessionUpdate":"agent_message_chunk"}`, `{"sessionUpdate":"agent_message_chunk","content":null}`,
		`{"sessionUpdate":"agent_message_chunk","content":"bare"}`, `{"sessionUpdate":"agent_message_chunk","content":{"type":"image","data":"AA"}}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":7}}`, `{"sessionUpdate":"agent_thought_chunk","content":[]}`,
		`{"sessionUpdate":"plan","entries":"none"}`, `{"sessionUpdate":"plan","entries":[1]}`,
		`{"sessionUpdate":"tool_call"}`, `{"sessionUpdate":"tool_call","toolCallId":""}`, `{"sessionUpdate":"tool_call","toolCallId":9}`,
		`{"sessionUpdate":"tool_call","toolCallId":"c","content":"text"}`, `{"sessionUpdate":"tool_call_update","toolCallId":"c","locations":{}}`,
		`{"sessionUpdate":"current_mode_update","currentModeId":"x"}`,
	} {
		m.update(json.RawMessage(raw))
	}
	m.end()
	if evs := s.events(); len(evs) != 0 {
		t.Errorf("unreadable updates put out %d events: %v", len(evs), evs)
	}
}

func TestEndFlushesWhatIsPendingAndMayBeCalledTwice(t *testing.T) {
	t.Parallel()
	s := &sink{}
	m := newMapper(s.out, "fake")
	m.update(chunkUpdate("agent_message_chunk", "last words"))
	m.end()
	m.end()
	_, text := spoken(t, s.events())
	if len(text) != 1 || text["m:0:0"] != "last words" {
		t.Errorf("spoken = %v", text)
	}
}

func TestDiffMarksRemovedAndAddedLines(t *testing.T) {
	t.Parallel()
	cases := []struct{ old, nu, want string }{
		{"", "", ""},
		{"", "a\nb\n", "+a\n+b\n"},
		{"a\nb", "", "-a\n-b\n"},
		{"a\n", "b\n", "-a\n+b\n"},
		{"x\n\ny", "x", "-x\n-\n-y\n+x\n"},
	}
	for _, c := range cases {
		if got := diff(c.old, c.nu); got != c.want {
			t.Errorf("diff(%q, %q) = %q, want %q", c.old, c.nu, got, c.want)
		}
	}
}

func TestTruncateCutsOnlyTextOverTheLimit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s    string
		n    int
		want string
	}{
		{"", 3, ""}, {"abc", 3, "abc"}, {"abcd", 3, "abc…"}, {"abcdef", 0, "…"},
	}
	for _, c := range cases {
		if got := truncate(c.s, c.n); got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
	}
}
