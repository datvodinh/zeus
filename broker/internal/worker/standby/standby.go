// Package standby keeps a copy of each project on its standby computer: whenever a project changed, the
// broker has the computer that holds it give a snapshot and the standby keep it, sealed and apart from its records.
package standby

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/homes/clock"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// Service copies projects to their standbys, one at a time.
type Service struct {
	homes *homes.Service
	// every is how often a project that keeps changing is copied again.
	every time.Duration
	// after is how long a project's computer stays away before its standby takes the project over, counted from
	// when the broker last heard it, across broker restarts (clock).
	after time.Duration
	clock *clock.Clock
	// online says whether a computer is connected; open has a connected computer open its records.
	online func(machine string) bool
	open   func(ctx context.Context, machine string)
	logger *slog.Logger
	// going is taken while a pass runs; next is when the following one may start, and later holds back a project
	// that could not be copied or a computer that was just asked to open its records.
	going chan struct{}
	next  time.Time
	later map[string]time.Time
	// Gone says a project was deleted: a copy of it is dropped wherever it is kept. Backed says a backup of it is
	// kept, which a project of a removed computer can be restored from. Both are set once, before the first pass.
	Gone   func(ctx context.Context, project string) bool
	Backed func(ctx context.Context, project string) (bool, error)
}

func New(h *homes.Service, c *clock.Clock, every, after time.Duration, online func(string) bool, open func(context.Context, string), logger *slog.Logger) *Service {
	return &Service{homes: h, clock: c, every: every, after: after, online: online, open: open, logger: logger, going: make(chan struct{}, 1), later: map[string]time.Time{}}
}

// retryAfter is how long a project that could not be copied, or a computer asked to open its records, is left alone.
const retryAfter = 20 * time.Second

// Pass brings every standby's copy up to its project, where both computers are connected, and removes the copies a
// computer keeps of projects it is no longer the standby of, or that are gone. A pass that comes too soon after the
// last, or finds one still running, does nothing.
func (s *Service) Pass(ctx context.Context) {
	select {
	case s.going <- struct{}{}:
	default:
		return
	}
	defer func() { <-s.going }()
	if time.Now().Before(s.next) {
		return
	}
	s.pass(ctx)
}

// pass is one pass; the caller holds going.
func (s *Service) pass(ctx context.Context) {
	s.next = time.Now().Add(min(s.every, max(s.after/4, time.Second)))
	held := s.homes.HeldProjects(ctx)
	kept := map[string]map[string]tunnel.CopyBegin{}
	for _, m := range s.homes.RunningHomes() {
		body, err := s.homes.Ask(ctx, m, &pb.HostFrame{Kind: tunnel.KindCopyList})
		list := map[string]tunnel.CopyBegin{}
		if err != nil || json.Unmarshal(body, &list) != nil {
			continue
		}
		kept[m] = list
	}
	s.dropGone(ctx, kept)
	s.takeovers(ctx, held, kept, s.removedProjects(ctx, held, kept))
	schemas := s.homes.Schemas()
	for _, p := range held {
		// A computer drops the copy of a project it is not the standby of any more.
		for m, list := range kept {
			if _, has := list[p.Project]; has && m != p.Standby {
				if _, err := s.homes.Ask(ctx, m, &pb.HostFrame{Kind: tunnel.KindCopyDrop, Body: []byte(p.Project)}); err == nil {
					s.logger.Info("standby copy removed", "project", p.Project, "machine", m)
				}
			}
		}
		list, running := kept[p.Standby]
		st := copyState{
			machineRunning: s.homes.Running(p.Machine), standbyOnline: s.online(p.Standby), standbyRunning: running,
			projectLater: s.later[p.Project], standbyLater: s.later[p.Standby],
		}
		step := nextCopy(p, st, time.Now())
		if step == copyOpen {
			s.later[p.Standby] = time.Now().Add(retryAfter)
			s.open(ctx, p.Standby)
		}
		if step != copyCheck {
			continue
		}
		mark, err := s.homes.Ask(ctx, p.Machine, &pb.HostFrame{Kind: tunnel.KindCopyMark, Body: []byte(p.Project)})
		if err != nil || !copyStale(string(mark), list[p.Project], schemas[p.Machine], schemas[p.Standby]) {
			continue
		}
		done, free := s.homes.Give(p.Machine)
		if !free {
			continue
		}
		start := time.Now()
		err = s.copy(ctx, p.Project, p.Machine, p.Standby)
		done()
		if err != nil {
			s.later[p.Project] = time.Now().Add(retryAfter)
			s.logger.Warn("project not copied to its standby", "project", p.Project, "standby", p.Standby, "err", err)
			continue
		}
		// A copy is the whole project each time: one that took long is not made again right away.
		took := time.Since(start)
		s.later[p.Project] = time.Now().Add(10 * took)
		s.logger.Info("project copied to its standby", "project", p.Project, "standby", p.Standby, "took", took.String())
	}
}

// dropGone has each computer drop the copies it keeps of projects that are gone: deleted (a daemon that knows
// ProjectForget did already, and an older one learns it here), or in no place at all. When the places cannot be
// read, only the deleted ones go.
func (s *Service) dropGone(ctx context.Context, kept map[string]map[string]tunnel.CopyBegin) {
	known, err := s.homes.Known(ctx)
	for m, list := range kept {
		for p := range list {
			deleted := s.Gone != nil && s.Gone(ctx, p)
			if !dropCopy(deleted, err == nil, known[p]) {
				continue
			}
			if _, err := s.homes.Ask(ctx, m, &pb.HostFrame{Kind: tunnel.KindCopyDrop, Body: []byte(p)}); err == nil {
				delete(list, p)
				s.logger.Info("a standby copy of a project that is gone removed", "project", p, "machine", m, "deleted", deleted)
			}
		}
	}
}

// copy has the computer that holds a project give a snapshot of it, piece by piece, and the standby keep it.
func (s *Service) copy(ctx context.Context, project, from, to string) (err error) {
	ask := func(machine, kind string, body []byte) ([]byte, error) {
		return s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Body: body}, time.Minute)
	}
	tell := func(machine, kind string) {
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		_, _ = s.homes.Ask(actx, machine, &pb.HostFrame{Kind: kind, Body: []byte(project)})
	}
	mark, err := ask(from, tunnel.KindCopyOutBegin, []byte(project))
	if err != nil {
		return err
	}
	// The snapshot is only read: the computer lets it go whether the copy was kept or not.
	defer tell(from, tunnel.KindMoveOutAbort)
	begin, _ := json.Marshal(tunnel.CopyBegin{Project: project, Schema: s.homes.Schemas()[from], Mark: string(mark), From: from})
	if _, err := ask(to, tunnel.KindCopyBegin, begin); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tell(to, tunnel.KindCopyAbort)
		}
	}()
	for {
		body, err := ask(from, tunnel.KindMoveOutNext, []byte(project))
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
		if _, err := ask(to, tunnel.KindCopyPiece, body); err != nil {
			return err
		}
	}
	_, err = ask(to, tunnel.KindCopyCommit, []byte(project))
	return err
}
