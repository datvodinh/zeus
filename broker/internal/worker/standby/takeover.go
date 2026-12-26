package standby

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// takeovers has a standby run each project whose computer (not a removed one) stayed away longer than the standby
// waits, and gives each project on its standby back once its computer is here again. A computer last heard before
// the broker started has the first minute after the start to reconnect (settling).
func (s *Service) takeovers(ctx context.Context, held []homes.Held, kept map[string]map[string]tunnel.CopyBegin, removed map[string]string) {
	schemas := s.homes.Schemas()
	var seen map[string]time.Time
	for _, p := range held {
		if p.StandbyFor != "" {
			// It runs on its standby. The computer it was taken for gets it back once it put its old rows aside, which
			// it does before it is running, and once what was late in them is reported.
			if p.StandbyFor != p.Machine && p.Coordinator == p.Machine && s.homes.Running(p.Machine) && s.homes.Running(p.StandbyFor) && time.Now().After(s.later[p.Project]) && s.reported(ctx, p) {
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
		if _, gone := removed[p.Machine]; gone || s.online(p.Machine) {
			continue
		}
		if seen == nil {
			var err error
			if seen, err = s.clock.LastSeen(ctx); err != nil {
				s.logger.Warn("when computers were last heard is not known: no takeover this pass", "err", err)
				return
			}
		}
		if settling(seen[p.Machine], s.clock.Started, time.Now()) {
			continue
		}
		away := awayFor(seen[p.Machine], s.clock.Before, s.clock.Started, time.Now())
		due, waits := takeoverDue(p, away, s.after, s.later[p.Project], time.Now(), kept, schemas)
		if waits {
			s.logger.Info("standby's copy is on a newer schema than its records: the takeover waits for it to update",
				"project", p.Project, "standby", p.Standby, "copy", kept[p.Standby][p.Project].Schema, "records", schemas[p.Standby])
		}
		if !due {
			continue
		}
		if err := s.TakeOver(ctx, p, true, 0); err != nil {
			s.later[p.Project] = time.Now().Add(retryAfter)
			s.logger.Warn("standby did not take the project over", "project", p.Project, "standby", p.Standby, "err", err)
			continue
		}
		s.logger.Info("standby took the project over", "project", p.Project, "standby", p.Standby, "for", p.Machine, "away", away.String())
	}
}

// reported says whether the computer that a project was taken for keeps none of its rows aside any more. The next time
// it is taken over, the rows set aside then take the place of these.
func (s *Service) reported(ctx context.Context, p homes.Held) bool {
	body, err := s.homes.Ask(ctx, p.StandbyFor, &pb.HostFrame{Kind: tunnel.KindLateList})
	var left []string
	return err == nil && json.Unmarshal(body, &left) == nil && !slices.Contains(left, p.Project)
}

// errBack is why a project is not taken: its computer is here again.
var errBack = wire.Errf("failed_precondition", "the project's machine is connected again")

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
