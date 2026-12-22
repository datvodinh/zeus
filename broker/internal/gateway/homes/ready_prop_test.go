package homes

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: after a broker restart requests that came before a computer's hello or its first mirror were refused as away.
// Property: a request from the moment a computer is connected to its first mirror is answered by that computer once
// it takes the mirror, and is away only when the computer goes instead.
func TestARequestWaitsForTheFirstMirror(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		f := connect(t, s, fmt.Sprintf("home-%d", n))
		f.answers(func(fr *pb.HostFrame) ([]byte, error) {
			req := &pb.Request{}
			if fr.Kind != tunnel.KindMachineRequest || proto.Unmarshal(fr.Body, req) != nil {
				return nil, wire.Errf("bad_request", "not a request")
			}
			return proto.Marshal(&pb.Response{Id: req.Id})
		})
		says := func() {
			if _, err := f.call(tunnel.KindHello, hello(t, 47)); err != nil {
				t.Errorf("hello: %v", err)
			}
		}
		helloed := rapid.Bool().Draw(rt, "said hello before")
		if helloed {
			says()
		}
		delay := time.Duration(rapid.IntRange(0, 20).Draw(rt, "delay ms")) * time.Millisecond
		goes := rapid.Bool().Draw(rt, "goes instead")
		go func() {
			time.Sleep(delay)
			if goes {
				f.goes()
				return
			}
			if !helloed {
				says()
			}
			s.tookMirror(s.of(f.d), [32]byte{1})
		}()
		res, err := s.FromMachine(t.Context(), f.d.ID, "worker", &pb.Request{Id: "wake.done"})
		if goes {
			if we := (*wire.Error)(nil); !errors.As(err, &we) || we.Reason != "away" {
				rt.Fatalf("a request to a computer that went: %v, %v", res, err)
			}
			return
		}
		if err != nil || res.GetId() != "wake.done" {
			rt.Fatalf("a request before the first mirror: %v, %v", res, err)
		}
	})
}

// Bug: right after a broker restart an approval on a computer that had not taken its first mirror was not found.
// Property: a thing asked about between a computer's hello and its first mirror is found on that computer once it
// takes the mirror, and is nobody's only when the computer goes instead.
func TestAnOwnerIsFoundOnAComputerTakingItsFirstMirror(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		f := connect(t, s, fmt.Sprintf("home-%d", n))
		id := fmt.Sprintf("ap_%d", n)
		f.answers(func(fr *pb.HostFrame) ([]byte, error) {
			if fr.Kind == tunnel.KindOwns && string(fr.Body) == "approval:"+id {
				return []byte("yes"), nil
			}
			return []byte("no"), nil
		})
		if _, err := f.call(tunnel.KindHello, hello(t, 47)); err != nil {
			rt.Fatalf("hello: %v", err)
		}
		delay := time.Duration(rapid.IntRange(0, 20).Draw(rt, "delay ms")) * time.Millisecond
		goes := rapid.Bool().Draw(rt, "goes instead")
		go func() {
			time.Sleep(delay)
			if goes {
				f.goes()
				return
			}
			s.tookMirror(s.of(f.d), [32]byte{1})
		}()
		got := s.Owner(t.Context(), "approval", id)
		if want := map[bool]string{true: "", false: f.d.ID}[goes]; got != want {
			rt.Fatalf("owner of %s = %q, want %q (computer goes: %v)", id, got, want, goes)
		}
	})
}
