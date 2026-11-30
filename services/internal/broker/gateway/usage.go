package gateway

import (
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// addUsage folds the usage one place saw into the list: each place counts the runs and the spend of its own
// projects, and hears of a subscription's window only from those runs.
func addUsage(all, theirs *pb.Response) {
	if all.GetUsages() == nil {
		return
	}
	for _, u := range theirs.GetUsages().GetUsages() {
		var have *pb.Usage
		for _, h := range all.GetUsages().Usages {
			if h.Login == u.Login {
				have = h
			}
		}
		if have == nil {
			all.GetUsages().Usages = append(all.GetUsages().Usages, u)
			continue
		}
		have.Running += u.Running
		have.SpendTodayUsd += u.SpendTodayUsd
		// The window is the subscription's own: the later one is the news, and within one window the fuller reading.
		later := u.ResetsMs - have.ResetsMs
		if later > time.Minute.Milliseconds() || (later > -time.Minute.Milliseconds() && u.Utilization > have.Utilization) {
			have.Utilization, have.Window, have.ResetsMs, have.Status = u.Utilization, u.Window, u.ResetsMs, u.Status
		}
	}
}
