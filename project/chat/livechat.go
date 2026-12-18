package chat

import (
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// wakeReply marks a wake whose reply went out through post_message. cut is set at that call's next tool event in
// the live stream (it arrives after the call ran), so text written before the call still shows and text after it
// does not. Only coordEvents touches cut, one batch at a time per wake.
type wakeReply struct{ cut bool }

// postIsReply reports whether a post_message is the wake's reply. One that only points at threads is a note beside
// the host's own text; one that hands over files or artifact cards is the answer, whatever threads it names.
func postIsReply(pointsAtThreads bool, shown int) bool {
	return !pointsAtThreads || shown > 0
}

// liveChat turns one batch of a wake's live output into chat events: thinking and tool calls as they are, text as
// the coordinator's message. A post_message call never shows as a tool call (the message it posts stands for it),
// and once the wake has replied and that call has passed, later text is left out. reply is asked at each event (the
// call runs on its own path while a batch is read) and returns nil while the wake has not replied through
// post_message.
func liveChat(wake string, events []*pb.StreamEvent, reply func() *wakeReply) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	for _, ev := range events {
		id := "co:" + wake + ":" + ev.Id
		switch body := ev.Body.(type) {
		case *pb.StreamEvent_Thought:
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: body})
		case *pb.StreamEvent_ToolCall:
			if strings.HasSuffix(body.ToolCall.GetTool().GetNative(), "post_message") {
				if r := reply(); r != nil {
					r.cut = true
				}
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: body})
		case *pb.StreamEvent_AgentMessage:
			m := body.AgentMessage
			if !m.Append && strings.TrimSpace(m.Text) == "" {
				continue
			}
			if r := reply(); r != nil && r.cut {
				continue
			}
			out = append(out, &pb.StreamEvent{Id: id, TsMs: ev.TsMs, Turn: wake, Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{
				Author: "coordinator", AuthorName: "Coordinator", Text: m.Text, Append: m.Append,
			}}})
		}
	}
	return out
}
