package blob

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

// Bug: blob.key was a file anyone with a copy of the data folder could use (security-hardening H6); fixed by sealing
// it in OpenBao. Property: whatever starts come, with OpenBao up, down or not given, once a store has a key every
// start that opens gives that key, a start that cannot open makes none, and a sealed key leaves no plain one.
func TestASealedKeyIsNeverReplaced(t *testing.T) {
	t.Parallel()
	base, runs := t.TempDir(), 0
	rapid.Check(t, func(rt *rapid.T) {
		dir := filepath.Join(base, strconv.Itoa(runs))
		runs++
		bao := &fakeBao{}
		var want []byte
		for i := range rapid.IntRange(1, 12).Draw(rt, "starts") {
			mode := rapid.SampledFrom([]string{"plain", "up", "down", "left a plain copy"}).Draw(rt, "start "+strconv.Itoa(i))
			sealedBefore, _ := os.ReadFile(filepath.Join(dir, "blob.key.sealed"))
			if mode == "left a plain copy" {
				if want != nil && sealedBefore != nil {
					_ = os.WriteFile(filepath.Join(dir, "blob.key"), want, 0o600)
				}
				continue
			}
			bao.down = mode == "down"
			var s *Store
			var err error
			if mode == "plain" {
				s, err = Open(dir)
			} else {
				s, err = OpenSealed(rt.Context(), dir, bao)
			}
			sealedAfter, _ := os.ReadFile(filepath.Join(dir, "blob.key.sealed"))
			if sealedBefore != nil && !bytes.Equal(sealedBefore, sealedAfter) {
				rt.Fatalf("start %d (%s) changed blob.key.sealed", i, mode)
			}
			if err != nil {
				if want == nil && exists(dir, "blob.key.sealed") {
					rt.Fatalf("start %d (%s) failed and left a sealed key behind", i, mode)
				}
				continue
			}
			if want == nil {
				want = s.key
			}
			if !bytes.Equal(s.key, want) {
				rt.Fatalf("start %d (%s) opened another key", i, mode)
			}
			if exists(dir, "blob.key.sealed") && exists(dir, "blob.key") {
				rt.Fatalf("start %d (%s) left blob.key beside the sealed one", i, mode)
			}
		}
	})
}
