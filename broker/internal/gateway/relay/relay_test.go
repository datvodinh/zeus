package relay

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/relaytoken"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// signer is the CA as the relay sees it: it keeps the claims it was asked to sign.
type signer struct {
	mu     sync.Mutex
	err    error
	claims []relaytoken.Claims
}

func (s *signer) RelayToken(c relaytoken.Claims) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return "", s.err
	}
	s.claims = append(s.claims, c)
	return "token-for-" + c.ID, nil
}

// link is a computer's socket: on is called with each relayed call, on the pushing goroutine.
type link struct {
	err error
	on  func(*pb.RelayRequest)
}

func (l *link) Push(_ context.Context, ev *pb.Event) error {
	if l.err != nil {
		return l.err
	}
	if l.on != nil {
		l.on(ev.GetRelayRequest())
	}
	return nil
}

func (*link) Close(string) {}

func answered(b []byte) *pb.RelayResult {
	return &pb.RelayResult{Result: &pb.RelayResult_Response{Response: b}}
}

func hostInfo() *pb.RelayCall {
	return &pb.RelayCall{Project: "p_1", Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}}
}

func wantErr(t *testing.T, err error, code, reason string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("err = %v, want a wire error %s", err, code)
	}
	if we.Code != code || we.Reason != reason {
		t.Fatalf("err = %s (reason %q), want %s (reason %q)", we.Code, we.Reason, code, reason)
	}
}

// answering makes a relay with one connected computer, m_1, that answers each call with reply(request).
func answering(t *testing.T, timeout time.Duration, reply func(*pb.RelayRequest) *pb.RelayReply) *Service {
	t.Helper()
	online := computers.NewOnline()
	s := New(&signer{}, online, timeout)
	l := &link{}
	l.on = func(r *pb.RelayRequest) {
		if out := reply(r); out != nil {
			if err := s.Reply("m_1", out); err != nil {
				t.Errorf("Reply: %v", err)
			}
		}
	}
	online.Add(computers.NewMachine("m_1", "one", l))
	return s
}

func TestCallRefusesWhatAnAppMayNotSend(t *testing.T) {
	t.Parallel()
	s := New(&signer{}, computers.NewOnline(), 0)
	_, err := s.Call(context.Background(), "u_1", &pb.RelayCall{Project: "p_1"})
	wantErr(t, err, "bad_request", "")
	_, err = s.Call(context.Background(), "u_1", &pb.RelayCall{Project: "p_1", Call: &pb.RelayCall_Request{Request: []byte("x")}})
	wantErr(t, err, "forbidden", "")
}

func TestToRefusals(t *testing.T) {
	t.Parallel()
	t.Run("the computer is not connected", func(t *testing.T) {
		t.Parallel()
		s := New(&signer{}, computers.NewOnline(), time.Minute)
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "unavailable", "away")
	})
	t.Run("the broker cannot sign", func(t *testing.T) {
		t.Parallel()
		online := computers.NewOnline()
		pushed := false
		online.Add(computers.NewMachine("m_1", "one", &link{on: func(*pb.RelayRequest) { pushed = true }}))
		s := New(&signer{err: errors.New("sealed")}, online, time.Minute)
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "unavailable", "signer")
		if pushed {
			t.Error("an unsigned call was sent")
		}
	})
	t.Run("the socket fails", func(t *testing.T) {
		t.Parallel()
		online := computers.NewOnline()
		online.Add(computers.NewMachine("m_1", "one", &link{err: errors.New("closed")}))
		s := New(&signer{}, online, time.Minute)
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "unavailable", "away")
	})
	t.Run("the computer answers with an error", func(t *testing.T) {
		t.Parallel()
		s := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
			return &pb.RelayReply{Id: r.Id, ErrorCode: "not_found", ErrorMessage: "no such file", Result: &pb.RelayResult{}}
		})
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "not_found", "")
		if err.Error() != "not_found: no such file" {
			t.Errorf("err = %q", err)
		}
	})
	t.Run("the computer answers with nothing", func(t *testing.T) {
		t.Parallel()
		s := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply { return &pb.RelayReply{Id: r.Id} })
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "internal", "")
	})
	t.Run("the computer does not answer in time", func(t *testing.T) {
		t.Parallel()
		s := answering(t, 20*time.Millisecond, func(*pb.RelayRequest) *pb.RelayReply { return nil })
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "unavailable", "timeout")
	})
	t.Run("the asker gives up", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		s := answering(t, time.Minute, func(*pb.RelayRequest) *pb.RelayReply {
			cancel()
			return nil
		})
		if _, err := s.To(ctx, "u_1", "m_1", "p_1", hostInfo()); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	})
}

func TestAskRefusals(t *testing.T) {
	t.Parallel()
	req := &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}}
	t.Run("an answer that does not parse", func(t *testing.T) {
		t.Parallel()
		s := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
			return &pb.RelayReply{Id: r.Id, Result: answered([]byte{0xff, 0xff, 0xff})}
		})
		_, err := s.Ask(context.Background(), "u_1", "Ada", "m_1", "p_1", req)
		wantErr(t, err, "internal", "")
	})
	t.Run("the computer's own refusal", func(t *testing.T) {
		t.Parallel()
		s := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
			return &pb.RelayReply{Id: r.Id, ErrorCode: "forbidden", ErrorMessage: "not yours"}
		})
		_, err := s.Ask(context.Background(), "u_1", "Ada", "m_1", "p_1", req)
		wantErr(t, err, "forbidden", "")
	})
	t.Run("the computer is away", func(t *testing.T) {
		t.Parallel()
		s := New(&signer{}, computers.NewOnline(), time.Minute)
		_, err := s.Ask(context.Background(), "u_1", "Ada", "m_1", "p_1", req)
		wantErr(t, err, "unavailable", "away")
	})
}

func TestConcurrentCallsGetTheirOwnAnswers(t *testing.T) {
	t.Parallel()
	s := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
		call := &pb.RelayCall{}
		_ = proto.Unmarshal(r.Call, call)
		return &pb.RelayReply{Id: r.Id, Result: answered([]byte(call.Project))}
	})
	var wg sync.WaitGroup
	for _, project := range []string{"p_a", "p_b", "p_c", "p_d", "p_e", "p_f"} {
		wg.Go(func() {
			res, err := s.To(context.Background(), "u_1", "m_1", project, &pb.RelayCall{Project: project, Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}})
			if err != nil || string(res.GetResponse()) != project {
				t.Errorf("%s got %q (%v)", project, res.GetResponse(), err)
			}
		})
	}
	wg.Wait()
}
