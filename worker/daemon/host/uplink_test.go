package host

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAFrameIsRefusedWhileTheProjectSideIsNotRunning(t *testing.T) {
	t.Parallel()
	mirror, _ := proto.Marshal(&structpb.Struct{})
	cases := []struct {
		name string
		f    *pb.HostFrame
		want string
	}{
		{"a kind this computer does not know", frame("teleport", ""), "bad_request"},
		{"a kind with no name", frame("", ""), "bad_request"},
		{"a reply's kind in another case", frame("Reply", ""), "bad_request"},
		{"a computer's request", &pb.HostFrame{Kind: tunnel.KindMachineRequest, Machine: "mac_a"}, "unavailable"},
		{"a question from the control side", frame(tunnel.KindSideCall, `{"op":"thread.get","thread":"t1"}`), "unavailable"},
		{"an HTTP request", frame(tunnel.KindHTTPOpen, `{"method":"GET","path":"/v1/files/p/raw"}`), "unavailable"},
		{"whether a project is here", frame(tunnel.KindOwns, "project:p1"), "unavailable"},
		{"whether a thing of no known kind is here", frame(tunnel.KindOwns, "widget:w1"), "bad_request"},
		{"whether a thing with no kind is here", frame(tunnel.KindOwns, ""), "bad_request"},
		{"a run's row", frame(tunnel.KindRunInfo, "r1"), "unavailable"},
		{"a project's mark", frame(tunnel.KindCopyMark, "p1"), "unavailable"},
		{"a mirror", &pb.HostFrame{Kind: tunnel.KindMirror, Body: mirror}, "internal"},
		{"a mirror that does not parse", frame(tunnel.KindMirror, "\xff\xff\xff"), "bad_request"},
		{"a window that does not parse", &pb.HostFrame{Kind: tunnel.KindStreamReplay, Stream: "chat:p1", Body: []byte(`{"after":"x"`)}, "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, _ := newService(t)
			body, err := s.serve(t.Context(), c.f)
			wantCode(t, err, c.want)
			if body != nil {
				t.Fatalf("a refusal came with an answer: %q", body)
			}
		})
	}
}

func TestNewsForAProjectSideThatIsNotRunningIsDropped(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	for _, f := range []*pb.HostFrame{
		{Kind: tunnel.KindMachineLost, Machine: "mac_a", Body: []byte("it stayed away")},
		{Kind: tunnel.KindAppend, Stream: "thread:t1", Body: []byte("\xff")},
		{Kind: tunnel.KindWatched, Body: []byte(`["thread:t1"]`)},
		{Kind: tunnel.KindWatched, Body: []byte(`not a list`)},
	} {
		if body, err := s.serve(t.Context(), f); err != nil || body != nil {
			t.Fatalf("%s: %q, %v", f.Kind, body, err)
		}
	}
}

func TestAComputersRequestIsRefused(t *testing.T) {
	t.Parallel()
	s, _ := runningService(t)
	s.online.Add(computers.NewMachine("mac_a", "Studio", link{s: s, machine: "mac_a"}))
	foreign, _ := proto.Marshal(&pb.Request{Method: "pair.join", Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{}}})
	cases := []struct {
		name string
		f    *pb.HostFrame
		want string
	}{
		{"from a computer that is not connected", &pb.HostFrame{Kind: tunnel.KindMachineRequest, Machine: "mac_z", Body: foreign}, "unavailable"},
		{"that does not parse", &pb.HostFrame{Kind: tunnel.KindMachineRequest, Machine: "mac_a", Body: []byte("\xff\xff")}, "bad_request"},
		{"that is not for the project side", &pb.HostFrame{Kind: tunnel.KindMachineRequest, Machine: "mac_a", Body: foreign}, "forbidden"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.serve(t.Context(), c.f)
			wantCode(t, err, c.want)
		})
	}
}

func TestAnAppsRequestIsRefused(t *testing.T) {
	t.Parallel()
	stopped, _ := newService(t)
	running, _ := runningService(t)
	me := who.Identity{UserID: "u1", Name: "Ada"}
	cases := []struct {
		name string
		s    *Service
		req  *pb.Request
		want string
	}{
		{"while the project side is not running", stopped, &pb.Request{Params: &pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{}}}, "unavailable"},
		{"to watch a screen", running, &pb.Request{Params: &pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{}}}, "unavailable"},
		{"to drive a screen", running, &pb.Request{Params: &pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{}}}, "unavailable"},
		{"that is not about a project", running, &pb.Request{Method: "pair.join", Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{}}}, "bad_request"},
		{"that asks nothing", running, &pb.Request{}, "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := c.s.Request(t.Context(), me, c.req)
			wantCode(t, err, c.want)
			if res != nil {
				t.Fatalf("a refusal came with an answer: %v", res)
			}
		})
	}
}

func TestACallThroughTheTunnelIsAnsweredUnderItsIDAndARefusalKeepsItsCode(t *testing.T) {
	t.Parallel()
	s, b := newService(t)
	s.Got(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyList, Id: "hf_1"})
	if r := b.next(t); r.Kind != tunnel.Reply || r.Id != "hf_1" || string(r.Body) != "{}" || r.ErrorCode != "" {
		t.Fatalf("reply %v", r)
	}
	s.Got(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyCommit, Id: "hf_2", Body: []byte("p1")})
	if r := b.next(t); r.Id != "hf_2" || r.ErrorCode != "failed_precondition" || r.ErrorMessage == "" || r.Body != nil {
		t.Fatalf("reply %v", r)
	}
	s.Got(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyBegin, Id: "hf_3", Body: []byte(`{"project":"../p"}`)})
	if r := b.next(t); r.Id != "hf_3" || r.ErrorCode != "internal" {
		t.Fatalf("an error with no code of its own went out as %v", r)
	}
}

func TestAFrameWithNoIDIsServedInItsTurnAndNotAnswered(t *testing.T) {
	t.Parallel()
	s, b := newService(t)
	begin := `{"project":"p1","schema":2}`
	s.Got(t.Context(), frame(tunnel.KindCopyBegin, begin))
	s.Got(t.Context(), frame(tunnel.KindCopyCommit, "p1"))
	s.Got(t.Context(), frame(tunnel.KindCopyAbort, "p1"))
	// The call is only served once the frames before it, which nothing answers, are sent on their way.
	var listed string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		s.Got(t.Context(), &pb.HostFrame{Kind: tunnel.KindCopyList, Id: "hf_9"})
		if listed = string(b.next(t).Body); listed != "{}" {
			break
		}
	}
	if listed != `{"p1":{"project":"p1","schema":2,"mark":"","from":""}}` {
		t.Fatalf("the copy the unanswered frames kept: %s", listed)
	}
	for _, f := range b.frames {
		if f.Id != "hf_9" {
			t.Fatalf("a frame nothing answers was answered: %v", f)
		}
	}
}

func TestAnEventForAnotherComputerGoesToTheBrokerNamingIt(t *testing.T) {
	t.Parallel()
	s, b := newService(t)
	ev := &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: "r1", Reason: "stop"}}}
	if err := (link{s: s, machine: "mac_b"}).Push(t.Context(), ev); err != nil {
		t.Fatal(err)
	}
	f := b.next(t)
	got := &pb.Event{}
	if f.Kind != tunnel.KindMachineEvent || f.Machine != "mac_b" || f.Id != "" || proto.Unmarshal(f.Body, got) != nil || got.GetRunCancel().GetRun() != "r1" {
		t.Fatalf("frame %v", f)
	}
	b.fail = errors.New("the broker is away")
	if err := (link{s: s, machine: "mac_b"}).Push(t.Context(), ev); err == nil {
		t.Fatal("an event that could not be sent was reported sent")
	}
}

func TestHelloSaysNothingBeforeTheProjectSideRuns(t *testing.T) {
	t.Parallel()
	s, b := newService(t)
	s.Hello(t.Context())
	if b.sent() != 0 || s.announce.Load() {
		t.Fatalf("%d frames sent before the project side runs", b.sent())
	}
}

func TestHelloCarriesTheSchemaAndGivesUpWhatTheLastSessionLeftHalfAnswered(t *testing.T) {
	t.Parallel()
	s, b := runningService(t)
	s.schema = 42
	p := handled(s, "hp_old")
	told := make(chan struct{})
	p.cancel = func() { close(told) }
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		s.Hello(ctx)
		close(done)
	}()
	f := b.next(t)
	st := &structpb.Struct{}
	if f.Kind != tunnel.KindHello || f.Id == "" || proto.Unmarshal(f.Body, st) != nil || st.Fields["schema"].GetNumberValue() != 42 {
		t.Fatalf("hello %v", f)
	}
	select {
	case <-told:
	default:
		t.Fatal("a request of the last session is still being answered")
	}
	if _, err := s.httpStep(t.Context(), &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: "hp_old"}); code(err) != "not_found" {
		t.Fatalf("a request of the last session is still known: %v", err)
	}
	if !s.announce.Load() {
		t.Fatal("the projects are not announced after the mirror")
	}
	// The broker's answer ends the hello.
	s.Got(t.Context(), &pb.HostFrame{Kind: tunnel.Reply, Id: f.Id})
	<-done
	cancel()
}
