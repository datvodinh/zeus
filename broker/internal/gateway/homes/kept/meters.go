package kept

import (
	"maps"
	"slices"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func meter(ev *pb.StreamEvent) *pb.Usage { return ev.GetUsage().GetUsage() }

// item is what a row is the latest of. Of a usage meter each computer has its own: it counts what its own projects use.
func (r Row) item() string {
	if meter(r.Event) == nil {
		return r.Event.Id
	}
	return r.Event.Id + "@" + r.Machine
}

// Shown is a row's event as the apps have it: a meter is one for all computers.
func (l *Log) Shown(r Row) *pb.StreamEvent {
	if meter(r.Event) == nil {
		return r.Event
	}
	ev := proto.Clone(r.Event).(*pb.StreamEvent)
	u := meter(ev)
	u.SpendTodayUsd = l.today(r) + l.Elsewhere(r.Machine)[u.Login]
	for _, o := range l.kept[r.Stream] {
		if o.Event.Id == ev.Id && o.Machine != r.Machine {
			add(u, meter(o.Event))
		}
	}
	return ev
}

// Elsewhere is what each key has cost today on the computers other than machine.
func (l *Log) Elsewhere(machine string) map[string]float64 {
	out := map[string]float64{}
	rows := l.kept[eventlog.FleetStream]
	for _, item := range slices.Sorted(maps.Keys(rows)) { // in one order: the sum is the same each time
		if r := rows[item]; r.Machine != machine {
			if usd := l.today(r); usd > 0 {
				out[meter(r.Event).Login] += usd
			}
		}
	}
	return out
}

// today is what a meter's key has cost today: nothing when its computer last spoke of it on an earlier day, as one that
// was switched off.
func (l *Log) today(r Row) float64 {
	usd := meter(r.Event).GetSpendTodayUsd()
	if usd > 0 && r.Event.TsMs < l.Midnight() {
		return 0
	}
	return usd
}

// add folds what another computer saw into a meter: each counts its own runs, and hears of a subscription's windows only
// from those.
func add(have, u *pb.Usage) {
	have.Running += u.Running
	if news(have, u) {
		have.Utilization, have.Window, have.ResetsMs, have.Status = u.Utilization, u.Window, u.ResetsMs, u.Status
	}
	have.Windows = addWindows(have.Windows, u.Windows)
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
