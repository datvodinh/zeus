package artifact

import (
	"strings"
	"testing"
)

func TestValidNameTakesLowercaseWordsAndDashes(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"q4-plan": true, "a": true, "2026-report": true, "": false, "-lead": false, "Upper": false,
		"with space": false, "dots.no": false, strings.Repeat("a", 48): true, strings.Repeat("a", 49): false,
	} {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestNameFromIsTheFoldersElseTheTitles(t *testing.T) {
	t.Parallel()
	cases := []struct{ folder, title, want string }{
		{"artifacts/q4-plan", "Anything", "q4-plan"},
		{"artifacts/Q4 Plan/", "", "q4-plan"},
		{"report.md", "Weekly report", "report-md"},
		{".", "Weekly report", "weekly-report"},
		{"", "Weekly report!", "weekly-report"},
		{"", "???", ""},
	}
	for _, c := range cases {
		if got := NameFrom(c.folder, c.title); got != c.want {
			t.Errorf("NameFrom(%q, %q) = %q, want %q", c.folder, c.title, got, c.want)
		}
	}
}

func TestCleanPathRefusesWhatLeavesTheFolder(t *testing.T) {
	t.Parallel()
	ok := []string{"index.html", "img/chart.png", "a/b/c.js"}
	bad := []string{"", "/etc/passwd", "../x", "a/../b", "./a", "a//b", ".env", "img/.hidden", `a\b`, "c:x", "a\x00b", strings.Repeat("a", 257)}
	for _, p := range ok {
		if _, err := CleanPath(p); err != nil {
			t.Errorf("CleanPath(%q) refused: %v", p, err)
		}
	}
	for _, p := range bad {
		if _, err := CleanPath(p); err == nil {
			t.Errorf("CleanPath(%q) was accepted", p)
		}
	}
}

func TestEntryIsTheFileAKindOpensWith(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind  string
		paths []string
		want  string
		bad   bool
	}{
		{"doc", []string{"index.md", "notes.md"}, "index.md", false},
		{"doc", []string{"plan.md", "chart.png"}, "plan.md", false},
		{"doc", []string{"a.md", "b.md"}, "", true},
		{"doc", []string{"chart.png"}, "", true},
		{"html", []string{"index.html", "app.js"}, "index.html", false},
		{"html", []string{"page.html"}, "", true},
		{"deck", []string{"index.md"}, "", true},
	}
	for _, c := range cases {
		got, err := Entry(c.kind, c.paths)
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("Entry(%q, %v) = %q, %v", c.kind, c.paths, got, err)
		}
	}
}

func TestMimeServesTextAsUTF8(t *testing.T) {
	t.Parallel()
	for p, want := range map[string]string{
		"index.html": "text/html; charset=utf-8", "plan.md": "text/markdown; charset=utf-8",
		"app.js": "text/javascript; charset=utf-8", "chart.png": "image/png", "blob.bin": "application/octet-stream",
	} {
		if got := Mime(p); got != want {
			t.Errorf("Mime(%q) = %q, want %q", p, got, want)
		}
	}
}

func TestExcerptCutsAtALine(t *testing.T) {
	t.Parallel()
	in := "# Title\n\nFirst line.\nSecond line that is longer.\n"
	if got := Excerpt([]byte(in), 1000); got != strings.TrimSpace(in) {
		t.Errorf("short text was cut: %q", got)
	}
	if got := Excerpt([]byte(in), 25); got != "# Title\n\nFirst line." {
		t.Errorf("Excerpt = %q", got)
	}
	if got := Excerpt([]byte(strings.Repeat("é", 40)), 11); len(got) > 11 || !strings.HasPrefix(strings.Repeat("é", 40), got) {
		t.Errorf("Excerpt split a rune: %q", got)
	}
}
