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

func (s *signer) last(t *testing.T) relaytoken.Claims {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.claims) == 0 {
		t.Fatal("nothing was signed")
	}
	return s.claims[len(s.claims)-1]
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
func answering(t *testing.T, timeout time.Duration, reply func(*pb.RelayRequest) *pb.RelayReply) (*Service, *signer) {
	t.Helper()
	sg := &signer{}
	online := computers.NewOnline()
	s := New(sg, online, timeout)
	l := &link{}
	l.on = func(r *pb.RelayRequest) {
		if out := reply(r); out != nil {
			if err := s.Reply("m_1", out); err != nil {
				t.Errorf("Reply: %v", err)
			}
		}
	}
	online.Add(computers.NewMachine("m_1", "one", l))
	return s, sg
}

func TestCallRefusesWhatAnAppMayNotSend(t *testing.T) {
	t.Parallel()
	s := New(&signer{}, computers.NewOnline(), 0)
	_, err := s.Call(context.Background(), "u_1", &pb.RelayCall{Project: "p_1"})
	wantErr(t, err, "bad_request", "")
	_, err = s.Call(context.Background(), "u_1", &pb.RelayCall{Project: "p_1", Call: &pb.RelayCall_Request{Request: []byte("x")}})
	wantErr(t, err, "forbidden", "")
}

// The broker holds no project: a call goes to the computer that holds the project's records, and a project no
// computer holds is not found.
func TestCallGoesToTheProjectsComputer(t *testing.T) {
	t.Parallel()
	s := New(&signer{}, computers.NewOnline(), 0)
	call := &pb.RelayCall{Project: "p_1", Call: &pb.RelayCall_HostInfo{HostInfo: &pb.HostInfoGet{}}}
	_, err := s.Call(context.Background(), "u_1", call)
	wantErr(t, err, "not_found", "")
	s.Home = func(_ context.Context, project string) string { return map[string]string{"p_1": "m_1"}[project] }
	_, err = s.Call(context.Background(), "u_1", call)
	wantErr(t, err, "unavailable", "away")
}

func TestToReturnsTheComputersAnswer(t *testing.T) {
	t.Parallel()
	var got *pb.RelayRequest
	want := answered([]byte("answer"))
	s, sg := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
		got = r
		return &pb.RelayReply{Id: r.Id, Result: want}
	})
	call := hostInfo()
	res, err := s.To(context.Background(), "u_1", "m_1", "p_1", call)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(res, want) {
		t.Errorf("result = %v, want %v", res, want)
	}
	sent := &pb.RelayCall{}
	if err := proto.Unmarshal(got.Call, sent); err != nil || !proto.Equal(sent, call) {
		t.Errorf("the computer got %v (%v), want the call as it was made", sent, err)
	}
	c := sg.last(t)
	if c.ID != got.Id || c.User != "u_1" || c.Machine != "m_1" || c.Project != "p_1" {
		t.Errorf("claims = %+v, want this call's id, user, computer and project", c)
	}
	if c.Sum != relaytoken.Sum(got.Call) {
		t.Error("the token is not for the bytes that were sent")
	}
	if left := time.Until(time.UnixMilli(c.ExpMs)); left <= 0 || left > relaytoken.Life {
		t.Errorf("the token runs out in %v, want within %v", left, relaytoken.Life)
	}
	if got.Token != "token-for-"+got.Id {
		t.Errorf("token = %q, want the signer's", got.Token)
	}
}

func TestToEachCallHasItsOwnID(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
		seen[r.Id] = true
		return &pb.RelayReply{Id: r.Id, Result: &pb.RelayResult{}}
	})
	for range 20 {
		if _, err := s.To(context.Background(), "u_1", "m_1", "", hostInfo()); err != nil {
			t.Fatal(err)
		}
	}
	if len(seen) != 20 {
		t.Errorf("%d ids for 20 calls", len(seen))
	}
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
		s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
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
		s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply { return &pb.RelayReply{Id: r.Id} })
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "internal", "")
	})
	t.Run("the computer does not answer in time", func(t *testing.T) {
		t.Parallel()
		s, _ := answering(t, 20*time.Millisecond, func(*pb.RelayRequest) *pb.RelayReply { return nil })
		_, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
		wantErr(t, err, "unavailable", "timeout")
	})
	t.Run("the asker gives up", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		s, _ := answering(t, time.Minute, func(*pb.RelayRequest) *pb.RelayReply {
			cancel()
			return nil
		})
		if _, err := s.To(ctx, "u_1", "m_1", "p_1", hostInfo()); !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	})
}

func TestReplyOnlyFromTheComputerThatWasAskedAndOnce(t *testing.T) {
	t.Parallel()
	sg := &signer{}
	online := computers.NewOnline()
	s := New(sg, online, time.Minute)
	var wrong, second, stranger error
	online.Add(computers.NewMachine("m_1", "one", &link{on: func(r *pb.RelayRequest) {
		wrong = s.Reply("m_2", &pb.RelayReply{Id: r.Id, Result: answered([]byte("forged"))})
		_ = s.Reply("m_1", &pb.RelayReply{Id: r.Id, Result: answered([]byte("real"))})
		second = s.Reply("m_1", &pb.RelayReply{Id: r.Id, Result: answered([]byte("again"))})
		stranger = s.Reply("m_2", &pb.RelayReply{Id: r.Id})
	}}))
	res, err := s.To(context.Background(), "u_1", "m_1", "p_1", hostInfo())
	if err != nil {
		t.Fatal(err)
	}
	if string(res.GetResponse()) != "real" {
		t.Errorf("answer = %q, want the asked computer's first", res.GetResponse())
	}
	wantErr(t, wrong, "forbidden", "")
	if second != nil || stranger != nil {
		t.Errorf("answers after the first: %v, %v; want them dropped without an error", second, stranger)
	}
}

func TestReplyToNothingIsDropped(t *testing.T) {
	t.Parallel()
	s := New(&signer{}, computers.NewOnline(), time.Minute)
	if err := s.Reply("m_1", &pb.RelayReply{Id: "rl_never", Result: &pb.RelayResult{}}); err != nil {
		t.Errorf("err = %v, want nil for an answer nothing waits for", err)
	}
	if err := s.Reply("m_1", &pb.RelayReply{}); err != nil {
		t.Errorf("err = %v, want nil for an answer with no id", err)
	}
}

func TestAskPassesTheRequestAndParsesTheResponse(t *testing.T) {
	t.Parallel()
	var call *pb.RelayCall
	answer := &pb.Response{Id: "r7", Ok: true, Result: &pb.Response_Projects{Projects: &pb.Projects{Projects: []*pb.Project{{Id: "p_9"}}}}}
	s, sg := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
		call = &pb.RelayCall{}
		if err := proto.Unmarshal(r.Call, call); err != nil {
			t.Errorf("the call does not parse: %v", err)
		}
		b, _ := proto.Marshal(answer)
		return &pb.RelayReply{Id: r.Id, Result: answered(b)}
	})
	req := &pb.Request{Id: "r7", Method: "project.list", Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: true}}}
	res, err := s.Ask(context.Background(), "u_1", "Ada", "m_1", "p_1", req)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(res, answer) {
		t.Errorf("response = %v, want %v", res, answer)
	}
	if call.Project != "p_1" || call.UserName != "Ada" {
		t.Errorf("call = project %q, user name %q", call.Project, call.UserName)
	}
	inner := &pb.Request{}
	if err := proto.Unmarshal(call.GetRequest(), inner); err != nil || !proto.Equal(inner, req) {
		t.Errorf("the computer got %v (%v), want the app's request", inner, err)
	}
	if c := sg.last(t); c.User != "u_1" || c.Project != "p_1" {
		t.Errorf("claims = %+v", c)
	}
}

func TestAskRefusals(t *testing.T) {
	t.Parallel()
	req := &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}}
	t.Run("an answer that does not parse", func(t *testing.T) {
		t.Parallel()
		s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
			return &pb.RelayReply{Id: r.Id, Result: answered([]byte{0xff, 0xff, 0xff})}
		})
		_, err := s.Ask(context.Background(), "u_1", "Ada", "m_1", "p_1", req)
		wantErr(t, err, "internal", "")
	})
	t.Run("the computer's own refusal", func(t *testing.T) {
		t.Parallel()
		s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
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

func TestAwait(t *testing.T) {
	t.Parallel()
	online := computers.NewOnline()
	s := New(&signer{}, online, time.Minute)
	online.Add(computers.NewMachine("m_1", "one", &link{}))
	if !s.Await(context.Background(), "m_1") {
		t.Error("a connected computer is not here")
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if s.Await(gone, "m_2") {
		t.Error("a computer that never came is here")
	}
	came := make(chan bool, 1)
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	go func() { came <- s.Await(ctx, "m_3") }()
	online.Add(computers.NewMachine("m_3", "three", &link{}))
	if !<-came {
		t.Error("a computer that connected while it was waited for is not here")
	}
}

func TestConcurrentCallsGetTheirOwnAnswers(t *testing.T) {
	t.Parallel()
	s, _ := answering(t, time.Minute, func(r *pb.RelayRequest) *pb.RelayReply {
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
