package input

import (
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/media"
)

// TestNothingStaysHeld pins the rule that a driver who leaves leaves nothing pressed: after any run of input and a
// release, every key and button that went down has come up, and nothing came up that was not down. A key pressed
// again while down is a repeat.
func TestNothingStaysHeld(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		j, r, _ := newTest()
		ops := []media.InputOp{media.InputKeyDown, media.InputKeyUp, media.InputButtonDown, media.InputButtonUp}
		for range rapid.IntRange(0, 60).Draw(t, "n") {
			op := rapid.SampledFrom(ops).Draw(t, "op")
			j.Apply(media.Input{
				Op:     op,
				Key:    rapid.SampledFrom([]uint16{0x04, 0x05, 0xE0, 0xE1, 0x2C}).Draw(t, "key"),
				Button: rapid.ByteRange(media.ButtonLeft, media.ButtonForward).Draw(t, "button"),
			})
		}
		j.Apply(media.Input{Op: media.InputReleaseAll})
		level := map[string]int{}
		for _, c := range r.calls {
			var kind string
			var id, clicks int
			var down bool
			if n, _ := sscan(c, &kind, &id, &down, &clicks); n >= 3 {
				name := kind + string(rune(id))
				if !down && level[name] == 0 {
					t.Fatalf("%s came up without going down: %q", name, c)
				}
				level[name] = map[bool]int{true: 1, false: 0}[down]
			}
		}
		for name, l := range level {
			if l != 0 {
				t.Fatalf("%s still held", name)
			}
		}
	})
}
