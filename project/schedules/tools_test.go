package schedules

import (
	"context"
	"testing"
)

func TestToolRefusesAnUnknownTool(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	for _, tool := range []string{"", "schedule_delete", "schedule_resume", "memory_write"} {
		out, err := s.Tool(context.Background(), "p1", tool, map[string]any{"id": "sch_1"})
		wantCode(t, err, "not_found")
		if out != "" {
			t.Errorf("%s answered %q", tool, out)
		}
	}
}

func TestToolUpdateNeedsAnId(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	for _, args := range []map[string]any{nil, {}, {"id": ""}, {"id": 7}, {"name": "Nightly"}} {
		_, err := s.Tool(context.Background(), "p1", "schedule_update", args)
		wantCode(t, err, "bad_request")
	}
}
