//go:build unix

package records

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// A new version of the daemon takes the records over whenever one is offered, also while the last one still opens them:
// once Close is over nothing of them runs, and what asks for them next opens them, whatever became of the time before.
func TestCloseLeavesNothingAndEnsureOpensAgain(t *testing.T) {
	skipRoot(t)
	t.Parallel()
	bin, calls := fakePostgres(t)
	starts := func() (n int) {
		for _, c := range callsOf(t, calls) {
			if strings.HasPrefix(c, "pg_ctl start") {
				n++
			}
		}
		return n
	}
	rapid.Check(t, func(rt *rapid.T) {
		s := New(Config{Dir: filepath.Join(t.TempDir(), "records"), BinDir: bin}, quiet())
		for range rapid.IntRange(1, 4).Draw(rt, "times") {
			s.Ensure(context.Background())
			time.Sleep(time.Duration(rapid.IntRange(0, 25).Draw(rt, "ms")) * time.Millisecond)
			s.Close()
			if pid := postmaster(filepath.Join(s.cfg.Dir, "data")); pid != "" || s.Info() != nil {
				rt.Fatalf("closed, and still there: postmaster %q, %v", pid, s.Info())
			}
			at := starts()
			time.Sleep(5 * time.Millisecond)
			if n := starts(); n != at {
				rt.Fatal("closed, and it started since")
			}
		}
		before := starts()
		s.Ensure(context.Background())
		settled(t, s)
		if n := starts(); n != before+1 {
			rt.Fatalf("asked for once more it started %d times", n-before)
		}
		s.Close()
	})
}
