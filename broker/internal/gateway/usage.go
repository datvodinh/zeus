package gateway

import (
	"slices"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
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
		if news(have, u) {
			have.Utilization, have.Window, have.ResetsMs, have.Status = u.Utilization, u.Window, u.ResetsMs, u.Status
		}
		have.Windows = addWindows(have.Windows, u.Windows)
	}
}

type reading interface {
	GetResetsMs() int64
	GetUtilization() float64
}

// The window is the subscription's own: the later one is the news, and within one window the fuller reading.
func news(have, u reading) bool {
	later := u.GetResetsMs() - have.GetResetsMs()
	return later > time.Minute.Milliseconds() || (later > -time.Minute.Milliseconds() && u.GetUtilization() > have.GetUtilization())
}

func addWindows(all, theirs []*pb.UsageWindow) []*pb.UsageWindow {
	for _, w := range theirs {
		i := slices.IndexFunc(all, func(h *pb.UsageWindow) bool { return h.Name == w.Name })
		switch {
		case i < 0:
			all = append(all, w)
		case news(all[i], w):
			all[i] = w
		}
	}
	return all
}
