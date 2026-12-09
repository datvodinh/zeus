package eventlog

import (
	"testing"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

func chat(id, text string, appendText bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: text, Append: appendText}}}
}

func agent(id, text string, appendText bool) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text, Append: appendText}}}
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
		at(agent("a", "Hel", false), 1, 100),
		at(chat("c", "one", false), 2, 200),
		at(agent("a", "lo", true), 3, 300),
		at(chat("c", " two", true), 4, 400),
		at(agent("a", "!", true), 5, 500),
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

func TestFoldReplacesAMessageSentAgainAndKeepsItsPlaceAndTime(t *testing.T) {
	t.Parallel()
	edited := at(chat("c", "edited", false), 3, 900)
	edited.GetChatMessage().Marks = &pb.MessageMarks{EditedMs: 900}
	out := Fold([]*pb.StreamEvent{
		at(chat("c", "first", false), 1, 100),
		at(chat("d", "other", false), 2, 200),
		edited,
	})
	if len(out) != 2 || out[0].Id != "c" || out[1].Id != "d" {
		t.Fatalf("order = %v", out)
	}
	if out[0].GetChatMessage().GetText() != "edited" || out[0].GetChatMessage().GetMarks().GetEditedMs() != 900 {
		t.Fatalf("the message was not replaced: %v", out[0])
	}
	if out[0].TsMs != 100 || out[0].Seq != 3 {
		t.Fatalf("ts %d seq %d, want the first event's time and the replacing event's seq", out[0].TsMs, out[0].Seq)
	}
}

func TestFoldReplacesWhenTheBodyKindChangesOrAnAppendHasNothingToAddTo(t *testing.T) {
	t.Parallel()
	out := Fold([]*pb.StreamEvent{
		agent("x", "text", false),
		chat("x", "now a chat message", true),
		tool("y", &pb.ToolCall{Status: "running"}),
		tool("y", &pb.ToolCall{Status: "done"}),
	})
	if len(out) != 2 || out[0].GetChatMessage().GetText() != "now a chat message" || out[0].GetAgentMessage() != nil {
		t.Fatalf("x = %v", out[0])
	}
	if out[1].GetToolCall().GetStatus() != "done" {
		t.Fatalf("y = %v", out[1])
	}
}

func TestFoldKeepsEventsWithNoIdApart(t *testing.T) {
	t.Parallel()
	out := Fold([]*pb.StreamEvent{chat("", "a", false), chat("", "b", true), chat("", "c", false)})
	if len(out) != 3 || out[1].GetChatMessage().GetText() != "b" {
		t.Fatalf("events with no id were merged: %v", out)
	}
	if got := Fold(nil); len(got) != 0 {
		t.Fatalf("Fold(nil) = %v", got)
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
		at(agent("a", "A", false), 1, 10),
		at(agent("a", "b", true), 2, 20),
		at(thought("t", "", false), 3, 30),
		at(agent("a", "c", true), 4, 40),
		at(thought("t", "th", true), 5, 50),
		at(thought("t", "ink", true), 6, 60),
		at(tool("k", &pb.ToolCall{Status: "pending", Tool: &pb.ToolInfo{Title: "ls", Category: "shell"}}), 7, 70),
		at(tool("k", &pb.ToolCall{Status: "running"}), 8, 80),
		at(tool("k", &pb.ToolCall{Output: "file", Tool: &pb.ToolInfo{InputJson: "{}"}}), 9, 90),
		at(tool("k", &pb.ToolCall{Status: "done", ExitCode: 2}), 10, 100),
		at(agent("a", "d", true), 11, 110),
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

func TestJoinRunsNeverJoinsAnIdsFirstEventOrAWholeReplace(t *testing.T) {
	t.Parallel()
	in := []*pb.StreamEvent{
		at(agent("a", "first", true), 1, 10),
		at(agent("a", " more", true), 2, 20),
		at(agent("a", "replaced", false), 3, 30),
		at(agent("a", " tail", true), 4, 40),
		at(chat("a", "another kind", true), 5, 50),
	}
	out := joinRuns(clones(in))
	if len(out) != 5 {
		t.Fatalf("%d events left, want all 5", len(out))
	}
	for i, ev := range out {
		if !proto.Equal(ev, in[i]) {
			t.Errorf("event %d changed: %v", i, ev)
		}
	}
	if got := joinRuns(nil); len(got) != 0 {
		t.Fatalf("joinRuns(nil) = %v", got)
	}
}

func TestAJoinedUpdateKeepsTheTurnKindAndTimeOfTheRunsFirstEvent(t *testing.T) {
	t.Parallel()
	first := at(agent("a", "A", false), 1, 10)
	b := at(agent("a", "b", true), 2, 20)
	b.Turn, b.Kind = "turn1", "agent_message"
	c := at(agent("a", "c", true), 3, 30)
	out := joinRuns([]*pb.StreamEvent{first, b, c})
	if len(out) != 2 {
		t.Fatalf("%d events", len(out))
	}
	j := out[1]
	if j.Seq != 3 || j.TsMs != 20 || j.Turn != "turn1" || j.Kind != "agent_message" || j.GetAgentMessage().GetText() != "bc" || !j.GetAgentMessage().GetAppend() {
		t.Fatalf("joined = %v", j)
	}
}

func TestJoinToolKeepsWhatAnUpdateDoesNotSet(t *testing.T) {
	t.Parallel()
	a := &pb.ToolCall{
		Status: "running", Tool: &pb.ToolInfo{Category: "shell", Title: "ls", Native: "bash", InputJson: `{"a":1}`},
		Content: []*pb.Content{{}}, Output: "old", ExitCode: 1,
	}
	empty := &pb.ToolCall{}
	joinTool(a, empty)
	if !proto.Equal(a, empty) {
		t.Fatalf("an empty update lost fields: %v", empty)
	}
	full := &pb.ToolCall{
		Status: "done", Tool: &pb.ToolInfo{Category: "edit", Title: "write", Native: "apply", InputJson: `{}`},
		Content: []*pb.Content{{}, {}}, Output: "new", ExitCode: 3,
	}
	want := proto.Clone(full)
	joinTool(a, full)
	if !proto.Equal(full, want) {
		t.Fatalf("a full update was overwritten: %v", full)
	}
	part := &pb.ToolCall{Tool: &pb.ToolInfo{Title: "renamed"}}
	joinTool(a, part)
	if part.Tool.Title != "renamed" || part.Tool.Category != "shell" || part.Tool.Native != "bash" || part.Tool.InputJson != `{"a":1}` || part.Status != "running" {
		t.Fatalf("a partial update = %v", part)
	}
	noTool := &pb.ToolCall{Status: "done", Tool: &pb.ToolInfo{Title: "t"}}
	joinTool(&pb.ToolCall{}, noTool)
	if noTool.Tool.Title != "t" || noTool.Status != "done" {
		t.Fatalf("an update onto nothing = %v", noTool)
	}
}

func TestMergeFoldsALaterEventIntoItsItem(t *testing.T) {
	t.Parallel()
	item := agent("a", "He", false)
	item.Kind, item.Turn = "agent_message", "t1"
	merge(item, agent("a", "llo", true))
	if item.GetAgentMessage().GetText() != "Hello" || item.Kind != "agent_message" || item.Turn != "t1" {
		t.Fatalf("after an append: %v", item)
	}
	next := agent("a", "whole", false)
	next.Turn = "t2"
	merge(item, next)
	if item.GetAgentMessage().GetText() != "whole" || item.Turn != "t2" {
		t.Fatalf("after a replace: %v", item)
	}
	next.GetAgentMessage().Text = "changed later"
	if item.GetAgentMessage().GetText() != "whole" {
		t.Fatal("the item shares its body with the event it was merged from")
	}
	merge(item, thought("a", "hm", true))
	if item.GetThought().GetText() != "hm" || item.GetAgentMessage() != nil {
		t.Fatalf("an append onto another kind of body: %v", item)
	}
	merge(item, thought("a", "m", true))
	if item.GetThought().GetText() != "hmm" {
		t.Fatalf("a thought append: %v", item)
	}
	merge(item, chat("a", "c", false))
	merge(item, chat("a", "d", true))
	if item.GetChatMessage().GetText() != "cd" {
		t.Fatalf("a chat append: %v", item)
	}
	merge(item, tool("a", &pb.ToolCall{Status: "running", Output: "o"}))
	update := tool("a", &pb.ToolCall{Status: "done"})
	merge(item, update)
	if tc := item.GetToolCall(); tc.Status != "done" || tc.Output != "o" {
		t.Fatalf("a tool update: %v", item)
	}
	if update.GetToolCall().Output != "" {
		t.Fatal("merge changed the event it was given")
	}
	merge(item, &pb.StreamEvent{Id: "a", Kind: "plan", Body: &pb.StreamEvent_Plan{}})
	if item.Kind != "plan" || item.GetToolCall() != nil {
		t.Fatalf("any other body replaces: %v", item)
	}
}
