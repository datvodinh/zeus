package checkpoint

import (
	"path/filepath"
	"testing"
)

func TestScannerFileGoesByNameThenByContents(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sc := Scanner{Known: [][]byte{[]byte("hunter2-long-value")}}
	write(t, dir, "notes.txt", "nothing")
	write(t, dir, "config.yaml", "password: hunter2-long-value")
	write(t, dir, ".env", "")
	cases := []struct {
		rel  string
		want bool
	}{
		{"notes.txt", false},
		{"config.yaml", true},
		{".env", true},
		{"missing.txt", false},
		{"missing.pem", true},
	}
	for _, c := range cases {
		if got := sc.File(filepath.Join(dir, c.rel), c.rel); got != c.want {
			t.Errorf("File(%q) = %v, want %v", c.rel, got, c.want)
		}
	}
}
