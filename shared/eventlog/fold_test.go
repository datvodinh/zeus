package eventlog

import (
	"testing"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

func chat(id, text string, appendText bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: text, Append: appendText}}}
}

func agent(text string, appendText bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: "a", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text, Append: appendText}}}
}

func thought(id, text string, appendText bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: text, Append: appendText}}}
}

func tool(id string, tc *pb.ToolCall) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: tc}}
}

func at(ev *pb.StreamEvent, seq uint64, ts int64) *pb.StreamEvent {
	ev.Seq, ev.TsMs = seq, ts
	return ev
}

func TestFoldAddsStreamedTextToTheMessageWithItsId(t *testing.T) {
	t.Parallel()
	in := []*pb.StreamEvent{
		at(agent("Hel", false), 1, 100),
		at(chat("c", "one", false), 2, 200),
		at(agent("lo", true), 3, 300),
		at(chat("c", " two", true), 4, 400),
		at(agent("!", true), 5, 500),
	}
	out := Fold(in)
	if len(out) != 2 {
		t.Fatalf("%d items, want 2", len(out))
	}
	if out[0].GetAgentMessage().GetText() != "Hello!" || out[0].TsMs != 100 || out[0].Id != "a" {
		t.Fatalf("first item = %v", out[0])
	}
	if out[1].GetChatMessage().GetText() != "one two" || out[1].TsMs != 200 {
		t.Fatalf("second item = %v", out[1])
	}
	if in[0].GetAgentMessage().GetText() != "Hel" {
		t.Fatal("Fold changed the events it was given")
	}
}

func TestFoldKeepsWhatAToolCallSaidBefore(t *testing.T) {
	t.Parallel()
	out := Fold([]*pb.StreamEvent{
		at(tool("k", &pb.ToolCall{Status: "running", Tool: &pb.ToolInfo{Title: "ls", InputJson: "{}"}}), 1, 100),
		at(tool("k", &pb.ToolCall{Status: "completed", Output: "file"}), 2, 200),
	})
	if len(out) != 1 {
		t.Fatalf("%d items, want 1", len(out))
	}
	if k := out[0].GetToolCall(); k.Status != "completed" || k.Output != "file" || k.Tool.GetTitle() != "ls" || k.Tool.GetInputJson() != "{}" {
		t.Fatalf("the tool call folds to %v", k)
	}
}

func TestDeleted(t *testing.T) {
	t.Parallel()
	gone := &pb.MessageMarks{Deleted: true}
	cases := []struct {
		name string
		ev   *pb.StreamEvent
		want bool
	}{
		{"a deleted chat message", &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Marks: gone}}}, true},
		{"a deleted user message", &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Marks: gone}}}, true},
		{"a deleted agent message", &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Marks: gone}}}, true},
		{"a message with other marks", &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Marks: &pb.MessageMarks{EditedMs: 5}}}}, false},
		{"a message with no marks", chat("c", "x", false), false},
		{"a tool call", tool("t", &pb.ToolCall{}), false},
		{"no body", &pb.StreamEvent{}, false},
	}
	for _, tc := range cases {
		if got := Deleted(tc.ev); got != tc.want {
			t.Errorf("%s: Deleted = %v", tc.name, got)
		}
	}
}

// applyAll folds events the way an app does, with merge, and returns the items by id.
func applyAll(evs []*pb.StreamEvent) map[string]*pb.StreamEvent {
	items := map[string]*pb.StreamEvent{}
	for _, ev := range evs {
		if old := items[ev.Id]; old != nil {
			merge(old, ev)
			continue
		}
		items[ev.Id] = proto.Clone(ev).(*pb.StreamEvent)
	}
	return items
}

func clones(evs []*pb.StreamEvent) []*pb.StreamEvent {
	out := make([]*pb.StreamEvent, len(evs))
	for i, ev := range evs {
		out[i] = proto.Clone(ev).(*pb.StreamEvent)
	}
	return out
}

func TestJoinRunsFoldsToTheSameItemsInFewerEvents(t *testing.T) {
	t.Parallel()
	in := []*pb.StreamEvent{
		at(agent("A", false), 1, 10),
		at(agent("b", true), 2, 20),
		at(thought("t", "", false), 3, 30),
		at(agent("c", true), 4, 40),
		at(thought("t", "th", true), 5, 50),
		at(thought("t", "ink", true), 6, 60),
		at(tool("k", &pb.ToolCall{Status: "pending", Tool: &pb.ToolInfo{Title: "ls", Category: "shell"}}), 7, 70),
		at(tool("k", &pb.ToolCall{Status: "running"}), 8, 80),
		at(tool("k", &pb.ToolCall{Output: "file", Tool: &pb.ToolInfo{InputJson: "{}"}}), 9, 90),
		at(tool("k", &pb.ToolCall{Status: "done", ExitCode: 2}), 10, 100),
		at(agent("d", true), 11, 110),
		at(chat("c", "x", false), 12, 120),
		at(chat("c", "y", true), 13, 130),
		at(chat("c", "z", true), 14, 140),
	}
	want := applyAll(in)
	out := joinRuns(clones(in))
	if len(out) != 8 {
		t.Fatalf("%d events left, want 8 (a first event and one joined update per id)", len(out))
	}
	var last uint64
	for _, ev := range out {
		if ev.Seq <= last {
			t.Fatalf("seq %d comes after %d", ev.Seq, last)
		}
		last = ev.Seq
	}
	if last != 14 {
		t.Fatalf("the window ends at %d, want its last event 14", last)
	}
	got := applyAll(out)
	for id, w := range want {
		if !proto.Equal(got[id].GetAgentMessage(), w.GetAgentMessage()) || !proto.Equal(got[id].GetToolCall(), w.GetToolCall()) ||
			!proto.Equal(got[id].GetThought(), w.GetThought()) || !proto.Equal(got[id].GetChatMessage(), w.GetChatMessage()) {
			t.Errorf("item %s folds to %v, want %v", id, got[id], w)
		}
	}
	if k := got["k"].GetToolCall(); k.Status != "done" || k.ExitCode != 2 || k.Output != "file" || k.Tool.Title != "ls" || k.Tool.Category != "shell" || k.Tool.InputJson != "{}" {
		t.Fatalf("the tool call folds to %v", k)
	}
}
