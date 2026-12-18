package chat

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// liveEvent draws one piece of a host's live output. Kind 3 is a post_message tool event.
func liveEvent(t *rapid.T, i int) *pb.StreamEvent {
	ev := &pb.StreamEvent{Id: "e" + string(rune('a'+i%26)) + string(rune('a'+i/26%26)), TsMs: int64(i)}
	switch rapid.IntRange(0, 3).Draw(t, "kind") {
	case 0:
		ev.Body = &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: rapid.String().Draw(t, "thought")}}
	case 1:
		ev.Body = &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{
			Text:   rapid.OneOf(rapid.String(), rapid.SampledFrom([]string{"", " ", "\n\t"})).Draw(t, "text"),
			Append: rapid.Bool().Draw(t, "append"),
		}}
	case 2:
		ev.Body = &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{
			Native: rapid.SampledFrom([]string{"Read", "mcp__coordinator__start_thread", "files_read"}).Draw(t, "tool"),
		}}}
	default:
		ev.Body = &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{
			Native: rapid.SampledFrom([]string{"post_message", "mcp__coordinator__post_message"}).Draw(t, "post"),
		}}}
	}
	return ev
}

func isPost(ev *pb.StreamEvent) bool {
	return strings.HasSuffix(ev.GetToolCall().GetTool().GetNative(), "post_message")
}

// Bug: the coordinator answered twice. It posted its reply with post_message, then narrated what it had done as
// plain text, and the broker streamed that into the chat as a second message (PR 23, 09a1f9f).
// Property: for any live output, once the wake has replied through post_message no later text reaches the chat,
// every text before the call does, a post_message call never shows as a tool call, and everything else passes
// through once, in order.
func TestLiveChatNothingAfterTheReply(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 30).Draw(t, "n")
		var in []*pb.StreamEvent
		for i := range n {
			in = append(in, liveEvent(t, i))
		}
		replied := rapid.Bool().Draw(t, "replied through post_message")
		var reply *wakeReply
		if replied {
			reply = &wakeReply{}
		}
		out := liveChat("w1", in, func() *wakeReply { return reply })

		var want []string
		cut := false
		for _, ev := range in {
			id := "co:w1:" + ev.Id
			switch {
			case isPost(ev):
				cut = cut || replied
			case ev.GetThought() != nil, ev.GetToolCall() != nil:
				want = append(want, id)
			case ev.GetAgentMessage() != nil:
				m := ev.GetAgentMessage()
				if !cut && (m.Append || strings.TrimSpace(m.Text) != "") {
					want = append(want, id)
				}
			}
		}
		var got []string
		for _, ev := range out {
			got = append(got, ev.Id)
			if ev.Turn != "w1" {
				t.Fatalf("event %s is not on the wake's turn", ev.Id)
			}
			if isPost(ev) {
				t.Fatalf("post_message shows as a tool call: %s", ev.Id)
			}
			if ev.GetAgentMessage() != nil {
				t.Fatalf("raw agent text in the chat: %s", ev.Id)
			}
			if m := ev.GetChatMessage(); m != nil && m.Author != "coordinator" {
				t.Fatalf("text from %q", m.Author)
			}
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("chat got\n%v\nwant\n%v", got, want)
		}
	})
}

// Bug: the same double reply; the live output reaches the broker in batches of any size (PR 23, and PR 101 where
// batch timing put the reply out of order).
// Property: however the live output is cut into batches, the chat gets the same events.
func TestLiveChatBatchingDoesNotMatter(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 30).Draw(t, "n")
		var in []*pb.StreamEvent
		for i := range n {
			in = append(in, liveEvent(t, i))
		}
		whole := liveChat("w1", in, func() *wakeReply { return nil })
		one := &wakeReply{}
		wholeReplied := liveChat("w1", in, func() *wakeReply { return one })

		var parts, partsReplied []*pb.StreamEvent
		two := &wakeReply{}
		for i := 0; i < len(in); {
			k := rapid.IntRange(1, len(in)-i).Draw(t, "batch")
			parts = append(parts, liveChat("w1", in[i:i+k], func() *wakeReply { return nil })...)
			partsReplied = append(partsReplied, liveChat("w1", in[i:i+k], func() *wakeReply { return two })...)
			i += k
		}
		same(t, whole, parts)
		same(t, wholeReplied, partsReplied)
	})
}

func same(t *rapid.T, a, b []*pb.StreamEvent) {
	if len(a) != len(b) {
		t.Fatalf("%d events in one batch, %d in parts", len(a), len(b))
	}
	for i := range a {
		if !proto.Equal(a[i], b[i]) {
			t.Fatalf("event %d differs: %v and %v", i, a[i], b[i])
		}
	}
}

// Bug: the coordinator answered twice whenever it showed an artifact: the card's post named its thread in
// thread_refs, which alone made the post a note, so the text after it reached the chat as a second message.
// Property: a post is the wake's reply unless all it does is point at threads.
func TestAPostThatHandsSomethingOverIsTheReply(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		points := rapid.Bool().Draw(t, "thread_refs")
		files := rapid.IntRange(0, 3).Draw(t, "files")
		cards := rapid.IntRange(0, 3).Draw(t, "artifacts")
		noteOnly := points && files == 0 && cards == 0
		if got := postIsReply(points, files+cards); got == noteOnly {
			t.Fatalf("thread_refs %v, %d files, %d artifacts: reply = %v", points, files, cards, got)
		}
	})
}
