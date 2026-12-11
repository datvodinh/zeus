package backup

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Bug: backups were deleted only when backups were turned off, so a gone project's backup was kept for ever (H9).
// Property: whatever the order of passes and returns, the backup of a project not deleted never goes while it is in
// some place or before it has been in none for the whole wait; a deleted project's goes.
func TestCleanupNeverDeletesTheBackupOfAProjectThatIsThere(t *testing.T) {
	t.Parallel()
	const wait = 7 * 24 * time.Hour
	rapid.Check(t, func(rt *rapid.T) {
		now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
		var since time.Time
		goneAt := time.Time{}
		deleted := false
		for i := range rapid.IntRange(1, 30).Draw(rt, "passes") {
			now = now.Add(time.Duration(rapid.IntRange(0, 3*24*3600).Draw(rt, "between")) * time.Second)
			known := rapid.Bool().Draw(rt, "known")
			read := rapid.IntRange(0, 9).Draw(rt, "read") > 0
			deleted = deleted || rapid.IntRange(0, 19).Draw(rt, "deleted") == 0
			// What dropGone keeps: since is set the first pass the project is seen in no place, and forgotten when it
			// is in one again.
			switch {
			case read && known:
				since, goneAt = time.Time{}, time.Time{}
			case read && since.IsZero():
				since, goneAt = now, now
			}
			drop := dropBackup(deleted, read, known, since, now, wait)
			if deleted && !drop {
				rt.Fatalf("pass %d: a deleted project's backup is kept", i)
			}
			if drop && !deleted && (known || !read || now.Sub(goneAt) < wait) {
				rt.Fatalf("pass %d: deleted the backup of a project in a place %v, read %v, gone since %v", i, known, read, now.Sub(goneAt))
			}
			if drop {
				return
			}
		}
	})
}
