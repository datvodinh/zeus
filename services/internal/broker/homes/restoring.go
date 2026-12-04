package homes

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
)

// SetRestoring marks a project whose computer is away as being restored from its backup on a computer, and tells
// the apps; an empty machine ends it. A project that runs again says so itself, through the computer it runs on:
// what is told here at the end is for a restore that failed, which leaves the project away.
func (s *Service) SetRestoring(ctx context.Context, project, machine string) {
	s.mu.Lock()
	if s.restoring == nil {
		s.restoring = map[string]string{}
	}
	if machine == "" {
		delete(s.restoring, project)
	} else {
		s.restoring[project] = machine
	}
	s.mu.Unlock()
	for _, pr := range s.AwayProjects(ctx) {
		if pr.Id != project {
			continue
		}
		ev := &pb.StreamEvent{Id: "p:" + pr.Id, Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: pr}}}
		s.share(ctx, pr.CoordinatorMachine, s.projects, ev, 0, false)
	}
}
