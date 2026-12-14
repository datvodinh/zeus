//go:build unix

package records

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// TestRunReturnsWhenTheCommandExits pins the rule a Windows worker broke (postgres kept pg_ctl's output handles, so
// run waited and reported a failed start of a running server): whatever a command prints and however it exits, run
// returns its output and exit at once, with a child still holding the output open.
func TestRunReturnsWhenTheCommandExits(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' \"$1\"\n(sleep 10) &\nexit \"$2\"\n"
	if err := os.WriteFile(filepath.Join(bin, "cmd"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	rapid.Check(t, func(rt *rapid.T) {
		out := rapid.StringMatching(`[a-z .]{0,40}`).Draw(rt, "out")
		code := rapid.IntRange(0, 3).Draw(rt, "code")
		start := time.Now()
		got, err := run(t.Context(), bin, "cmd", out, strconv.Itoa(code))
		if took := time.Since(start); took > 5*time.Second {
			rt.Fatalf("run took %v: it waited for the child", took)
		}
		if got != strings.TrimSpace(out) {
			rt.Fatalf("output %q, want %q", got, strings.TrimSpace(out))
		}
		if (err == nil) != (code == 0) {
			rt.Fatalf("exit %d gave %v", code, err)
		}
	})
}
