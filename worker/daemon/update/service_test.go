package update

import (
	"slices"
	"testing"
	"time"
)

// Under a service manager a trial that fails rolls back as it does without one, and the daemon keeps running.
func TestUnderAServiceAFailedTrialRollsBack(t *testing.T) {
	skipOnWindows(t)
	for _, role := range []string{"exit", "hang"} {
		t.Run(role, func(t *testing.T) {
			f := newFixture(t, nil)
			f.u.UnderService = true
			f.u.healthAfter = 300 * time.Millisecond
			rel := f.standIn(t, role)
			if err := f.u.Trial(ctx(t), rel); err != nil {
				t.Fatalf("Trial = %v, want nil after a rollback", err)
			}
			f.selfIsCurrent(t)
			if !slices.Equal(refused(f.dir), []string{"1.3.0"}) {
				t.Fatalf("refused = %v", refused(f.dir))
			}
		})
	}
}
