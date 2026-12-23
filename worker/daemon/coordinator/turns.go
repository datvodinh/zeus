package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"sync/atomic"
	"time"

	"example.com/app/shared/common/toolsock"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	// remembered is how long a turn that ended is still known, for a hand-out of it that comes a second time.
	remembered = 10 * time.Minute
	// deliverFor is how long a turn waits for the computer that holds its project before it gives up.
	deliverFor = 10 * time.Minute
)

// turn is one hand-out of a wake on this computer.
type turn struct {
	attempt int32
	stop    context.CancelFunc
	over    chan struct{}
	// ended is when the project side had its end, zero until then.
	ended time.Time
}

// Take runs a wake for as long as the daemon lives, whatever becomes of the connection it came on. A hand-out that came
// before is sent again when a connection ends, and does nothing. A newer one, and any from an older project side, which
// numbers none, says the turn was given up: it stops first.
func (s *Service) Take(life context.Context, w *pb.Wake) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.DeleteFunc(s.turns, func(_ string, t *turn) bool { return !t.ended.IsZero() && time.Since(t.ended) > remembered })
	before := s.turns[w.Id]
	if before != nil && w.Attempt > 0 && w.Attempt <= before.attempt {
		return
	}
	ctx, stop := context.WithCancel(life)
	t := &turn{attempt: w.Attempt, stop: stop, over: make(chan struct{})}
	s.turns[w.Id] = t
	s.work.Go(func() {
		defer close(t.over)
		defer stop()
		if before != nil {
			before.stop()
			<-before.over
		}
		s.run(ctx, t, w)
		s.mu.Lock()
		t.ended = time.Now()
		s.mu.Unlock()
	})
}

// Running lists the turns this computer has, for its heartbeat: a turn counts until the project side had its end.
func (s *Service) Running() []*pb.RunningWake {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*pb.RunningWake
	for wake, t := range s.turns {
		if t.ended.IsZero() {
			out = append(out, &pb.RunningWake{Wake: wake, Attempt: t.attempt})
		}
	}
	return out
}

// Count is how many turns run now.
func (s *Service) Count() int { return len(s.Running()) }

// Wait waits for the turns, clones and fetches running now, which end with the context they were started under.
func (s *Service) Wait() { s.work.Wait() }

// clock is ctx for as long as a turn may take. It stands still while this computer has no connection: the turn's
// calls wait then, and what they wait for is not its fault.
func (s *Service) clock(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
	ctx, stop := context.WithCancel(ctx)
	step := min(limit, time.Second)
	go func() {
		t := time.NewTicker(step)
		defer t.Stop()
		for left := limit; left > 0; {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if s.link.Up() {
					left -= step
				}
			}
		}
		stop()
	}()
	return ctx, stop
}

// hostCalls passes the tool calls of one turn's host on to the project side.
type hostCalls struct {
	s    *Service
	w    *pb.Wake
	live *liveOut
	n    atomic.Int64
}

// do carries one call out. Its number lets the call be sent again when the connection ends before the answer; an
// older project side, which numbers no hand-outs, knows no call again and gets it once at most.
func (c *hostCalls) do(ctx context.Context, tool string, args json.RawMessage) toolsock.Response {
	c.live.claim(ctx, tool)
	call := &pb.CoordToolCall{Wake: c.w.Id, Project: c.w.Project, Tool: tool, ArgsJson: string(args), Attempt: c.w.Attempt}
	if c.w.Attempt > 0 {
		call.Call = c.n.Add(1)
	}
	res, err := c.s.link.Call(ctx, &pb.Request{Params: &pb.Request_CoordTool{CoordTool: call}})
	if err != nil {
		return toolsock.Response{Error: err.Error()}
	}
	return toolsock.Response{Text: res.GetCoordToolResult().GetResultJson()}
}

// deliver sends what the project side has to get. It waits for a connection as long as it takes, and for the
// computer that holds the project while that one is away. Any other refusal is final.
func (s *Service) deliver(ctx context.Context, req *pb.Request) error {
	waited, wait := time.Duration(0), s.retry
	for {
		_, err := s.link.Call(ctx, req)
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != "unavailable" || waited >= deliverFor {
			return err
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
		waited, wait = waited+wait, min(2*wait, 30*time.Second)
	}
}
