package coordinator

import (
	"context"
	"log/slog"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
)

// liveOut sends the host's thinking, text and tool calls to the broker as they come, in order, for the project chat.
type liveOut struct {
	ch   chan *pb.StreamEvent
	done chan struct{}
}

func forward(ctx context.Context, conn *wire.Conn, wake string, log *slog.Logger) *liveOut {
	l := &liveOut{ch: make(chan *pb.StreamEvent, 1024), done: make(chan struct{})}
	go func() {
		defer close(l.done)
		for ev := range l.ch {
			batch := []*pb.StreamEvent{ev}
		more:
			for len(batch) < 200 {
				select {
				case ev, ok := <-l.ch:
					if !ok {
						break more
					}
					batch = append(batch, ev)
				default:
					break more
				}
			}
			cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			_, err := conn.Call(cctx, &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: wake, Events: batch}}})
			cancel()
			if err != nil {
				log.Warn("live events", "wake", wake, "err", err)
			}
		}
	}()
	return l
}

func (l *liveOut) add(ev *pb.StreamEvent) {
	if ev == nil {
		return
	}
	switch ev.Body.(type) {
	case *pb.StreamEvent_Thought, *pb.StreamEvent_AgentMessage, *pb.StreamEvent_ToolCall:
	default:
		return
	}
	select {
	case l.ch <- ev:
	default:
	}
}

// close sends what is left before the wake reports done.
func (l *liveOut) close() {
	close(l.ch)
	select {
	case <-l.done:
	case <-time.After(15 * time.Second):
	}
}
