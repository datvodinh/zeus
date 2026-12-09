package schedules

import (
	"slices"
	"testing"
	"time"
)

func TestArgReadsEveryFieldOfAToolCall(t *testing.T) {
	t.Parallel()
	sc := arg("p1", map[string]any{
		"id": "sch_1", "name": "Nightly", "cron": "0 3 * * *", "every": "1h", "tz": "Europe/Paris", "kind": "script", "run": "make test",
		"goal": "Check the build", "env": "staging", "machine": "m1", "secrets": []any{"A", 2, "B"}, "egress": []any{"example.com"},
		"commands": []any{"gh"}, "overlap": "queue", "catchup": "none", "notify": "always", "runtime": "host",
		"at": "2026-03-01T09:00:00Z", "timeout_s": float64(90), "retries": float64(5), "project": "p_other",
	})
	if sc.Project != "p1" {
		t.Errorf("project = %q: the coordinator's own project is the only one it schedules in", sc.Project)
	}
	if sc.Id != "sch_1" || sc.Name != "Nightly" || sc.Cron != "0 3 * * *" || sc.Every != "1h" || sc.Tz != "Europe/Paris" || sc.Kind != "script" ||
		sc.Run != "make test" || sc.Goal != "Check the build" || sc.Env != "staging" || sc.Machine != "m1" || sc.Overlap != "queue" ||
		sc.Catchup != "none" || sc.Notify != "always" || sc.Runtime != "host" || sc.TimeoutS != 90 || sc.Retries != 5 {
		t.Errorf("schedule = %v", sc)
	}
	if !slices.Equal(sc.Secrets, []string{"A", "B"}) || !slices.Equal(sc.Egress, []string{"example.com"}) || !slices.Equal(sc.Commands, []string{"gh"}) {
		t.Errorf("lists = %q %q %q", sc.Secrets, sc.Egress, sc.Commands)
	}
	if want := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC).UnixMilli(); sc.AtMs != want {
		t.Errorf("at = %d, want %d", sc.AtMs, want)
	}
}

func TestArgIgnoresValuesOfTheWrongType(t *testing.T) {
	t.Parallel()
	sc := arg("p1", map[string]any{
		"name": 7, "secrets": "A", "egress": map[string]any{}, "at": "tomorrow", "timeout_s": "90", "retries": 5, "kind": nil,
	})
	if sc.Name != "" || sc.Kind != "" || sc.Secrets != nil || sc.Egress != nil || sc.AtMs != 0 || sc.TimeoutS != 0 || sc.Retries != 0 {
		t.Errorf("schedule = %v, want only the project", sc)
	}
	if got := arg("p1", nil); got.Project != "p1" || got.Name != "" {
		t.Errorf("no arguments gave %v", got)
	}
}

func TestFinishedKindNamesTheEventForARunsEnd(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"succeeded": "schedule.run_finished", "timed_out": "schedule.run_timed_out", "failed": "schedule.run_failed",
		"": "schedule.run_failed", "skipped": "schedule.run_failed",
	}
	for state, want := range cases {
		if got := finishedKind(state); got != want {
			t.Errorf("finishedKind(%q) = %q, want %q", state, got, want)
		}
	}
}
