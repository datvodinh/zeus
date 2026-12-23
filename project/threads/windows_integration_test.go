//go:build integration

package threads_test

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestUsageKeepsEachWindowAsLastHeard(t *testing.T) {
	w := newWorld(t)
	report := func(windows ...*pb.UsageWindow) {
		w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Usage: &pb.Usage{
			Login: "claude-code:subscription", Provider: "anthropic", Status: "allowed", Windows: windows,
		}})
	}
	report(&pb.UsageWindow{Name: "week", Utilization: 0.1, ResetsMs: 9000}, &pb.UsageWindow{Name: "session", Utilization: 0.4, ResetsMs: 5000})
	report(&pb.UsageWindow{Name: "session", Utilization: 0.5, ResetsMs: 6000})
	report()
	us, err := w.side.Hub.Usages(w.ctx)
	if err != nil || len(us) != 1 {
		t.Fatalf("usages = %v, %v", us, err)
	}
	got := us[0].Windows
	if len(got) != 2 {
		t.Fatalf("windows = %v", got)
	}
	session, week := got[0], got[1]
	if session.Name != "session" || session.Utilization != 0.5 || session.ResetsMs != 6000 {
		t.Errorf("session = %v", session)
	}
	if week.Name != "week" || week.Utilization != 0.1 || week.ResetsMs != 9000 {
		t.Errorf("week = %v", week)
	}
}
