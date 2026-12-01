package standby

import (
	"context"
	"encoding/json"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/homes"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
)

// takeovers has a standby run each project whose computer stayed away longer than the standby waits, and has each
// project that runs on its standby go back once the computer it was taken for is here again.
func (s *Service) takeovers(ctx context.Context, held []homes.Held, kept map[string]map[string]tunnel.CopyBegin) {
	schemas := s.homes.Schemas()
	for _, p := range held {
		if p.StandbyFor != "" {
			// It runs on its standby. The computer it was taken for is asked only once it put its old rows aside,
			// which it does before it is running.
			if p.StandbyFor != p.Machine && p.Coordinator == p.Machine && s.homes.Running(p.Machine) && s.homes.Running(p.StandbyFor) && time.Now().After(s.later[p.Project]) {
				s.later[p.Project] = time.Now().Add(retryAfter)
				body, _ := json.Marshal(tunnel.CopyTake{Project: p.Project, Machine: p.Machine, For: p.StandbyFor})
				if _, err := s.homes.Ask(ctx, p.Machine, &pb.HostFrame{Kind: tunnel.KindCopyReturn, Body: body}); err != nil {
					s.logger.Warn("project not given back by its standby", "project", p.Project, "err", err)
				} else {
					s.logger.Info("project goes back from its standby", "project", p.Project, "to", p.StandbyFor)
				}
			}
			continue
		}
		if s.online(p.Machine) {
			delete(s.away, p.Machine)
			continue
		}
		since, was := s.away[p.Machine]
		if !was {
			s.away[p.Machine] = time.Now()
			continue
		}
		if p.Standby == "" || p.Standby == p.Machine || time.Since(since) < s.after || time.Now().Before(s.later[p.Project]) {
			continue
		}
		c, has := kept[p.Standby][p.Project]
		if !has || c.Schema != schemas[p.Standby] {
			continue
		}
		if err := s.TakeOver(ctx, p, true, 0); err != nil {
			s.later[p.Project] = time.Now().Add(retryAfter)
			s.logger.Warn("standby did not take the project over", "project", p.Project, "standby", p.Standby, "err", err)
			continue
		}
		s.logger.Info("standby took the project over", "project", p.Project, "standby", p.Standby, "for", p.Machine, "away", time.Since(since).String())
	}
}

// errBack is why a project is not taken: its computer is here again.
var errBack = wire.Errf("failed_precondition", "the project's computer is connected again")

// TakeOver has the standby open its copy and run the project. What the computer that held it did after that copy
// was made is not in it: that computer puts its rows aside when it is back. With back, the project is taken for
// that computer and returns to it; without (a restore from a backup made at madeMs), it stays.
func (s *Service) TakeOver(ctx context.Context, p homes.Held, back bool, madeMs int64) error {
	// Written down first: if the computer comes back from here on, it sets the project aside before anything is
	// routed to it.
	if err := s.homes.SetAside(ctx, p.Project, p.Machine); err != nil {
		return err
	}
	if s.online(p.Machine) {
		s.homes.ClearAside(ctx, p.Project, p.Machine)
		return errBack
	}
	take := tunnel.CopyTake{Project: p.Project, Machine: p.Standby, For: p.Machine}
	if !back {
		take.For, take.Lost, take.MadeMs = "", p.Machine, madeMs
	}
	body, _ := json.Marshal(take)
	if _, err := s.homes.AskFor(ctx, p.Standby, &pb.HostFrame{Kind: tunnel.KindCopyTake, Body: body}, 10*time.Minute); err != nil {
		// The standby may have taken it and the answer was lost.
		res, oerr := s.homes.Ask(ctx, p.Standby, &pb.HostFrame{Kind: tunnel.KindOwns, Body: []byte("project:" + p.Project)})
		if oerr != nil || string(res) != "yes" {
			if oerr == nil {
				s.homes.ClearAside(ctx, p.Project, p.Machine)
			}
			return err
		}
	}
	if err := s.homes.SetProjectHome(ctx, p.Project, p.Standby); err != nil {
		return err
	}
	s.homes.Moved(p.Project, p.Standby)
	if err := s.homes.Arrived(ctx, p.Standby, p.Project); err != nil {
		s.logger.Warn("a taken project's Inbox not handed over yet", "project", p.Project, "err", err)
	}
	_, _ = s.homes.Side(ctx, p.Standby, tunnel.SideCall{Op: tunnel.SideReplacePaused})
	// It came back in the meantime: it is asked now.
	if err := s.homes.Asides(ctx, p.Machine); err != nil {
		s.logger.Warn("a project its standby took is not set aside yet", "machine", p.Machine, "err", err)
	}
	return nil
}
