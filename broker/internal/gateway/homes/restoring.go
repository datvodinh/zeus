package homes

import (
	"context"

	pb "example.com/app/shared/gen/protocolv1"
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

// Lost writes down that a project was lost with its removed computer, named name: it had no standby copy and no
// backup (D5). From then on its row says so, and it stays listed away, read only, until it is archived. Nothing
// else writes its row, since that computer never sends one again.
func (s *Service) Lost(ctx context.Context, project, name string) {
	s.keptRow(ctx, project, func(pr *pb.Project) bool {
		if pr.LostWith == name {
			return false
		}
		pr.LostWith = name
		return true
	})
}

// FlagLost pins, mutes or archives a project lost with its computer, whose row the broker keeps; nil when the
// project is not such a one, and its own computer answers.
func (s *Service) FlagLost(ctx context.Context, f *pb.ProjectFlags) *pb.Project {
	if row := s.Row(ctx, f.GetId()); row == nil || row.LostWith == "" || s.Running(s.Owner(ctx, "project", f.GetId())) {
		return nil
	}
	return s.keptRow(ctx, f.GetId(), func(pr *pb.Project) bool {
		if f.Pinned != nil {
			pr.Pinned = *f.Pinned
		}
		if f.Muted != nil {
			pr.Muted = *f.Muted
		}
		if f.Archived != nil {
			pr.Archived = *f.Archived
		}
		return true
	})
}

// keptRow edits the row the broker keeps of a project whose computer is away, and tells the apps when the edit
// made a difference. It is the row as the apps see it, nil when the broker keeps none.
func (s *Service) keptRow(ctx context.Context, project string, edit func(pr *pb.Project) bool) *pb.Project {
	pr := s.Row(ctx, project)
	if pr == nil {
		return nil
	}
	changed := edit(pr)
	if changed {
		s.SaveProject(ctx, pr)
	}
	for _, away := range s.AwayProjects(ctx) {
		if away.Id != project {
			continue
		}
		if changed {
			s.tellRow(ctx, away)
		}
		return away
	}
	return pr
}
