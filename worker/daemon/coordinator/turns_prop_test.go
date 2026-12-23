package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// projectEnd is the project side as a turn sees it: what is sent again counts once (chat.wakeTurn). fate says what
// becomes of the next request: the line ends before or after it is carried out, or the project is away.
type projectEnd struct {
	mu     sync.Mutex
	fates  []string
	got    []string
	stored int64
	calls  map[int64]string
	done   bool
}

func (p *projectEnd) answer(req *pb.Request) (*pb.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	fate := "answered"
	if len(p.fates) > 0 {
		fate, p.fates = p.fates[0], p.fates[1:]
	}
	switch fate {
	case "cut before":
		return nil, errCut
	case "away":
		if req.GetCoordTool() == nil {
			return nil, wire.Errf("unavailable", "the project's computer is offline")
		}
	}
	var res *pb.Response
	switch {
	case req.GetCoordEvents() != nil:
		b := req.GetCoordEvents()
		for i, ev := range b.Events {
			if n := b.First + int64(i); n > p.stored {
				p.got, p.stored = append(p.got, ev.Id), n
			}
		}
	case req.GetCoordTool() != nil:
		c := req.GetCoordTool()
		if _, again := p.calls[c.Call]; !again {
			p.calls[c.Call] = fmt.Sprintf(`"answer %d"`, c.Call)
			p.got = append(p.got, "call:"+c.ArgsJson)
		}
		res = &pb.Response{Result: &pb.Response_CoordToolResult{CoordToolResult: &pb.CoordToolResult{ResultJson: p.calls[c.Call]}}}
	case req.GetWakeDone() != nil:
		if !p.done {
			p.done, p.got = true, append(p.got, "end")
		}
	}
	if fate == "cut after" {
		return nil, errCut
	}
	return res, nil
}

// Bug: a coordinator's turn ended with its computer's connection, and its project waited for it forever. Property:
// wherever the line ends, and while the project is away, the project gets every text once and in order, every call once
// and after the text written before it, each call its own answer, and the end once and last.
func TestATurnArrivesWholeWhateverBecomesOfItsLine(t *testing.T) {
	p := &projectEnd{}
	l, _ := connect(t, p.answer)
	s := New(Config{Home: t.TempDir()}, quiet(), l)
	s.retry = time.Millisecond
	rapid.Check(t, func(rt *rapid.T) {
		fates := rapid.SliceOfN(rapid.SampledFrom([]string{"answered", "cut before", "cut after", "away"}), 0, 12).Draw(rt, "fates")
		p.mu.Lock()
		p.fates, p.got, p.stored, p.calls, p.done = fates, nil, 0, map[int64]string{}, false
		p.mu.Unlock()

		ctx := context.Background()
		w := &pb.Wake{Id: "w", Attempt: 1}
		live := s.forward(ctx, &turn{stop: func() {}}, w)
		defer live.close()
		calls := &hostCalls{s: s, w: w, live: live}
		var want []string
		for n := range rapid.IntRange(1, 10).Draw(rt, "steps") {
			id := strconv.Itoa(n)
			if !rapid.Bool().Draw(rt, "a call") {
				live.add(liveEvent(1, id))
				want = append(want, id)
				continue
			}
			live.add(toolEvent(id, "usage", "in_progress", 0))
			want = append(want, id, "call:"+id)
			nth := calls.n.Load() + 1
			res := calls.do(ctx, "usage", json.RawMessage(id))
			if res.Error != "" || res.Text != fmt.Sprintf(`"answer %d"`, nth) {
				rt.Fatalf("call %d was answered %q %q", nth, res.Text, res.Error)
			}
		}
		live.close()
		if err := s.deliver(ctx, &pb.Request{Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "w", Attempt: 1}}}); err != nil {
			rt.Fatal(err)
		}
		want = append(want, "end")
		p.mu.Lock()
		defer p.mu.Unlock()
		if !slices.Equal(p.got, want) {
			rt.Fatalf("the project got %v, want %v", p.got, want)
		}
	})
}
