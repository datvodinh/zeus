package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// elsewhere carries each project whose records are on one of your computers while another is chosen for its
// coordinator: the records follow the coordinator once both computers are connected and nothing is in flight.
func (m *moves) elsewhere(ctx context.Context) {
	s := m.s
	for _, p := range s.homes.HeldProjects(ctx) {
		if p.Coordinator == "" || p.Coordinator == p.Machine || time.Now().Before(m.later[p.Project]) {
			continue
		}
		if !s.homes.Running(p.Machine) || !s.online.Is(p.Coordinator) {
			continue
		}
		if !s.homes.Running(p.Coordinator) {
			if time.Now().After(m.later[p.Coordinator]) {
				m.later[p.Coordinator] = time.Now().Add(retryAfter)
				m.open(ctx, p.Coordinator)
			}
			continue
		}
		start := time.Now()
		err := m.between(ctx, p.Project, p.Machine, p.Coordinator)
		if errors.Is(err, errInFlight) {
			continue
		}
		m.done(p.Project, p.Coordinator, start, err)
	}
}

// errInFlight says the computer that holds the project has work of it in flight.
var errInFlight = errors.New("the project has work in flight")

// between carries a project from one computer to another: the first holds its rows still and gives them piece by
// piece, the second keeps them, and only then does the first let go.
func (m *moves) between(ctx context.Context, project, from, to string) error {
	s := m.s
	schemas := s.homes.Schemas()
	if schemas[from] != schemas[to] {
		return fmt.Errorf("the records are on schema %d there and %d here", schemas[from], schemas[to])
	}
	ask := func(machine, kind, stream string, body []byte, wait time.Duration) ([]byte, error) {
		return s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Stream: stream, Body: body}, wait)
	}
	tell := func(machine, kind string) {
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		_, _ = s.homes.Ask(actx, machine, &pb.HostFrame{Kind: kind, Body: []byte(project)})
	}
	done, free := s.homes.Give(from)
	if !free {
		return errInFlight
	}
	defer done()
	s.homes.SetMoving(project, true)
	defer s.homes.SetMoving(project, false)
	// The computer that holds the project is asked first: what the other one has is dropped only once this one
	// says the project is with it.
	if _, err := ask(from, tunnel.KindMoveOutBegin, "", []byte(project), time.Minute); err != nil {
		var we *wire.Error
		switch {
		case errors.As(err, &we) && we.Code == "failed_precondition":
			return errInFlight
		case errors.As(err, &we) && we.Code == "not_found":
			// An earlier try got as far as the other computer keeping it, and the answer was lost.
			if res, oerr := ask(to, tunnel.KindOwns, "", []byte("project:"+project), 0); oerr == nil && string(res) == "yes" {
				return m.landed(ctx, project, to)
			}
		}
		return err
	}
	// From here the row says moving, until the project lands or the move is called off.
	s.homes.MoveBegun(ctx, project, nil)
	defer s.homes.MoveEnded(context.WithoutCancel(ctx), project, false, nil)
	begin, _ := json.Marshal(tunnel.MoveBegin{Project: project, Schema: schemas[to]})
	if _, err := ask(to, tunnel.KindMoveBegin, "", begin, 0); err != nil {
		tell(from, tunnel.KindMoveOutAbort)
		return err
	}
	give := func() error {
		for {
			body, err := ask(from, tunnel.KindMoveOutNext, "", []byte(project), time.Minute)
			if err != nil {
				return err
			}
			if len(body) == 0 {
				break
			}
			f := &pb.HostFrame{}
			if err := proto.Unmarshal(body, f); err != nil {
				return err
			}
			if f.Kind != tunnel.KindMoveRows && f.Kind != tunnel.KindMoveBlob && f.Kind != tunnel.KindMoveBlobEnd {
				return fmt.Errorf("a piece of kind %q", f.Kind)
			}
			if _, err := ask(to, f.Kind, f.Stream, f.Body, time.Minute); err != nil {
				return err
			}
		}
		_, err := ask(to, tunnel.KindMoveCommit, "", []byte(project), 2*time.Minute)
		return err
	}
	if err := give(); err != nil {
		tell(to, tunnel.KindMoveAbort)
		tell(from, tunnel.KindMoveOutAbort)
		return err
	}
	if _, err := ask(from, tunnel.KindMoveOutEnd, "", []byte(project), 2*time.Minute); err != nil {
		// Whether the first computer let go is not known, so the second keeps what it has: the next try finds out.
		tell(from, tunnel.KindMoveOutAbort)
		return err
	}
	return m.landed(ctx, project, to)
}

// landed writes down that a project is on a computer now and has that computer send its row.
func (m *moves) landed(ctx context.Context, project, machine string) error {
	if err := m.s.homes.SetProjectHome(ctx, project, machine); err != nil {
		return err
	}
	m.s.homes.MoveEnded(ctx, project, true, nil)
	m.s.homes.Moved(project, machine)
	_, _ = m.s.homes.Ask(ctx, machine, &pb.HostFrame{Kind: tunnel.KindMoveDone, Body: []byte(project)})
	// A thread that was about to be placed on the computer the rows left is placed here.
	_, _ = m.s.homes.Side(ctx, machine, tunnel.SideCall{Op: tunnel.SideReplacePaused})
	return nil
}
