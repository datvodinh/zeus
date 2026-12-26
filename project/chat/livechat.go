package chat

import (
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// wakeReply marks a wake whose reply went out through post_message. cut is set at that call's next tool event in
// the live stream (it arrives after the call ran), so text written before the call still shows and text after it
// does not.
type wakeReply struct{ cut bool }

// postIsReply reports whether a post_message is the wake's reply. One that only points at threads is a note beside
// the host's own text; one that hands over files or artifact cards is the answer, whatever threads it names.
func postIsReply(pointsAtThreads bool, shown int) bool {
	return !pointsAtThreads || shown > 0
}

// liveChat turns one batch of a wake's live output into chat events: text as the coordinator's message, the rest as it is.
// A post_message call never shows: what it posts stands for it. Text after the one that was the wake's reply is left out:
// it is the host narrating what it did. reply is nil until there is one.
func liveChat(wake string, events []*pb.StreamEvent, reply *wakeReply) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	for _, ev := range events {
		id := "co:" + wake + ":" + ev.Id
		switch body := ev.Body.(type) {
		case *pb.StreamEvent_Thought:
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: body})
		case *pb.StreamEvent_ToolCall:
			if strings.HasSuffix(body.ToolCall.GetTool().GetNative(), "post_message") {
				if reply != nil {
					reply.cut = true
				}
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: body})
		case *pb.StreamEvent_AgentMessage:
			m := body.AgentMessage
			if !m.Append && strings.TrimSpace(m.Text) == "" {
				continue
			}
			if reply != nil && reply.cut {
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
				Author: "coordinator", AuthorName: "Coordinator", Text: m.Text, Append: m.Append,
			}}})
		}
	}
	return out
}
