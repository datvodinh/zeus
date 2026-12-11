package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

// Rule: moving the backups an older broker kept in <data>/backups into the blob store never loses one (operations
// and release P6). Property: whatever calls to the store fail, after every start each backup is either still its
// file, byte for byte, or read back whole from the store; once a start meets no failure the folder is empty.
func TestAMoveNeverLosesABackup(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		s, fake := failing(t)
		dir := filepath.Join(t.TempDir(), "backups")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			rt.Fatal(err)
		}
		want := map[string][]byte{}
		for i := range rapid.IntRange(1, 5).Draw(rt, "backups") {
			p := "p" + strconv.Itoa(i)
			want[p] = rapid.SliceOfN(rapid.Byte(), 0, 300).Draw(rt, "body "+p)
			if err := os.WriteFile(filepath.Join(dir, p), want[p], 0o600); err != nil {
				rt.Fatal(err)
			}
		}
		check := func(start int) {
			for p, body := range want {
				file, ferr := os.ReadFile(filepath.Join(dir, p))
				if ferr == nil && bytes.Equal(file, body) {
					continue
				}
				if ferr == nil || !errors.Is(ferr, os.ErrNotExist) {
					rt.Fatalf("start %d: %s's file changed (%v)", start, p, ferr)
				}
				var got bytes.Buffer
				if err := s.blobs.Get(p, Name(p), &got); err != nil || !bytes.Equal(got.Bytes(), body) {
					rt.Fatalf("start %d: %s's file is gone and the store gives %d bytes (%v), want %d", start, p, got.Len(), err, len(body))
				}
			}
		}
		starts := rapid.IntRange(1, 4).Draw(rt, "starts")
		for i := range starts {
			fails := map[string]bool{}
			for p := range want {
				for _, op := range []string{"put", "get", "size", "delete"} {
					fails[op+" backup-"+p] = rapid.Float64Range(0, 1).Draw(rt, "fail "+op+" "+p+" at "+strconv.Itoa(i)) < 0.3
				}
			}
			fake.Fail(func(op, name string) bool { return fails[op+" "+name] })
			_, _ = s.MoveFrom(dir)
			fake.Fail(nil)
			check(i)
		}
		if _, err := s.MoveFrom(dir); err != nil {
			rt.Fatalf("a start with no failure: %v", err)
		}
		check(starts)
		if got := left(t, dir); len(got) != 0 {
			rt.Fatalf("left after a start with no failure: %v", got)
		}
	})
}
