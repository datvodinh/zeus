package logins

import (
	"cmp"
	"context"
	"slices"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

const answerWithin = 25 * time.Second

func (s *Service) Start(ctx context.Context, by string, r *pb.SignInStart) error {
	name := s.host.MachineName(ctx, r.Machine)
	d := s.host.Online(r.Machine)
	if d == nil {
		return wire.Errf("unavailable", "%s is offline", cmp.Or(name, "That machine"))
	}
	key := key(r.Machine, r.Harness)
	said := make(chan *pb.LoginReport, 1)
	s.mu.Lock()
	s.asking[key] = append(s.asking[key], said)
	s.mu.Unlock()
	defer s.answered(key, said)
	if err := d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_SignInStart{SignInStart: r}}); err != nil {
		return wire.Errf("unavailable", "%s did not answer", name)
	}
	s.host.Audit(ctx, by, "login.asked", map[string]string{"harness": r.Harness, "machine": r.Machine})
	select {
	case l := <-said:
		if l.Done && !l.Ok {
			return wire.Errf("failed_precondition", "%s", cmp.Or(l.Error, "the sign-in did not start"))
		}
		return nil
	case <-time.After(answerWithin):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func key(machine, harness string) string { return harness + ":" + machine }

// asked says whether someone who pressed Sign In waits for the code.
func (s *Service) asked(machine, harness string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.asking[key(machine, harness)]) > 0
}

func (s *Service) answered(key string, said chan *pb.LoginReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asking[key] = slices.DeleteFunc(s.asking[key], func(c chan *pb.LoginReport) bool { return c == said })
	if len(s.asking[key]) == 0 {
		delete(s.asking, key)
	}
}

func (s *Service) said(machine string, l *pb.LoginReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.asking[key(machine, l.Harness)] {
		select {
		case c <- l:
		default:
		}
	}
}
