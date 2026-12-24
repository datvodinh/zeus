package settings

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
)

// Whatever is chosen, in whatever order, and however often the daemon starts again with the broker away, what holds
// is what was chosen last: the flag where there is one, nothing where it is locked, and only an editor that is here.
// Open editors are ended exactly when a choice leaves none.
func TestWhatWasChosenLastHolds(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("code-server does not run there")
	}
	dir := t.TempDir()
	rapid.Check(t, func(t *rapid.T) {
		file := filepath.Join(dir, "settings.json")
		_ = os.Remove(file)
		l := Local{EditorSet: rapid.Bool().Draw(t, "editor flag"), Editor: []string{"mine"}, IdleSet: rapid.Bool().Draw(t, "idle flag"), Idle: 3 * time.Minute, Lock: rapid.Bool().Draw(t, "locked")}
		here := rapid.SliceOfDistinct(rapid.SampledFrom([]string{"code-server", "openvscode-server", "code"}), rapid.ID).Draw(t, "installed")
		off := 0
		programs := append(slices.Clone(here), "mine")
		start := func() *Service { return computer(file, l, &off, programs...) }
		s, editor, idle, ends := start(), "", int32(0), 0
		for range rapid.IntRange(1, 12).Draw(t, "steps") {
			if rapid.Bool().Draw(t, "restart") {
				s = start()
			} else {
				editor = rapid.SampledFrom(append([]string{"", "off", "nonsense"}, computers.Editors...)).Draw(t, "editor")
				idle = rapid.SampledFrom(append([]int32{0, 7}, computers.IdleMinutes...)).Draw(t, "idle")
				s.Take(t.Context(), want(editor, idle))
				if !l.Lock && s.Editor() == nil {
					ends++
				}
			}
			var cmd []string
			switch c := commands[editor]; {
			case l.EditorSet:
				cmd = l.Editor
			case !l.Lock && c != nil && slices.Contains(here, c[0]):
				cmd = c
			}
			wait := DefaultIdle
			switch {
			case l.IdleSet:
				wait = l.Idle
			case !l.Lock && slices.Contains(computers.IdleMinutes, idle):
				wait = time.Duration(idle) * time.Minute
			}
			if !slices.Equal(s.Editor(), cmd) || s.Idle() != wait || off != ends {
				t.Fatalf("holds %v and %v with %d ends, want %v and %v with %d", s.Editor(), s.Idle(), off, cmd, wait, ends)
			}
		}
	})
}
