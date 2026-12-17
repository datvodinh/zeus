package homes

import (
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
