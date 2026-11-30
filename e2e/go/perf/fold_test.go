package perf

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
)

// folded is a stream the way the apps hold it (crates/client-core/src/fold.rs): events merged by id in seq order.
type folded struct {
	seq   uint64
	order []string
	items map[string]*pb.StreamEvent
}

func fold(evs []*pb.StreamEvent) *folded {
	f := &folded{items: map[string]*pb.StreamEvent{}}
	for _, ev := range evs {
		if ev.Seq != 0 && ev.Seq <= f.seq {
			continue
		}
		f.seq = max(f.seq, ev.Seq)
		key := ev.Id
		if key == "" {
			key = fmt.Sprintf("seq:%d", ev.Seq)
		}
		old, ok := f.items[key]
		if !ok {
			f.order = append(f.order, key)
			f.items[key] = proto.Clone(ev).(*pb.StreamEvent)
			continue
		}
		merge(old, ev)
	}
	return f
}

func merge(old, ev *pb.StreamEvent) {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		if a := old.GetChatMessage(); a != nil && b.ChatMessage.Append {
			a.Text += b.ChatMessage.Text
		} else {
			old.Body = proto.Clone(ev).(*pb.StreamEvent).Body
		}
	case *pb.StreamEvent_AgentMessage:
		if a := old.GetAgentMessage(); a != nil && b.AgentMessage.Append {
			a.Text += b.AgentMessage.Text
		} else {
			old.Body = proto.Clone(ev).(*pb.StreamEvent).Body
		}
	case *pb.StreamEvent_Thought:
		if a := old.GetThought(); a != nil && b.Thought.Append {
			a.Text += b.Thought.Text
		} else {
			old.Body = proto.Clone(ev).(*pb.StreamEvent).Body
		}
	case *pb.StreamEvent_ToolCall:
		a := old.GetToolCall()
		if a == nil {
			old.Body = proto.Clone(ev).(*pb.StreamEvent).Body
			break
		}
		n := b.ToolCall
		if n.Status != "" {
			a.Status = n.Status
		}
		if n.Tool != nil {
			if a.Tool == nil {
				a.Tool = proto.Clone(n.Tool).(*pb.ToolInfo)
			} else {
				if n.Tool.Category != "" {
					a.Tool.Category = n.Tool.Category
				}
				if n.Tool.Title != "" {
					a.Tool.Title = n.Tool.Title
				}
				if n.Tool.Native != "" {
					a.Tool.Native = n.Tool.Native
				}
				if n.Tool.InputJson != "" {
					a.Tool.InputJson = n.Tool.InputJson
				}
			}
		}
		if len(n.Content) > 0 {
			a.Content = proto.Clone(n).(*pb.ToolCall).Content
		}
		if n.Output != "" {
			a.Output = n.Output
		}
		if n.ExitCode != 0 {
			a.ExitCode = n.ExitCode
		}
	default:
		old.Body = proto.Clone(ev).(*pb.StreamEvent).Body
	}
	old.Seq = max(old.Seq, ev.Seq)
	if ev.Kind != "" {
		old.Kind = ev.Kind
	}
	if ev.Turn != "" {
		old.Turn = ev.Turn
	}
	if old.TsMs == 0 {
		old.TsMs = ev.TsMs
	}
}

// print is a fingerprint of the folded stream: two replays that fold to the same screen have the same print.
func (f *folded) print() string {
	h := sha256.New()
	for _, k := range f.order {
		b, _ := proto.MarshalOptions{Deterministic: true}.Marshal(f.items[k])
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", k, len(b))
		h.Write(b)
	}
	_, _ = fmt.Fprintf(h, "head:%d", f.seq)
	return hex.EncodeToString(h.Sum(nil))[:16]
}
