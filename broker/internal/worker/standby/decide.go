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

// copyStale says whether the standby's copy is behind the mark the project's computer gave.
func copyStale(mark string, kept tunnel.CopyBegin) bool { return mark != kept.Mark }

// takeoverDue says whether p's standby takes it over at now: its computer has been away since awaySince for at
// least after, the project is not held back until later, and the standby keeps a copy made on its own schema.
func takeoverDue(p homes.Held, awaySince time.Time, after time.Duration, later, now time.Time,
	kept map[string]map[string]tunnel.CopyBegin, schemas map[string]int64,
) bool {
	if p.Standby == "" || p.Standby == p.Machine || now.Sub(awaySince) < after || now.Before(later) {
		return false
	}
	c, has := kept[p.Standby][p.Project]
	return has && c.Schema == schemas[p.Standby]
}
