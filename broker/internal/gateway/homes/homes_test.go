package homes

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func hello(t *testing.T, schema float64) []byte {
	t.Helper()
	st, err := structpb.NewStruct(map[string]any{"schema": schema})
	if err != nil {
		t.Fatalf("struct: %v", err)
	}
	return marshal(t, st)
}

func TestHelloRecordsTheComputersSchemaButRoutesNothingBeforeTheMirror(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := connect(t, s, "m1")
	if got := s.Schemas(); len(got) != 0 {
		t.Fatalf("schemas before hello = %v", got)
	}
	if _, err := f.call(tunnel.KindHello, hello(t, 41)); err != nil {
		t.Fatalf("hello: %v", err)
	}
	if got := s.Schemas(); len(got) != 1 || got["m1"] != 41 {
		t.Fatalf("schemas = %v, want m1 at 41", got)
	}
	if s.Running("m1") || len(s.RunningHomes()) != 0 {
		t.Fatal("a computer that took no mirror is routed to")
	}
	_, err := s.Ask(t.Context(), "m1", &pb.HostFrame{Kind: tunnel.KindOwns})
	wantAway(t, err)
}

func TestFramesTheBrokerCannotServeAreRefused(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := connect(t, s, "m1")
	cases := []struct {
		name, kind string
		body       []byte
		says       string
	}{
		{"a hello that is not a struct", tunnel.KindHello, []byte{0xff, 0xff, 0xff}, "hello does not parse"},
		{"a truncated hello", tunnel.KindHello, hello(t, 3)[:4], "hello does not parse"},
		{"a kind only a computer serves", tunnel.KindMirror, nil, `"mirror"`},
		{"an unknown kind", "no.such.kind", nil, `"no.such.kind"`},
		{"an empty kind", "", nil, `""`},
		{"a machine event that is no event", tunnel.KindMachineEvent, []byte{0xff, 0xff, 0xff}, "event does not parse"},
		{"a control question that is not JSON", tunnel.KindControl, []byte("{"), "question does not parse"},
		{"a control question nobody answers", tunnel.KindControl, []byte(`{"method":"no.such"}`), `"no.such"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.call(c.kind, c.body)
			if we := wantCode(t, err, "bad_request"); !strings.Contains(we.Message, c.says) {
				t.Fatalf("message %q does not say %q", we.Message, c.says)
			}
		})
	}
	if got := s.Schemas(); len(got) != 0 {
		t.Fatalf("a hello that did not parse was taken: %v", got)
	}
}

func TestMachineEventGoesToTheNamedComputerAndRemembersWhoAsked(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	home, worker := connect(t, s, "home"), connect(t, s, "worker")
	events := []struct {
		kind, id string
		ev       *pb.Event
	}{
		{"run", "r1", &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: &pb.RunAssigned{Run: &pb.Run{Id: "r1"}}}}},
		{"wake", "w1", &pb.Event{Kind: &pb.Event_Wake{Wake: &pb.Wake{Id: "w1"}}}},
		{"diff", "d1", &pb.Event{Kind: &pb.Event_DiffGet{DiffGet: &pb.DiffGet{Id: "d1"}}}},
		{"capability", "cc1", &pb.Event{Kind: &pb.Event_CapabilityRun{CapabilityRun: &pb.CapabilityRun{Call: "cc1"}}}},
	}
	for _, e := range events {
		_, err := home.tun.Call(t.Context(), &pb.HostFrame{Kind: tunnel.KindMachineEvent, Machine: "worker", Body: marshal(t, e.ev)})
		if err != nil {
			t.Fatalf("%s: %v", e.kind, err)
		}
		if got := s.Owner(t.Context(), e.kind, e.id); got != "home" {
			t.Errorf("owner of %s %s = %q, want the computer that sent it", e.kind, e.id, got)
		}
	}
	got := worker.link.pushed()
	if len(got) != len(events) {
		t.Fatalf("the worker took %d events, want %d", len(got), len(events))
	}
	for i, e := range events {
		if !proto.Equal(got[i], e.ev) {
			t.Errorf("event %d = %v, want %v", i, got[i], e.ev)
		}
	}
	if n := len(home.link.pushed()); n != 0 {
		t.Fatalf("the asking computer took %d events itself", n)
	}
}

func TestMachineEventForAComputerThatIsAwayIsRefusedAndNotRemembered(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	home := connect(t, s, "home")
	ev := &pb.Event{Kind: &pb.Event_Wake{Wake: &pb.Wake{Id: "w1"}}}
	_, err := home.tun.Call(t.Context(), &pb.HostFrame{Kind: tunnel.KindMachineEvent, Machine: "nobody", Body: marshal(t, ev)})
	if we := wantCode(t, err, "unavailable"); !strings.Contains(we.Message, "not connected") {
		t.Fatalf("message = %q", we.Message)
	}
	s.mu.Lock()
	_, known := s.owners["wake:w1"]
	s.mu.Unlock()
	if known {
		t.Fatal("a wake that was never sent has an owner")
	}
}

func TestEmitOnAProjectsStreamReachesItsSubscribersOnly(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	sub, other := eventlog.NewSub(4), eventlog.NewSub(4)
	s.Subscribe("thread:t1", sub)
	s.Subscribe("thread:t2", other)
	ev := &pb.StreamEvent{Id: "e1", Seq: 9, Kind: "note"}
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t1", Body: marshal(t, ev)}); err != nil {
		t.Fatalf("send: %v", err)
	}
	got := <-sub.C
	if got.Id != "e1" || got.Seq != 9 || got.Stream != "thread:t1" {
		t.Fatalf("event = %v, want e1 at the computer's own seq on thread:t1", got)
	}
	if len(other.C) != 0 {
		t.Fatal("a subscriber of another stream got the event")
	}
	s.Unsubscribe("thread:t1", sub)
	// The second frame is served after the first, so once it arrived the first was handled.
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t1", Body: marshal(t, ev)}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t2", Body: marshal(t, ev)}); err != nil {
		t.Fatalf("send: %v", err)
	}
	<-other.C
	if len(sub.C) != 0 {
		t.Fatal("an unsubscribed app still got events")
	}
}

func TestEmitToASlowSubscriberSaysItIsBehindAndDropsNothingElse(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	slow, quick := eventlog.NewSub(1), eventlog.NewSub(8)
	s.Subscribe("thread:t1", slow)
	s.Subscribe("thread:t1", quick)
	for i := range 3 {
		ev := &pb.StreamEvent{Id: "e", Seq: uint64(i + 1)}
		if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t1", Body: marshal(t, ev)}); err != nil {
			t.Fatalf("send: %v", err)
		}
	}
	for i := range 3 {
		if got := <-quick.C; got.Seq != uint64(i+1) {
			t.Fatalf("quick subscriber got seq %d at place %d", got.Seq, i)
		}
	}
	if got := <-slow.C; got.Seq != 1 {
		t.Fatalf("slow subscriber's kept event = seq %d, want the first", got.Seq)
	}
	select {
	case <-slow.Behind:
	default:
		t.Fatal("the slow subscriber was not told it is behind")
	}
}

func TestEmitThatDoesNotParseIsDropped(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	sub := eventlog.NewSub(4)
	s.Subscribe("thread:t1", sub)
	for _, body := range [][]byte{{0xff, 0xff}, marshal(t, &pb.StreamEvent{Id: "e1", Kind: strings.Repeat("k", 64)})[:20]} {
		if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t1", Body: body}); err != nil {
			t.Fatalf("send: %v", err)
		}
	}
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: "thread:t1", Body: marshal(t, &pb.StreamEvent{Id: "good"})}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if got := <-sub.C; got.Id != "good" {
		t.Fatalf("first event through = %q, want only the one that parses", got.Id)
	}
}

func TestANewSessionOfAComputerReplacesItsHome(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	old := ready(t, s, "m1")
	if !s.Running("m1") {
		t.Fatal("the computer is not running")
	}
	fresh := connect(t, s, "m1")
	if _, err := fresh.call(tunnel.KindHello, hello(t, 2)); err != nil {
		t.Fatalf("hello on the new session: %v", err)
	}
	if s.Running("m1") {
		t.Fatal("the new session is routed to before it took a mirror")
	}
	// The session that ended says so late: the home of the new one stays.
	s.MachineGone(t.Context(), old.d)
	if got := s.Schemas(); got["m1"] != 2 {
		t.Fatalf("schemas = %v: the old session's end took the new home away", got)
	}
	s.MachineGone(t.Context(), fresh.d)
	if got := s.Schemas(); len(got) != 0 {
		t.Fatalf("schemas after the session ended = %v", got)
	}
}

func TestMachineGoneForAComputerThatHoldsNothingIsQuiet(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := connect(t, s, "m1")
	s.MachineGone(t.Context(), f.d)
	if s.Running("m1") || len(s.Schemas()) != 0 {
		t.Fatal("a computer that never spoke became a home")
	}
}
