package projects

import (
	"strconv"
	"testing"
)

func TestPreview(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, text string
		files      int
		want       string
	}{
		{"plain text stays", "Deployed the fix.", 0, "Deployed the fix."},
		{"a link becomes its title", "See [the pull request](https://example.com/pr/1) now", 0, "See the pull request now"},
		{"bold and code marks go", "**Done**: ran `go test` and __passed__", 0, "Done: ran go test and passed"},
		{"a heading loses its marks", "## Summary\nAll good", 0, "Summary All good"},
		{"a quote and a list lose their marks", "> quoted\n- one\n* two\n+ three", 0, "quoted one two three"},
		{"runs of space collapse", "a \t b\n\n\nc", 0, "a b c"},
		{"a star inside a word stays", "2 * 3 = 6", 0, "2 * 3 = 6"},
		{"empty", "", 0, ""},
		{"only space", " \n ", 0, ""},
		{"only one file", "", 1, "1 file"},
		{"only files", "  ", 12, "12 files"},
		{"text wins over files", "see attached", 3, "see attached"},
	}
	for _, c := range cases {
		if got := preview(c.text, c.files); got != c.want {
			t.Errorf("%s: preview(%q, %d) = %q, want %q", c.name, c.text, c.files, got, c.want)
		}
	}
}

func TestItoaMatchesStrconv(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1, 9, 10, 11, 99, 100, 12345, 1 << 40} {
		if got := itoa(n); got != strconv.Itoa(n) {
			t.Errorf("itoa(%d) = %q", n, got)
		}
	}
}
