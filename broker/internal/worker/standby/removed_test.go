package standby

import (
	"testing"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
)

func TestRemovedNext(t *testing.T) {
	t.Parallel()
	removed := map[string]string{"m1": "linux-1", "m4": "linux-4"}
	schemas := map[string]int64{"m2": 8}
	copyOn := func(schema int64) map[string]map[string]tunnel.CopyBegin {
		return map[string]map[string]tunnel.CopyBegin{"m2": {"p1": {Project: "p1", Schema: schema}}}
	}
	listed := map[string]map[string]tunnel.CopyBegin{"m2": {}}
	cases := []struct {
		name    string
		standby string
		kept    map[string]map[string]tunnel.CopyBegin
		backed  bool
		want    removedStep
	}{
		{"a standby with a copy it opens takes it", "m2", copyOn(8), false, removedTakes},
		{"an older copy is opened forward", "m2", copyOn(7), true, removedTakes},
		{"a newer copy waits for the standby to update", "m2", copyOn(9), false, removedWaits},
		{"a standby that is away may keep a copy", "m3", nil, false, removedWaits},
		{"a standby that is away, with a backup: restore", "m3", nil, true, removedRestores},
		{"a standby without a copy, with a backup: restore", "m2", listed, true, removedRestores},
		{"a standby without a copy and no backup: lost", "m2", listed, false, removedLost},
		{"no standby, a backup: restore", "", nil, true, removedRestores},
		{"no standby, no backup: lost", "", nil, false, removedLost},
		{"a removed standby: lost", "m4", nil, false, removedLost},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := homes.Held{Project: "p1", Machine: "m1", Coordinator: "m1", Standby: c.standby}
			if got := removedNext(p, removed, c.kept, schemas, c.backed); got != c.want {
				t.Fatalf("removedNext = %d, want %d", got, c.want)
			}
		})
	}
}

func TestDropCopy(t *testing.T) {
	t.Parallel()
	cases := []struct {
		deleted, read, known, want bool
	}{
		{true, false, false, true},
		{true, true, true, true},
		{false, true, false, true},
		{false, true, true, false},
		{false, false, false, false},
	}
	for _, c := range cases {
		if got := dropCopy(c.deleted, c.read, c.known); got != c.want {
			t.Errorf("dropCopy(%v, %v, %v) = %v, want %v", c.deleted, c.read, c.known, got, c.want)
		}
	}
}
