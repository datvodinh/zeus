package computers

import (
	"slices"

	"example.com/app/services/internal/db/gen/store"
)

// RoleCoordinator is a computer paired only to run coordinators: placement gives it no agent runs.
const RoleCoordinator = "coordinator"

// CanHost says whether a computer may run a project's coordinator on one of the host harnesses: approved, not a
// capability node, and it has one of them. why names what stops it for good (capability, no_agent); it is empty for a
// computer that only waits for approval.
func CanHost(m store.Machine, harnesses []string) (ok bool, why string) {
	if m.Role == "capability" {
		return false, "capability"
	}
	has := FactsOf(m).Harnesses
	if !slices.ContainsFunc(harnesses, func(h string) bool { return slices.Contains(has, h) }) {
		return false, "no_agent"
	}
	return m.Status == "approved", ""
}
