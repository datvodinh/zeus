// Package late carries what a computer wrote after the copy its standby took over, from its aside file to the
// computer that holds the project now, where it becomes a thread for the coordinator. The broker keeps none of it:
// the computer keeps its aside file until the report arrived.
package late

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// Service carries the reports, one pass at a time.
type Service struct {
	homes *homes.Service
	// name is a computer's name, as the report says it.
	name   func(machine string) string
	logger *slog.Logger
	going  chan struct{}
	next   time.Time
	// later holds back a report that failed, by project and computer.
	later map[string]time.Time
}

func New(h *homes.Service, name func(machine string) string, logger *slog.Logger) *Service {
	return &Service{homes: h, name: name, logger: logger, going: make(chan struct{}, 1), later: map[string]time.Time{}}
}

// retryAfter is how long a report that failed is left alone; every is how often the computers are asked.
const (
	retryAfter = time.Minute
	every      = 5 * time.Second
)

// Pass asks every running computer on a schema that knows the late records which projects it keeps set aside, and
// carries the report of each to the computer that holds that project, where that one knows them too. A pass that
// comes within a few seconds of the last, or finds one still running, does nothing.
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
	s.next = time.Now().Add(every)
	schemas := s.homes.Schemas()
	holder := map[string]string{}
	for _, p := range s.homes.HeldProjects(ctx) {
		holder[p.Project] = p.Machine
	}
	for _, m := range s.homes.RunningHomes() {
		if schemas[m] < tunnel.LateSchema {
			// An older daemon knows no late.* frame: its aside file waits until it updates.
			continue
		}
		body, err := s.homes.Ask(ctx, m, &pb.HostFrame{Kind: tunnel.KindLateList})
		var projects []string
		if err != nil || json.Unmarshal(body, &projects) != nil {
			continue
		}
		for _, p := range projects {
			to, held := holder[p]
			key := p + "|" + m
			if !held || !s.homes.Running(to) || schemas[to] < tunnel.LateSchema || time.Now().Before(s.later[key]) {
				continue
			}
			if err := s.report(ctx, p, m, to); err != nil {
				s.later[key] = time.Now().Add(retryAfter)
				s.logger.Warn("late records not reported yet", "project", p, "from", m, "to", to, "err", err)
				continue
			}
			delete(s.later, key)
		}
	}
}

// report has from build the report of project's late records against the copy to took, carries it to to, and has
// from delete its aside file once to kept it, or once there was nothing late. A lost answer to the commit sends it
// again on a later pass, and to drops a report it has.
func (s *Service) report(ctx context.Context, project, from, to string) error {
	// No move takes the project out of to meanwhile: a move reads it the same way.
	done, free := s.homes.Give(to)
	if !free {
		return nil
	}
	defer done()
	ask := func(machine, kind string, body []byte) ([]byte, error) {
		return s.homes.AskFor(ctx, machine, &pb.HostFrame{Kind: kind, Body: body}, time.Minute)
	}
	hb, _ := json.Marshal(tunnel.LateHeads{Project: project, From: from})
	heads, err := ask(to, tunnel.KindLateHeads, hb)
	if err != nil {
		return fmt.Errorf("where the copy ended: %w", err)
	}
	var took struct {
		TakenMs int64 `json:"taken_ms"`
	}
	if err := json.Unmarshal(heads, &took); err != nil {
		return err
	}
	name := s.name(from)
	ob, _ := json.Marshal(tunnel.LateOut{Project: project, FromName: name, Took: heads})
	sb, err := ask(from, tunnel.KindLateOutBegin, ob)
	if err != nil {
		return err
	}
	defer func() {
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		_, _ = s.homes.Ask(actx, from, &pb.HostFrame{Kind: tunnel.KindLateOutAbort, Body: []byte(project)})
	}()
	var sum tunnel.LateSummary
	if err := json.Unmarshal(sb, &sum); err != nil {
		return err
	}
	if !sum.Empty {
		bb, _ := json.Marshal(tunnel.LateBegin{Project: project, From: from, FromName: name, TakenMs: took.TakenMs})
		have, err := ask(to, tunnel.KindLateBegin, bb)
		if err != nil {
			return err
		}
		if string(have) != "have" {
			if err := s.carry(ctx, project, from, to); err != nil {
				return err
			}
		}
	}
	if _, err := ask(from, tunnel.KindLateOutEnd, []byte(project)); err != nil {
		return err
	}
	s.logger.Info("late records reported", "project", project, "from", from, "to", to, "empty", sum.Empty, "files", sum.Files)
	return nil
}

// carry moves the report's pieces from from to to, and has to keep it.
func (s *Service) carry(ctx context.Context, project, from, to string) error {
	for {
		body, err := s.homes.AskFor(ctx, from, &pb.HostFrame{Kind: tunnel.KindLateOutNext, Body: []byte(project)}, time.Minute)
		if err != nil {
			return err
		}
		if len(body) == 0 {
			break
		}
		if _, err := s.homes.AskFor(ctx, to, &pb.HostFrame{Kind: tunnel.KindLatePiece, Body: body}, time.Minute); err != nil {
			return err
		}
	}
	_, err := s.homes.AskFor(ctx, to, &pb.HostFrame{Kind: tunnel.KindLateCommit, Body: []byte(project)}, time.Minute)
	return err
}
