package text

import (
	"testing"
	"unicode/utf8"
)

func TestOneLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, in string
		n        int
		want     string
	}{
		{"short text is kept", "hello", 10, "hello"},
		{"exactly n is kept", "hello", 5, "hello"},
		{"one over is cut with an ellipsis", "hello!", 5, "hell…"},
		{"newlines and tabs fold to one space", "a\n\tb  \r\n c", 20, "a b c"},
		{"outer space is trimmed", "  a  ", 20, "a"},
		{"empty stays empty", "", 5, ""},
		{"only space is empty", " \n\t ", 5, ""},
		{"counts characters, not bytes", "héllo wörld", 6, "héllo…"},
		{"n of one leaves only the ellipsis", "abc", 1, "…"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := OneLine(c.in, c.n)
			if got != c.want {
				t.Fatalf("OneLine(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
			}
			if utf8.RuneCountInString(got) > c.n || !utf8.ValidString(got) {
				t.Fatalf("%q is longer than %d characters or not UTF-8", got, c.n)
			}
		})
	}
}

func TestNonNilTurnsNilIntoAnEmptyListAndKeepsTheRest(t *testing.T) {
	t.Parallel()
	if got := NonNil(nil); got == nil || len(got) != 0 {
		t.Fatalf("NonNil(nil) = %#v", got)
	}
	in := []string{"a", "b"}
	if got := NonNil(in); len(got) != 2 || &got[0] != &in[0] {
		t.Fatalf("NonNil changed a list that was not nil: %#v", got)
	}
}
