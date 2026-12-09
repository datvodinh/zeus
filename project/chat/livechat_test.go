package chat

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func text(id, s string, appendTo bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, TsMs: 5, Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: s, Append: appendTo}}}
}

func tool(id, native string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Native: native}}}}
}

func TestLiveChatShowsTextAsTheCoordinatorsMessageUnderTheWakesID(t *testing.T) {
	t.Parallel()
	out := liveChat("wk_1", []*pb.StreamEvent{text("a", "Hello", false), text("a", " there", true)}, func() *wakeReply { return nil })
	if len(out) != 2 {
		t.Fatalf("got %d events, want 2", len(out))
	}
	for i, want := range []struct {
		text     string
		appendTo bool
	}{{"Hello", false}, {" there", true}} {
		ev := out[i]
		m := ev.GetChatMessage()
		if ev.Id != "co:wk_1:a" || ev.Turn != "wk_1" || ev.TsMs != 5 {
			t.Errorf("event %d: id %q turn %q ts %d", i, ev.Id, ev.Turn, ev.TsMs)
		}
		if m.GetAuthor() != "coordinator" || m.GetAuthorName() != "Coordinator" || m.GetText() != want.text || m.GetAppend() != want.appendTo {
			t.Errorf("event %d: %v", i, m)
		}
	}
}

func TestLiveChatLeavesOutBlankTextUnlessItContinuesAMessage(t *testing.T) {
	t.Parallel()
	out := liveChat("wk_1", []*pb.StreamEvent{text("a", " \n", false), text("b", "x", false), text("b", "\n", true)}, func() *wakeReply { return nil })
	if len(out) != 2 || out[0].Id != "co:wk_1:b" || out[1].GetChatMessage().GetText() != "\n" {
		t.Fatalf("got %v, want the message and its blank continuation", out)
	}
}

func TestLiveChatCutsTextAfterThePostMessageCallNotBeforeIt(t *testing.T) {
	t.Parallel()
	reply := &wakeReply{}
	in := []*pb.StreamEvent{
		text("a", "before", false), tool("b", "mcp__coordinator__post_message"), text("c", "after", false), tool("d", "Read"),
		{Id: "e", Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "hm"}}},
	}
	out := liveChat("wk_1", in, func() *wakeReply { return reply })
	var ids []string
	for _, ev := range out {
		ids = append(ids, ev.Id)
	}
	want := []string{"co:wk_1:a", "co:wk_1:d", "co:wk_1:e"}
	if len(ids) != len(want) || ids[0] != want[0] || ids[1] != want[1] || ids[2] != want[2] {
		t.Fatalf("got %v, want %v", ids, want)
	}
	if !reply.cut {
		t.Fatal("the reply was not marked as cut once its call passed")
	}
	if later := liveChat("wk_1", []*pb.StreamEvent{text("f", "narration", false)}, func() *wakeReply { return reply }); len(later) != 0 {
		t.Fatalf("text in a later batch still showed: %v", later)
	}
}

func TestLiveChatKeepsTextAfterAPostThatWasNotTheReply(t *testing.T) {
	t.Parallel()
	in := []*pb.StreamEvent{tool("a", "post_message"), text("b", "still talking", false)}
	out := liveChat("wk_1", in, func() *wakeReply { return nil })
	if len(out) != 1 || out[0].GetChatMessage().GetText() != "still talking" {
		t.Fatalf("got %v, want the text and no tool call", out)
	}
}

func TestLiveChatDropsEventsItDoesNotShowAndSurvivesEmptyOnes(t *testing.T) {
	t.Parallel()
	in := []*pb.StreamEvent{
		{Id: "a"},
		{Id: "b", Body: &pb.StreamEvent_Relay{Relay: &pb.Relay{Text: "x"}}},
		{Id: "c", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{}}},
		{Id: "d", Body: &pb.StreamEvent_ToolCall{}},
	}
	out := liveChat("wk_1", in, func() *wakeReply { return nil })
	if len(out) != 2 || out[0].Id != "co:wk_1:c" || out[1].Id != "co:wk_1:d" {
		t.Fatalf("got %v, want only the two tool calls", out)
	}
	if out := liveChat("wk_1", nil, func() *wakeReply { return nil }); out != nil {
		t.Fatalf("no events in, got %v", out)
	}
}
