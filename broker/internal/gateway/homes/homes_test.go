package homes

import (
	"strings"
	"testing"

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
