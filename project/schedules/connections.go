package schedules

import (
	"context"
	"slices"
	"time"
)

// DropConnection removes a deleted connection from every schedule of a project that names it (Delete Connection).
func (s *Service) DropConnection(ctx context.Context, project, name string) error {
	rows, err := s.q.ListSchedules(ctx, project)
	if err != nil {
		return err
	}
	changed := false
	for _, row := range rows {
		sc := Of(row)
		if !slices.Contains(sc.Secrets, name) {
			continue
		}
		sc.Secrets = slices.DeleteFunc(sc.Secrets, func(n string) bool { return n == name })
		trig, err := triggerOf(sc)
		if err != nil {
			continue
		}
		if err := s.putSchedule(ctx, sc, trig, time.Now()); err != nil {
			return err
		}
		s.scheduleChanged(ctx, "schedule.updated", sc)
		changed = true
	}
	if changed {
		s.mirrorNow(ctx, project)
	}
	return nil
}
