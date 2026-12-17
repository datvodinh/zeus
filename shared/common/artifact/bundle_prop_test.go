package artifact

import (
	"bytes"
	"fmt"
	"testing"

	"pgregory.net/rapid"
)

func TestATarRoundTripKeepsEveryFileProp(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 20).Draw(t, "files")
		in := make([]File, n)
		for i := range in {
			in[i] = File{Path: fmt.Sprintf("d%d/f%d.txt", i%3, i), Data: rapid.SliceOfN(rapid.Byte(), 0, 512).Draw(t, "data")}
		}
		var b bytes.Buffer
		if err := WriteTar(&b, in); err != nil {
			t.Fatal(err)
		}
		out, err := ReadTar(&b)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string][]byte{}
		for _, f := range out {
			got[f.Path] = f.Data
		}
		for _, f := range in {
			if !bytes.Equal(got[f.Path], f.Data) {
				t.Fatalf("%s came back as %q, not %q", f.Path, got[f.Path], f.Data)
			}
		}
	})
}
