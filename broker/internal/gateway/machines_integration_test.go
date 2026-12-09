//go:build integration

package gateway

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"sync"
	"testing"

	"google.golang.org/protobuf/encoding/protodelim"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// holder is a computer that holds the things named in owns and keeps the requests other computers made of it.
type holder struct {
	mu     sync.Mutex
	owns   map[string]bool
	from   []string
	reqs   []*pb.Request
	lost   []string
	stream map[string][]*pb.StreamEvent
}

func (h *holder) answer(f *pb.HostFrame) ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch f.Kind {
	case tunnel.KindOwns:
		if h.owns[string(f.Body)] {
			return []byte("yes"), nil
		}
		return []byte("no"), nil
	case tunnel.KindMachineRequest:
		req := &pb.Request{}
		if err := proto.Unmarshal(f.Body, req); err != nil {
			return nil, err
		}
		h.from, h.reqs = append(h.from, f.Machine), append(h.reqs, req)
		return proto.Marshal(&pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}})
	case tunnel.KindMachineLost:
		h.lost = append(h.lost, f.Machine+" "+string(f.Body))
	case tunnel.KindStreamHead:
		evs := h.stream[f.Stream]
		if len(evs) == 0 {
			return nil, nil
		}
		return []byte(strconv.FormatUint(evs[len(evs)-1].Seq, 10)), nil
	case tunnel.KindStreamReplay:
		var w tunnel.Window
		if err := json.Unmarshal(f.Body, &w); err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		for _, ev := range h.stream[f.Stream] {
			if ev.Seq > w.After && ev.Seq <= w.Upto {
				if _, err := protodelim.MarshalTo(&buf, ev); err != nil {
					return nil, err
				}
			}
		}
		return buf.Bytes(), nil
	}
	return nil, nil
}

func (h *holder) heartbeats() [][]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out [][]string
	for _, r := range h.reqs {
		if hb := r.GetHeartbeat(); hb != nil {
			out = append(out, hb.Runs)
		}
	}
	return out
}

func (w *world) holder(t *testing.T, id string, owns ...string) *holder {
	t.Helper()
	h := &holder{owns: map[string]bool{}, stream: map[string][]*pb.StreamEvent{}}
	for _, o := range owns {
		h.owns[o] = true
	}
	w.fl.Run(t, id, h.answer)
	return h
}

func TestAHeartbeatGivesEachPlaceItsOwnRuns(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	var ours [][]string
	var mu sync.Mutex
	w.local.fromMachine = func(_ *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
		mu.Lock()
		defer mu.Unlock()
		ours = append(ours, req.GetHeartbeat().GetRuns())
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, true, nil
	}
	m1 := w.holder(t, "m1", "run:r-far")
	m2 := w.holder(t, "m2")
	worker := computers.NewMachine("m-worker", "worker", nil)

	_, ok, err := w.r.FromMachine(t.Context(), worker, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: []string{"r-own", "r-far"}}}})
	if err != nil || !ok {
		t.Fatalf("FromMachine: %v, %v", ok, err)
	}
	mu.Lock()
	if len(ours) != 1 || !slices.Equal(ours[0], []string{"r-own"}) {
		t.Fatalf("the broker's own side heard of %v, want only the run nobody else holds", ours)
	}
	mu.Unlock()
	homestest.Eventually(t, "both computers got their part", func() bool { return len(m1.heartbeats()) == 1 && len(m2.heartbeats()) == 1 })
	if got := m1.heartbeats()[0]; !slices.Equal(got, []string{"r-far"}) {
		t.Fatalf("m1 heard of %v, want the run it holds", got)
	}
	if got := m2.heartbeats()[0]; len(got) != 0 {
		t.Fatalf("m2 heard of %v, want none: it would cancel a run that is not its own", got)
	}
	if m1.from[0] != "m-worker" {
		t.Fatalf("the heartbeat came from %q, want the worker", m1.from[0])
	}
}

func TestWhatAComputerSaysOfARunGoesToThePlaceThatHoldsTheRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	var ours []*pb.Request
	w.local.fromMachine = func(_ *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
		ours = append(ours, req)
		return nil, false, nil
	}
	m1 := w.holder(t, "m1", "run:r-far", "wake:wk_far")
	worker := computers.NewMachine("m-worker", "worker", nil)
	far := &pb.Request{Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r-far"}}}
	wake := &pb.Request{Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "wk_far"}}}
	own := &pb.Request{Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r-own"}}}
	screen := &pb.Request{Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: "r-far"}}}

	for _, req := range []*pb.Request{far, wake} {
		res, ok, err := w.r.FromMachine(t.Context(), worker, req)
		if err != nil || !ok || res.GetDone() == nil {
			t.Fatalf("FromMachine = (%v, %v, %v), want the holding computer's answer", res, ok, err)
		}
	}
	if len(ours) != 0 {
		t.Fatalf("the broker's own side got %v", ours)
	}
	if len(m1.reqs) != 2 || !proto.Equal(m1.reqs[0], far) || !proto.Equal(m1.reqs[1], wake) {
		t.Fatalf("m1 got %v", m1.reqs)
	}
	for _, req := range []*pb.Request{own, screen} {
		if _, _, err := w.r.FromMachine(t.Context(), worker, req); err != nil {
			t.Fatal(err)
		}
	}
	if len(ours) != 2 || ours[0] != own || ours[1] != screen {
		t.Fatalf("the broker's own side got %v, want its own run's events and the live screen", ours)
	}
	if len(m1.reqs) != 2 {
		t.Fatal("a live screen frame was passed to the computer that holds the run")
	}
}

func TestMachineLostIsToldToTheBrokersSideAndEveryComputerThatHoldsProjects(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	m1 := w.holder(t, "m1")
	w.r.MachineLost(t.Context(), "m-worker", "offline too long")
	if got := w.local.all(); !slices.Contains(got, "MachineLost m-worker: offline too long") {
		t.Fatalf("the broker's side heard %v", got)
	}
	homestest.Eventually(t, "m1 heard of the lost computer", func() bool {
		m1.mu.Lock()
		defer m1.mu.Unlock()
		return slices.Equal(m1.lost, []string{"m-worker offline too long"})
	})
}

func TestAStreamIsReadFromThePlaceThatHoldsIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	log := eventlog.New(w.pool)
	s := RoutedStreams{Local: log, Homes: w.fl.Homes}
	w.fl.Hold(t, "m1", &pb.Project{Id: "p-far"})
	m1 := w.holder(t, "m1")
	m1.mu.Lock()
	m1.stream["chat:p-far"] = []*pb.StreamEvent{{Id: "a", Seq: 1}, {Id: "b", Seq: 2}, {Id: "c", Seq: 3}}
	m1.mu.Unlock()
	for _, id := range []string{"x", "y"} {
		if _, err := log.Append(t.Context(), "chat:p-own", &pb.StreamEvent{Id: id}); err != nil {
			t.Fatal(err)
		}
	}

	if head, err := s.Head(t.Context(), "chat:p-far"); err != nil || head != 3 {
		t.Fatalf("head of a stream on a computer = %d, %v", head, err)
	}
	evs, err := s.Replay(t.Context(), "chat:p-far", 1, 3)
	if err != nil || len(evs) != 2 || evs[0].Id != "b" || evs[1].Id != "c" {
		t.Fatalf("replay of a stream on a computer = %v, %v", evs, err)
	}
	if head, err := s.Head(t.Context(), "chat:p-own"); err != nil || head != 2 {
		t.Fatalf("head of the broker's own stream = %d, %v", head, err)
	}
	evs, err = s.Replay(t.Context(), "chat:p-own", 0, 2)
	if err != nil || len(evs) != 2 || evs[0].Id != "x" || evs[1].Id != "y" {
		t.Fatalf("replay of the broker's own stream = %v, %v", evs, err)
	}
}

func TestSubscribeFollowsAStreamInBothPlaces(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	log := eventlog.New(w.pool)
	s := RoutedStreams{Local: log, Homes: w.fl.Homes}
	sub := eventlog.NewSub(8)
	s.Subscribe("chat:p-own", sub)
	if _, err := log.Append(t.Context(), "chat:p-own", &pb.StreamEvent{Id: "x"}); err != nil {
		t.Fatal(err)
	}
	if ev := <-sub.C; ev.Id != "x" {
		t.Fatalf("got %v", ev)
	}
	s.Unsubscribe("chat:p-own", sub)
	if _, err := log.Append(t.Context(), "chat:p-own", &pb.StreamEvent{Id: "y"}); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-sub.C:
		t.Fatalf("an event came after Unsubscribe: %v", ev)
	default:
	}
}
