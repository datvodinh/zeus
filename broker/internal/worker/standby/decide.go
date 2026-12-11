package standby

import (
	"time"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
)

// copyStep is what a pass does next about one project's copy on its standby.
type copyStep int

const (
	// copyNone: no standby, the standby is the project's own computer, one of the two is away, or the project
	// is held back.
	copyNone copyStep = iota
	// copyOpen: the standby is connected but its records are not open, so it is asked to open them.
	copyOpen
	// copyCheck: both are ready; the copy is made when the project's mark moved past the standby's copy.
	copyCheck
)

// copyState is what a pass knows of a project's two computers before it asks either anything.
type copyState struct {
	machineRunning, standbyOnline, standbyRunning bool
	// projectLater and standbyLater are when the project and the standby stop being held back.
	projectLater, standbyLater time.Time
}

// nextCopy is the copy step for p at now.
func nextCopy(p homes.Held, st copyState, now time.Time) copyStep {
	if p.Standby == "" || p.Standby == p.Machine || !st.machineRunning || !st.standbyOnline || now.Before(st.projectLater) {
		return copyNone
	}
	if !st.standbyRunning {
		if now.After(st.standbyLater) {
			return copyOpen
		}
		return copyNone
	}
	return copyCheck
}

// copyStale says whether the standby's copy is behind the project: the mark its computer gave moved, or both
// computers are on a schema the copy is not. A standby on an older schema than the project's computer gets no copy:
// it keeps one it can open until it updates.
func copyStale(mark string, kept tunnel.CopyBegin, from, standby int64) bool {
	if from > standby {
		return false
	}
	return mark != kept.Mark || (kept.Schema != from && from == standby)
}

// takeoverDue says whether p's standby takes it over at now: its computer has been away for at least after, the
// project is not held back until later, and the standby keeps a copy made on its own schema or an older one, which
// it opens forward. waits says only that the copy is newer than the standby's records.
func takeoverDue(p homes.Held, away, after time.Duration, later, now time.Time,
	kept map[string]map[string]tunnel.CopyBegin, schemas map[string]int64,
) (due, waits bool) {
	if p.Standby == "" || p.Standby == p.Machine || away < after || now.Before(later) {
		return false, false
	}
	c, has := kept[p.Standby][p.Project]
	schema, known := schemas[p.Standby]
	if !has || !known {
		return false, false
	}
	return c.Schema <= schema, c.Schema > schema
}

// dropCopy says whether a copy of a project is dropped: it was deleted, or the places every project is kept were
// read and it is in none. A project in any place keeps its copy, whatever else this pass found.
func dropCopy(deleted, read, known bool) bool {
	return deleted || (read && !known)
}
