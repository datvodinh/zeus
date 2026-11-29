package schedules

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
)

// Tool runs one of the coordinator's schedule_* tools for a project and returns its JSON result.
func (s *Service) Tool(ctx context.Context, project, tool string, args map[string]any) (string, error) {
	str := func(k string) string { v, _ := args[k].(string); return v }
	out := func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err }
	switch tool {
	case "schedule_create", "schedule_update":
		sc := arg(project, args)
		if tool == "schedule_create" {
			sc.Id = ""
		} else if sc.Id == "" {
			return "", wire.Errf("bad_request", "id is required")
		}
		if sc.Id != "" {
			row, err := s.q.GetSchedule(ctx, sc.Id)
			if err != nil || row.ProjectID != project {
				return "", wire.Errf("not_found", "no such schedule in this project")
			}
		}
		saved, err := s.Set(ctx, "coordinator", sc)
		if err != nil {
			return "", err
		}
		return out(map[string]any{"id": saved.Id, "state": saved.State, "label": saved.Label})
	case "schedule_list":
		scs, err := s.List(ctx, project)
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.Schedules{Schedules: scs})
		return string(b), nil
	case "schedule_runs":
		runs, err := s.Runs(ctx, str("id"))
		if err != nil {
			return "", err
		}
		b, _ := jsonOut.Marshal(&pb.ScheduleHistory{Runs: runs})
		return string(b), nil
	case "schedule_run_now", "schedule_pause":
		row, err := s.q.GetSchedule(ctx, str("id"))
		if err != nil || row.ProjectID != project {
			return "", wire.Errf("not_found", "no such schedule in this project")
		}
		act := map[string]string{"schedule_run_now": "run_now", "schedule_pause": "pause"}[tool]
		if _, err := s.Act(ctx, "coordinator", row.ID, act, false); err != nil {
			return "", err
		}
		return out(map[string]string{"ok": act})
	}
	return "", wire.Errf("not_found", "unknown tool %s", tool)
}
