package homes

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAskingAComputerThatIsNotRunningSaysItIsAway(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	connect(t, s, "greeting")
	for _, machine := range []string{"nobody", "greeting", ""} {
		_, err := s.Ask(t.Context(), machine, &pb.HostFrame{Kind: tunnel.KindOwns})
		wantAway(t, err)
		_, err = s.AskFor(t.Context(), machine, &pb.HostFrame{Kind: tunnel.KindOwns}, time.Second)
		wantAway(t, err)
		_, err = s.FromMachine(t.Context(), machine, "m2", &pb.Request{Id: "1"})
		wantAway(t, err)
		_, err = s.Side(t.Context(), machine, tunnel.SideCall{Op: tunnel.SideThread})
		wantAway(t, err)
		_, err = s.Head(t.Context(), machine, "thread:t1")
		wantAway(t, err)
		_, err = s.Replay(t.Context(), machine, "thread:t1", 0, 5)
		wantAway(t, err)
	}
}

func TestAskReturnsTheComputersAnswerOrItsRefusal(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if string(fr.Body) == "refuse" {
			return nil, wire.Errf("not_found", "no such thing")
		}
		if string(fr.Body) == "break" {
			return nil, errors.New("disk full")
		}
		return append([]byte("re:"), fr.Body...), nil
	})
	for _, wait := range []time.Duration{0, -1, time.Second} {
		got, err := s.AskFor(t.Context(), "m1", &pb.HostFrame{Kind: "x", Body: []byte("hi")}, wait)
		if err != nil || string(got) != "re:hi" {
			t.Fatalf("AskFor(wait %v) = %q, %v", wait, got, err)
		}
	}
	if got, err := s.Ask(t.Context(), "m1", &pb.HostFrame{Kind: "x", Body: []byte("hi")}); err != nil || string(got) != "re:hi" {
		t.Fatalf("Ask = %q, %v", got, err)
	}
	_, err := s.Ask(t.Context(), "m1", &pb.HostFrame{Kind: "x", Body: []byte("refuse")})
	if we := wantCode(t, err, "not_found"); we.Message != "no such thing" {
		t.Fatalf("message = %q", we.Message)
	}
	_, err = s.Ask(t.Context(), "m1", &pb.HostFrame{Kind: "x", Body: []byte("break")})
	_ = wantCode(t, err, "internal")
}

func TestAskForGivesUpAfterItsOwnWait(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	f.answers(func(*pb.HostFrame) ([]byte, error) {
		<-release
		return nil, nil
	})
	_, err := s.AskFor(t.Context(), "m1", &pb.HostFrame{Kind: "x"}, 20*time.Millisecond)
	if we := wantCode(t, err, "unavailable"); we.Reason != "timeout" {
		t.Fatalf("reason = %q, want timeout", we.Reason)
	}
}

func TestAskSaysAwayWhenTheSocketIsGone(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	f.link.fail(errors.New("closed"))
	_, err := s.Ask(t.Context(), "m1", &pb.HostFrame{Kind: "x"})
	wantAway(t, err)
}

func TestFromMachinePassesTheRequestAndNamesWhoAsked(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		req := &pb.Request{}
		if fr.Kind != tunnel.KindMachineRequest || proto.Unmarshal(fr.Body, req) != nil {
			return nil, wire.Errf("bad_request", "not a request")
		}
		if req.Id == "garbled" {
			return []byte{0xff, 0xff, 0xff}, nil
		}
		return proto.Marshal(&pb.Response{Id: req.Id + " for " + fr.Machine})
	})
	res, err := s.FromMachine(t.Context(), "home", "worker", &pb.Request{Id: "q1"})
	if err != nil || res.Id != "q1 for worker" {
		t.Fatalf("response = %v, %v", res, err)
	}
	_, err = s.FromMachine(t.Context(), "home", "worker", &pb.Request{Id: "garbled"})
	if we := wantCode(t, err, "internal"); !strings.Contains(we.Message, "does not parse") {
		t.Fatalf("message = %q", we.Message)
	}
}

func TestRunningHomesAndTellReachOnlyComputersThatTookTheMirror(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	a, b := ready(t, s, "a"), ready(t, s, "b")
	waiting := connect(t, s, "c")
	s.of(waiting.d)
	got := s.RunningHomes()
	slices.Sort(got)
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("running homes = %v", got)
	}
	s.Tell(t.Context(), &pb.HostFrame{Kind: tunnel.KindMachineLost, Machine: "x", Body: []byte("why")})
	for _, f := range []*far{a, b} {
		eventually(t, "the frame reached "+f.d.ID, func() bool { return len(f.frames(tunnel.KindMachineLost)) == 1 })
		if fr := f.frames(tunnel.KindMachineLost)[0]; fr.Machine != "x" || string(fr.Body) != "why" || fr.Id != "" {
			t.Fatalf("frame at %s = %v", f.d.ID, fr)
		}
	}
	if n := len(waiting.frames(tunnel.KindMachineLost)); n != 0 {
		t.Fatalf("a computer that took no mirror was told %d frames", n)
	}
}

func TestOwnerAsksTheRunningComputersAndRemembersAYes(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	no, yes := ready(t, s, "no"), ready(t, s, "yes")
	no.answers(func(*pb.HostFrame) ([]byte, error) { return []byte("no"), nil })
	yes.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if string(fr.Body) == "thread:t1" {
			return []byte("yes"), nil
		}
		return []byte("no"), nil
	})
	for range 3 {
		if got := s.Owner(t.Context(), "thread", "t1"); got != "yes" {
			t.Fatalf("owner = %q, want the computer that said yes", got)
		}
	}
	if n := len(yes.frames(tunnel.KindOwns)); n != 1 {
		t.Fatalf("the owner was asked %d times, want once", n)
	}
	asked := len(yes.frames(tunnel.KindOwns))
	for range 2 {
		if got := s.Owner(t.Context(), "thread", "t2"); got != "" {
			t.Fatalf("owner of a thread nobody holds = %q", got)
		}
	}
	if n := len(yes.frames(tunnel.KindOwns)) - asked; n != 2 {
		t.Fatalf("a thread nobody holds yet was asked about %d times, want each time", n)
	}
}

func TestOwnerOfNothingIsNobody(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	f.answers(func(*pb.HostFrame) ([]byte, error) { return []byte("yes"), nil })
	for _, c := range [][2]string{{"thread", ""}, {"project", ""}, {"no-such-kind", "x1"}, {"", "x1"}} {
		if got := s.Owner(t.Context(), c[0], c[1]); got != "" {
			t.Errorf("Owner(%q, %q) = %q, want nobody", c[0], c[1], got)
		}
	}
	if n := len(f.frames(tunnel.KindOwns)); n != 0 {
		t.Fatalf("the computer was asked %d times about things that cannot be", n)
	}
}

func TestStreamOwnerFollowsTheProjectOrThreadTheStreamIsOf(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	s.Moved("p1", "home")
	s.remember("thread", "t1", "other")
	cases := map[string]string{
		"chat:p1": "home", "files:p1": "home", "schedules:p1": "home", "thread:t1": "other",
		"inbox": "", "projects": "", "fleet:p1": "", "chat:": "", ":p1": "", "": "",
	}
	for stream, want := range cases {
		if got := s.StreamOwner(t.Context(), stream); got != want {
			t.Errorf("StreamOwner(%q) = %q, want %q", stream, got, want)
		}
	}
}

func TestSideSendsTheCallAndReadsTheReply(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		var c tunnel.SideCall
		if fr.Kind != tunnel.KindSideCall || json.Unmarshal(fr.Body, &c) != nil {
			return nil, wire.Errf("bad_request", "not a side call")
		}
		switch c.Op {
		case tunnel.SideMachineRuns:
			return json.Marshal(tunnel.SideReply{Runs: len(c.Machine), LastMs: 77})
		case "garbled":
			return []byte("{not json"), nil
		}
		return nil, wire.Errf("not_found", "no such thread")
	})
	got, err := s.Side(t.Context(), "m1", tunnel.SideCall{Op: tunnel.SideMachineRuns, Machine: "abc"})
	if err != nil || got.Runs != 3 || got.LastMs != 77 {
		t.Fatalf("reply = %+v, %v", got, err)
	}
	_, err = s.Side(t.Context(), "m1", tunnel.SideCall{Op: "garbled"})
	_ = wantCode(t, err, "internal")
	_, err = s.Side(t.Context(), "m1", tunnel.SideCall{Op: tunnel.SideThread, Thread: "t9"})
	_ = wantCode(t, err, "not_found")
}
