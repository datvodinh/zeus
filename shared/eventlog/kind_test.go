package eventlog

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestStreamNames(t *testing.T) {
	t.Parallel()
	if ChatStream("p1") != "chat:p1" || ThreadStream("th_1") != "thread:th_1" || SchedulesStream("p1") != "schedules:p1" {
		t.Fatal("a stream name changed")
	}
	if InboxStream != "inbox" || FleetStream != "fleet" {
		t.Fatal("a fixed stream name changed")
	}
}

func TestNoTwoBodiesShareAKind(t *testing.T) {
	t.Parallel()
	fields := (&pb.StreamEvent{}).ProtoReflect().Descriptor().Oneofs().ByName("body").Fields()
	seen := map[string]string{}
	for i := range fields.Len() {
		fd := fields.Get(i)
		ev := &pb.StreamEvent{}
		m := ev.ProtoReflect()
		m.Set(fd, m.NewField(fd))
		kind := KindOf(ev)
		if kind == "" {
			continue
		}
		if other, dup := seen[kind]; dup {
			t.Errorf("bodies %s and %s share the kind %q", other, fd.Name(), kind)
		}
		seen[kind] = string(fd.Name())
	}
	if len(seen) < 30 {
		t.Fatalf("only %d bodies have a kind", len(seen))
	}
}

func TestKindOf(t *testing.T) {
	t.Parallel()
	cases := map[string]*pb.StreamEvent{
		"other":            {},
		"chat.message":     {Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{}}},
		"user.message":     {Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{}}},
		"agent_message":    {Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{}}},
		"tool_call":        {Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{}}},
		"thought":          {Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{}}},
		"artifact.changed": {Body: &pb.StreamEvent_ArtifactChanged{ArtifactChanged: &pb.ArtifactChanged{}}},
		"artifact.comment": {Body: &pb.StreamEvent_ArtifactComment{ArtifactComment: &pb.ArtifactCommented{}}},
	}
	for want, ev := range cases {
		if got := KindOf(ev); got != want {
			t.Errorf("KindOf = %q, want %q", got, want)
		}
	}
	ev := &pb.StreamEvent{Kind: "set by the writer", Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{}}}
	if KindOf(ev) != "thought" {
		t.Fatal("KindOf read the kind field instead of the body")
	}
}
