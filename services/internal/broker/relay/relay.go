// Package relay passes an app's call to the computer that hosts a project and returns its answer (ADR 0007). The
// broker checks who asks, signs a token that computer can check, and stores neither the call nor the answer.
package relay

import (
	"context"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/relaytoken"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// Signer signs relay tokens with the key every paired computer can check (the broker CA).
type Signer interface {
	RelayToken(c relaytoken.Claims) (string, error)
}

// Service is the relay.
type Service struct {
	q       *store.Queries
	signer  Signer
	online  *computers.Online
	timeout time.Duration
	// Home is the computer that holds a project the broker's records do not; set once, at start.
	Home func(ctx context.Context, project string) string

	mu      sync.Mutex
	waiting map[string]waiter
}

// waiter is one call on its way: the computer that was asked, and where its answer goes.
type waiter struct {
	machine string
	answer  chan *pb.RelayReply
}

// New makes the relay. A computer has timeout to answer (15 s when zero).
func New(q *store.Queries, signer Signer, online *computers.Online, timeout time.Duration) *Service {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Service{q: q, signer: signer, online: online, timeout: timeout, waiting: map[string]waiter{}}
}

// Call passes one call to the project's computer and waits for its answer. It is unavailable (reason no_host, away
// or timeout) when there is no computer to ask or it does not answer.
func (s *Service) Call(ctx context.Context, user string, call *pb.RelayCall) (*pb.RelayResult, error) {
	if call.GetCall() == nil {
		return nil, wire.Errf("bad_request", "nothing to ask")
	}
	if _, passed := call.GetCall().(*pb.RelayCall_Request); passed {
		// The broker passes an app's own requests on; an app does not wrap them itself.
		return nil, wire.Errf("forbidden", "an app sends the request itself")
	}
	pr, err := s.q.GetProject(ctx, call.Project)
	if err != nil {
		// Not in the broker's records: the computer that holds the project answers for it.
		if s.Home != nil {
			if machine := s.Home(ctx, call.Project); machine != "" {
				return s.To(ctx, user, machine, call.Project, call)
			}
		}
		return nil, wire.Errf("not_found", "no such project")
	}
	if pr.CoordinatorMachine == "" {
		return nil, &wire.Error{Code: "unavailable", Message: "the project has no computer yet", Reason: "no_host"}
	}
	return s.To(ctx, user, pr.CoordinatorMachine, pr.ID, call)
}

// Ask passes an app's own request about a project to the computer that holds the project's records, and returns
// that computer's response.
func (s *Service) Ask(ctx context.Context, user, name, machine, project string, req *pb.Request) (*pb.Response, error) {
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	res, err := s.To(ctx, user, machine, project, &pb.RelayCall{Project: project, UserName: name, Call: &pb.RelayCall_Request{Request: body}})
	if err != nil {
		return nil, err
	}
	out := &pb.Response{}
	if err := proto.Unmarshal(res.GetResponse(), out); err != nil {
		return nil, wire.Errf("internal", "the project's computer sent an answer that does not parse")
	}
	return out, nil
}

// Await reports whether a computer is connected, waiting until ctx ends for one that is not yet.
func (s *Service) Await(ctx context.Context, machine string) bool {
	return s.online.Wait(ctx, machine) != nil
}

// To sends one call to a computer with a token for it and waits for the answer.
func (s *Service) To(ctx context.Context, user, machine, project string, call *pb.RelayCall) (*pb.RelayResult, error) {
	d := s.online.Get(machine)
	if d == nil {
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
	}
	body, err := proto.Marshal(call)
	if err != nil {
		return nil, err
	}
	id := ids.New("rl")
	token, err := s.signer.RelayToken(relaytoken.Claims{
		ID: id, User: user, Machine: d.ID, Project: project, Sum: relaytoken.Sum(body), ExpMs: time.Now().Add(relaytoken.Life).UnixMilli(),
	})
	if err != nil {
		return nil, &wire.Error{Code: "unavailable", Message: "the broker could not sign the call for the project's computer", Reason: "signer"}
	}
	w := waiter{machine: d.ID, answer: make(chan *pb.RelayReply, 1)}
	s.mu.Lock()
	s.waiting[id] = w
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
	}()
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RelayRequest{RelayRequest: &pb.RelayRequest{Id: id, Token: token, Call: body}}}); err != nil {
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
	}
	t := time.NewTimer(s.timeout)
	defer t.Stop()
	select {
	case r := <-w.answer:
		if r.ErrorCode != "" {
			return nil, wire.Errf(r.ErrorCode, "%s", r.ErrorMessage)
		}
		if r.Result == nil {
			return nil, wire.Errf("internal", "the project's computer sent no answer")
		}
		return r.Result, nil
	case <-t.C:
		return nil, &wire.Error{Code: "unavailable", Message: "the project's computer did not answer", Reason: "timeout"}
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Reply takes a computer's answer. Only the computer that was asked may answer, and once.
func (s *Service) Reply(machine string, r *pb.RelayReply) error {
	s.mu.Lock()
	w, ok := s.waiting[r.Id]
	if ok && w.machine == machine {
		delete(s.waiting, r.Id)
	}
	s.mu.Unlock()
	if !ok {
		// Late, or never asked: nothing waits for it.
		return nil
	}
	if w.machine != machine {
		return wire.Errf("forbidden", "this call was not sent to this computer")
	}
	w.answer <- r
	return nil
}
