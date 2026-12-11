package standby

import (
	"testing"
	"time"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
)

var now = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func TestACopyIsDueOnlyWhen(t *testing.T) {
	t.Parallel()
	p := homes.Held{Project: "p1", Machine: "home", Standby: "spare"}
	ready := copyState{machineRunning: true, standbyOnline: true, standbyRunning: true}
	with := func(f func(*copyState)) copyState {
		st := ready
		f(&st)
		return st
	}
	cases := []struct {
		name string
		p    homes.Held
		st   copyState
		want copyStep
	}{
		{"both are ready", p, ready, copyCheck},
		{"no standby", homes.Held{Project: "p1", Machine: "home"}, ready, copyNone},
		{"the standby is its own computer", homes.Held{Project: "p1", Machine: "home", Standby: "home"}, ready, copyNone},
		{"its computer's records are not open", p, with(func(s *copyState) { s.machineRunning = false }), copyNone},
		{"the standby is away", p, with(func(s *copyState) { s.standbyOnline = false }), copyNone},
		{"the project is held back", p, with(func(s *copyState) { s.projectLater = now.Add(time.Second) }), copyNone},
		{"the project was held back until now", p, with(func(s *copyState) { s.projectLater = now }), copyCheck},
		{"the standby's records are not open", p, with(func(s *copyState) { s.standbyRunning = false }), copyOpen},
		{
			"the standby was just asked to open them", p,
			with(func(s *copyState) { s.standbyRunning, s.standbyLater = false, now.Add(time.Second) }), copyNone,
		},
		{
			"the standby was asked to open them until now", p,
			with(func(s *copyState) { s.standbyRunning, s.standbyLater = false, now }), copyNone,
		},
		{
			"the standby is held back but its records are open", p,
			with(func(s *copyState) { s.standbyLater = now.Add(time.Hour) }), copyCheck,
		},
	}
	for _, c := range cases {
		if got := nextCopy(c.p, c.st, now); got != c.want {
			t.Errorf("%s: nextCopy = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestACopyIsMadeOnlyWhenTheMarkMovedOrTheSchemaChanged(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name          string
		mark          string
		kept          tunnel.CopyBegin
		from, standby int64
		want          bool
	}{
		{"the mark moved", "m2", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 7, 7, true},
		{"nothing changed", "m1", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 7, 7, false},
		{"no copy yet", "m1", tunnel.CopyBegin{}, 7, 7, true},
		{"both computers updated past the copy", "m1", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 8, 8, true},
		{"only the standby updated", "m1", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 7, 8, false},
		{"the mark moved and only the standby updated", "m2", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 7, 8, true},
		{"only the project's computer updated", "m1", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 8, 7, false},
		{"the mark moved and only the project's computer updated", "m2", tunnel.CopyBegin{Mark: "m1", Schema: 7}, 8, 7, false},
	}
	for _, c := range cases {
		if got := copyStale(c.mark, c.kept, c.from, c.standby); got != c.want {
			t.Errorf("%s: copyStale = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestATakeoverIsDueOnlyWhen(t *testing.T) {
	t.Parallel()
	const after = 5 * time.Minute
	p := homes.Held{Project: "p1", Machine: "home", Standby: "spare"}
	kept := map[string]map[string]tunnel.CopyBegin{"spare": {"p1": {Project: "p1", Schema: 7}}}
	schemas := map[string]int64{"spare": 7}
	long := now.Add(-after)
	cases := []struct {
		name    string
		p       homes.Held
		since   time.Time
		later   time.Time
		kept    map[string]map[string]tunnel.CopyBegin
		schemas map[string]int64
		want    bool
	}{
		{"away long enough with a copy on its schema", p, long, time.Time{}, kept, schemas, true},
		{"away a moment less", p, long.Add(time.Second), time.Time{}, kept, schemas, false},
		{"no standby", homes.Held{Project: "p1", Machine: "home"}, long, time.Time{}, kept, schemas, false},
		{"the standby is its own computer", homes.Held{Project: "p1", Machine: "spare", Standby: "spare"}, long, time.Time{}, kept, schemas, false},
		{"held back", p, long, now.Add(time.Second), kept, schemas, false},
		{"held back until now", p, long, now, kept, schemas, true},
		{"the standby keeps no copy", p, long, time.Time{}, map[string]map[string]tunnel.CopyBegin{"spare": {}}, schemas, false},
		{"the standby's records are not open", p, long, time.Time{}, map[string]map[string]tunnel.CopyBegin{}, schemas, false},
		{"the copy is on an older schema", p, long, time.Time{}, kept, map[string]int64{"spare": 8}, true},
		{"the copy is on a newer schema", p, long, time.Time{}, kept, map[string]int64{"spare": 6}, false},
		{"the standby's schema is not known", p, long, time.Time{}, kept, map[string]int64{}, false},
	}
	for _, c := range cases {
		got, waits := takeoverDue(c.p, c.since, after, c.later, now, c.kept, c.schemas)
		if got != c.want {
			t.Errorf("%s: takeoverDue = %v, want %v", c.name, got, c.want)
		}
		if wantWaits := c.name == "the copy is on a newer schema"; waits != wantWaits {
			t.Errorf("%s: waits for the standby to update = %v, want %v", c.name, waits, wantWaits)
		}
	}
}
