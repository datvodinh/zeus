package standby

import (
	"context"
	"time"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
)

// removedStep is what becomes of a project whose computer was removed.
type removedStep int

const (
	// removedWaits: it stays listed away. Its standby is not here to say whether it keeps a copy, or keeps one on a
	// newer schema than its records and updates first.
	removedWaits removedStep = iota
	// removedTakes: its standby keeps a copy it can open and runs the project from now on.
	removedTakes
	// removedRestores: it stays listed away and the apps offer Restore To, from its backup.
	removedRestores
	// removedLost: nothing of it is kept anywhere; it is listed away, read only, until it is archived (D5).
	removedLost
)

// removedNext is the step for p, whose computer was removed. removed are the removed computers, kept the copies
// each running computer listed this pass, schemas their records' schemas, and backed whether a backup is kept.
func removedNext(p homes.Held, removed map[string]string, kept map[string]map[string]tunnel.CopyBegin, schemas map[string]int64, backed bool) removedStep {
	_, standbyGone := removed[p.Standby]
	if p.Standby != "" && p.Standby != p.Machine && !standbyGone {
		list, listed := kept[p.Standby]
		if c, has := list[p.Project]; has {
			if schema, known := schemas[p.Standby]; known && c.Schema <= schema {
				return removedTakes
			}
			return removedWaits
		}
		if !listed && !backed {
			return removedWaits
		}
	}
	if backed {
		return removedRestores
	}
	return removedLost
}

// ComputerRemoved hands on the projects of a computer you just removed, without waiting for the next pass: each is
// taken over by a standby with a copy, left away for a restore, or listed as lost with it.
func (s *Service) ComputerRemoved(ctx context.Context) {
	select {
	case s.going <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-s.going }()
	s.pass(ctx)
}

// removedProjects takes the step of each project whose computer was removed, and has the standby that runs a
// project for a removed computer keep it. A removed computer is never online again, so no wait applies.
func (s *Service) removedProjects(ctx context.Context, held []homes.Held, kept map[string]map[string]tunnel.CopyBegin) map[string]string {
	removed, err := s.homes.RemovedComputers(ctx)
	if err != nil || len(removed) == 0 {
		return removed
	}
	schemas := s.homes.Schemas()
	for _, p := range held {
		if _, gone := removed[p.StandbyFor]; gone && p.Machine == p.Coordinator && s.homes.Running(p.Machine) && time.Now().After(s.later[p.Project]) {
			s.later[p.Project] = time.Now().Add(retryAfter)
			if _, err := s.homes.Side(ctx, p.Machine, tunnel.SideCall{Op: tunnel.SideStandbyStays, Machine: p.StandbyFor}); err != nil {
				s.logger.Warn("a project its standby runs for a removed computer still waits for it", "project", p.Project, "machine", p.Machine, "err", err)
			} else {
				s.logger.Info("a project stays on its standby: the computer it was taken for was removed", "project", p.Project, "standby", p.Machine)
			}
		}
		name, gone := removed[p.Machine]
		if !gone {
			continue
		}
		backed := false
		if s.Backed != nil {
			if backed, err = s.Backed(ctx, p.Project); err != nil {
				s.logger.Warn("whether a backup of a removed computer's project is kept is not known: it waits for the next pass", "project", p.Project, "err", err)
				continue
			}
		}
		switch removedNext(p, removed, kept, schemas, backed) {
		case removedTakes:
			if time.Now().Before(s.later[p.Project]) {
				continue
			}
			if err := s.TakeOver(ctx, p, false, 0); err != nil {
				s.later[p.Project] = time.Now().Add(retryAfter)
				s.logger.Warn("standby did not take over the project of a removed computer", "project", p.Project, "standby", p.Standby, "err", err)
				continue
			}
			s.logger.Info("standby took over the project of a removed computer", "project", p.Project, "standby", p.Standby, "removed", p.Machine)
		case removedLost:
			s.homes.Lost(ctx, p.Project, name)
		case removedWaits, removedRestores:
		}
	}
	// A takeover or a restore wrote an aside down for the removed computer, which it would only read at its hello.
	if err := s.homes.ForgetRemoved(ctx); err != nil {
		s.logger.Warn("what was written down for the removed computers is still there", "err", err)
	}
	return removed
}
