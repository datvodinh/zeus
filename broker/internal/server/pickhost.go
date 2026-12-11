package server

import (
	"context"

	"example.com/app/project/side"
	"example.com/app/shared/computers"
)

// pickHost is the computer a new project's coordinator runs on when you named none: the first connected computer
// that has the first host's harness, one paired for coordinators before the others, the longest paired first. It is
// the choice the coordinator's first turn would make (chat.hostMachine), made when the project is created so its
// records start on that computer. "" when no computer can.
func (s *Server) pickHost(ctx context.Context) string {
	harnesses := side.HostHarnesses(s.settings(ctx))
	if len(harnesses) == 0 {
		return ""
	}
	ms, err := s.q.ListMachines(ctx)
	if err != nil {
		return ""
	}
	best := ""
	for _, m := range ms {
		if ok, _ := computers.CanHost(m, harnesses[:1]); !ok || !s.online.Is(m.ID) {
			continue
		}
		if best == "" || m.Role == computers.RoleCoordinator {
			best = m.ID
		}
		if m.Role == computers.RoleCoordinator {
			break
		}
	}
	return best
}

// machineName is a computer's name, or "" when it is not one of yours.
func (s *Server) machineName(ctx context.Context, machine string) string {
	m, err := s.q.GetMachine(ctx, machine)
	if err != nil {
		return ""
	}
	return m.Name
}
