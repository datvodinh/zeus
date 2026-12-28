package projects

import (
	"context"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// StandbyOff is what project.update sends to turn a project's standby off (empty keeps the one it has).
const StandbyOff = "none"

// standbyChoice is the standby a project has after an update: the one asked for when it may be one, none when you
// turned it off or moved the coordinator onto it, else the one it had. The standby is a computer that can run a
// coordinator and is not the coordinator's own, so a project with no computer yet has none.
func (s *Service) standbyChoice(ctx context.Context, old store.Project, p *pb.ProjectUpdate) (string, error) {
	on := old.CoordinatorMachine
	if p.CoordinatorMachine != "" {
		on = p.CoordinatorMachine
	}
	switch p.CoordinatorStandby {
	case StandbyOff:
		return "", nil
	case "":
		if old.CoordinatorStandby == on {
			return "", nil
		}
		return old.CoordinatorStandby, nil
	case old.CoordinatorStandby:
		if p.CoordinatorStandby != on {
			return old.CoordinatorStandby, nil
		}
	}
	if on == "" {
		return "", bad("choose the machine that runs the project before the one that steps in")
	}
	if p.CoordinatorStandby == on {
		return "", bad("the standby is another machine than the coordinator's")
	}
	if err := s.host.CheckHost(ctx, p.CoordinatorStandby); err != nil {
		return "", err
	}
	return p.CoordinatorStandby, nil
}
