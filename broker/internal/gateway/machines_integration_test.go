//go:build integration

package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"google.golang.org/protobuf/encoding/protodelim"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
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

// wakes are the coordinator turns the last heartbeat named, sorted; ok is false when it did not say.
func (h *holder) wakes() (out []string, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.reqs {
		if hb := r.GetHeartbeat(); hb != nil {
			out, ok = nil, hb.Wakes != nil
			for _, w := range hb.GetWakes().GetWakes() {
				out = append(out, w.Wake+"#"+strconv.Itoa(int(w.Attempt)))
			}
		}
	}
	slices.Sort(out)
	return out, ok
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

func TestAHeartbeatGivesEachComputerItsOwnRunsAndCancelsTheRest(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	m1 := w.holder(t, "m1", "run:r-far")
	m2 := w.holder(t, "m2")
	link := &fakeLink{}
	worker := computers.NewMachine("m-worker", "worker", link)

	_, ok, err := w.r.FromMachine(t.Context(), worker, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: []string{"r-gone", "r-far"}}}})
	if err != nil || !ok {
		t.Fatalf("FromMachine: %v, %v", ok, err)
	}
	link.mu.Lock()
	if len(link.events) != 1 || link.events[0].GetRunCancel().GetRun() != "r-gone" {
		t.Fatalf("the worker was sent %v, want the run no computer holds cancelled", link.events)
	}
	link.mu.Unlock()
	if got := w.local.all(); len(got) != 0 {
		t.Fatalf("the broker's own side heard %v", got)
	}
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

// After a broker restart a worker's heartbeat can come before the computer that holds its run's project says hello.
func TestAHeartbeatLeavesARunWhoseProjectsComputerIsAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.holder(t, "m1")
	w.fl.Hold(t, "m-away", &pb.Project{Id: "p-away", Name: "Away"})
	link := &fakeLink{}
	worker := computers.NewMachine("m-worker", "worker", link)
	beat := &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: []string{"r-far"}}}}

	if _, _, err := w.r.FromMachine(t.Context(), worker, beat); err != nil {
		t.Fatalf("FromMachine: %v", err)
	}
	link.mu.Lock()
	if len(link.events) != 0 {
		t.Fatalf("the worker was sent %v while the computer that may hold its run was away", link.events)
	}
	link.mu.Unlock()

	away := w.holder(t, "m-away", "run:r-far")
	if _, _, err := w.r.FromMachine(t.Context(), worker, beat); err != nil {
		t.Fatalf("FromMachine: %v", err)
	}
	homestest.Eventually(t, "the run's computer heard of it", func() bool {
		hbs := away.heartbeats()
		return len(hbs) == 1 && slices.Equal(hbs[0], []string{"r-far"})
	})
	link.mu.Lock()
	defer link.mu.Unlock()
	if len(link.events) != 0 {
		t.Fatalf("the worker was sent %v, want its run left to work", link.events)
	}
}

// The computer that holds a project hears of the coordinator turns others run for it, and of those whose project the
// broker does not find now. A daemon that does not say which it runs is passed on as one that does not say.
func TestAHeartbeatGivesEachComputerItsOwnTurns(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	m1 := w.holder(t, "m1", "wake:wk_1")
	m2 := w.holder(t, "m2", "wake:wk_2")
	worker := computers.NewMachine("m-worker", "worker", &fakeLink{})
	beat := func(hb *pb.Heartbeat) {
		t.Helper()
		if _, _, err := w.r.FromMachine(t.Context(), worker, &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: hb}}); err != nil {
			t.Fatalf("FromMachine: %v", err)
		}
	}
	beat(&pb.Heartbeat{Wakes: &pb.MachineWakes{Wakes: []*pb.RunningWake{{Wake: "wk_1", Attempt: 1}, {Wake: "wk_2", Attempt: 3}, {Wake: "wk_lost", Attempt: 2}}}})
	homestest.Eventually(t, "both computers got their part", func() bool { return len(m1.heartbeats()) == 1 && len(m2.heartbeats()) == 1 })
	if got, _ := m1.wakes(); !slices.Equal(got, []string{"wk_1#1", "wk_lost#2"}) {
		t.Fatalf("m1 heard of the turns %v, want its own and the one nobody is found for", got)
	}
	if got, _ := m2.wakes(); !slices.Equal(got, []string{"wk_2#3", "wk_lost#2"}) {
		t.Fatalf("m2 heard of the turns %v, want its own and the one nobody is found for", got)
	}
	beat(&pb.Heartbeat{Wakes: &pb.MachineWakes{}})
	homestest.Eventually(t, "m1 heard again", func() bool { return len(m1.heartbeats()) == 2 })
	if got, said := m1.wakes(); len(got) != 0 || !said {
		t.Fatalf("m1 heard %v, %v from a computer that runs none, want an empty list", got, said)
	}
	beat(&pb.Heartbeat{})
	homestest.Eventually(t, "m1 heard once more", func() bool { return len(m1.heartbeats()) == 3 })
	if _, said := m1.wakes(); said {
		t.Fatal("a daemon that does not say which turns it runs was passed on as one that runs none")
	}
}

// What an agent has to say, in a coordinator's turn or in a thread, waits for its project's computer. It is given up only
// once the turn or the run is nobody's for sure.
func TestAnAgentIsToldWhetherItsProjectCanComeBack(t *testing.T) {
	t.Parallel()
	for id, req := range map[string]*pb.Request{
		"wake:wk_9": {Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "wk_9"}}},
		"run:r_9":   {Params: &pb.Request_RunLines{RunLines: &pb.RunLines{Run: "r_9"}}},
	} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.holder(t, "m1")
			w.fl.Hold(t, "m1", &pb.Project{Id: "p-here"})
			worker := computers.NewMachine("m-worker", "worker", &fakeLink{})
			says := func() string {
				_, _, err := w.r.FromMachine(t.Context(), worker, req)
				we := &wire.Error{}
				if err != nil && !errors.As(err, &we) {
					t.Fatal(err)
				}
				return strings.TrimSuffix(we.Code+" "+we.Reason, " ")
			}
			if got := says(); got != "not_found" {
				t.Fatalf("every computer said that it is not its own: %q, want not_found", got)
			}
			w.fl.Hold(t, "m-away", &pb.Project{Id: "p-away", Name: "Away"})
			if got := says(); got != "unavailable away" {
				t.Fatalf("the computer that is away may hold it: %q, want unavailable away", got)
			}
			away := w.holder(t, "m-away", id)
			if got := says(); got != "" || len(away.reqs) != 1 {
				t.Fatalf("its computer is back: %q, and it heard %d requests; want it taken", got, len(away.reqs))
			}
		})
	}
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
