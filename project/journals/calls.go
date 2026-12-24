package journals

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// work is a call that is carried out now, and then what came of it.
type work struct {
	over chan struct{}
	was  *pb.AgentToolResult
	err  error
}

// unknown is what an agent hears of a call that was begun before the project's side was started again.
const unknown = "Nobody knows whether this was done: the app was started again meanwhile. Look before you do it again."

// Call has do carry out a call of one of our tools: once, however often it is sent, and only when the journal has its
// line. Who sends it again gets what came of it. do goes on when the one who sent it is gone.
func (s *Service) Call(ctx context.Context, agent, run, id string, line uint64, do func(context.Context) (string, error)) (*pb.AgentToolResult, error) {
	for {
		if err := s.shown(ctx, agent, run, line); err != nil {
			return nil, err
		}
		w, mine := s.work(agent + "/" + id)
		if mine {
			go func() {
				ctx := context.WithoutCancel(ctx)
				w.was, w.err = s.once(ctx, agent, run, id, line, do)
				s.over(agent+"/"+id, w)
				s.host.Answered(ctx, agent)
			}()
		}
		select {
		case <-w.over:
			// What went wrong for another one, whose run may have been an older one, need not go wrong here.
			if mine || w.err == nil {
				return w.was, w.err
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (s *Service) work(key string) (w *work, mine bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w := s.works[key]; w != nil {
		return w, false
	}
	w = &work{over: make(chan struct{})}
	s.works[key] = w
	return w, true
}

func (s *Service) over(key string, w *work) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.works, key)
	close(w.over)
}

// shown waits until the journal has a call's line. It is an error when another run has the agent.
func (s *Service) shown(ctx context.Context, agent, run string, line uint64) error {
	for {
		next := s.next(agent)
		j, err := s.q.GetJournal(ctx, agent)
		switch {
		case errors.Is(err, pgx.ErrNoRows) || err == nil && j.Run != run:
			return errMoved
		case err != nil:
			return err
		case uint64(j.N) >= line:
			return nil
		}
		select {
		case <-next:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

var (
	errMoved  = wire.Errf("conflict", "another run has the agent now")
	errOther  = wire.Errf("conflict", "its journal is another one than here")
	errNobody = wire.Errf("conflict", "nobody waits for this call any more")
)

func (s *Service) once(ctx context.Context, agent, run, id string, line uint64, do func(context.Context) (string, error)) (*pb.AgentToolResult, error) {
	n, err := s.q.AddCall(ctx, store.AddCallParams{Agent: agent, Run: run, ID: id, Line: int64(line)})
	if err != nil {
		return nil, err
	}
	was := &pb.AgentToolResult{Refused: unknown}
	if n == 0 {
		c, err := s.q.GetCall(ctx, store.GetCallParams{Agent: agent, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNobody
		} else if err != nil {
			return nil, err
		}
		if c.Answer != nil {
			return was, jsonIn.Unmarshal(c.Answer, was)
		}
	} else if text, err := do(ctx); err != nil {
		was = &pb.AgentToolResult{Refused: err.Error()}
	} else {
		was = &pb.AgentToolResult{ResultJson: text}
	}
	b, err := pack(was)
	if err != nil {
		return nil, err
	}
	// Not stored, it would count as one that nobody knows the end of.
	for wait := time.Second; ; wait *= 2 {
		if err = s.q.AnswerCall(ctx, store.AnswerCallParams{Agent: agent, ID: id, Answer: b}); err == nil || wait > time.Minute {
			return was, nil
		}
		time.Sleep(wait)
	}
}
