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

func TestCheckLookKeepsTheNewFormAndReadsTheOld(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"": "", "wizard.grape": "wizard.grape", "classic.sky.mug": "classic.sky.mug", "hard-hat.mint": "hard-hat.mint",
		"glasses-2": "glasses.sky.books", "hard-hat-1": "hard-hat.honey.wrench", "classic-3": "classic.grape",
	} {
		if got, err := checkLook(in); err != nil || got != want {
			t.Errorf("checkLook(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"wizard", "wizard-1", "glasses-4", "dragon.sky", "wizard.gold", "wizard.clear", "wizard.sky.sword", "wizard.sky.", "wizard.sky.mug.mug", "."} {
		if got, err := checkLook(in); err == nil {
			t.Errorf("checkLook(%q) = %q, want a refusal", in, got)
		}
	}
}

func TestEveryOldLookReadsAsALookThatIsStillThere(t *testing.T) {
	t.Parallel()
	for old, now := range oldLooks {
		if got, err := checkLook(now); err != nil || got != now {
			t.Errorf("%s reads as %q, which is refused: %v", old, now, err)
		}
	}
}

func TestFewestTakesTheRarestFromAStart(t *testing.T) {
	t.Parallel()
	keys := []string{"a", "b", "c"}
	cases := []struct {
		had   map[string]int
		start uint32
		want  string
	}{
		{map[string]int{}, 0, "a"},
		{map[string]int{}, 4, "b"},
		{map[string]int{"b": 1}, 1, "c"},
		{map[string]int{"a": 1, "b": 2, "c": 1}, 1, "c"},
		{map[string]int{"a": 2, "b": 2, "c": 1}, 0, "c"},
		{map[string]int{"a": 1, "b": 1, "c": 1}, 2, "c"},
	}
	for _, c := range cases {
		if got := fewest(keys, c.had, c.start); got != c.want {
			t.Errorf("fewest(%v, %d) = %q, want %q", c.had, c.start, got, c.want)
		}
	}
}
