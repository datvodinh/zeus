package artifacts

import (
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/wire"
)

func one(p, body string) []artifact.File { return []artifact.File{{Path: p, Data: []byte(body)}} }

func codeOf(err error) string {
	if e, ok := errors.AsType[*wire.Error](err); ok {
		return e.Code
	}
	return ""
}

func TestCheckRefusesWhatTheIntakeNeverKeeps(t *testing.T) {
	t.Parallel()
	many := make([]artifact.File, artifact.MaxFiles+1)
	for i := range many {
		many[i] = artifact.File{Path: "f" + itoa(int32(i)) + ".md", Data: []byte("a")}
	}
	for _, c := range []struct {
		name, code, says string
		p                Publish
	}{
		{"an unknown kind", "bad_request", "kind is one of doc, html", Publish{Kind: "pdf", Title: "x", Files: one("index.md", "a")}},
		{"a title on two lines", "bad_request", "one line", Publish{Kind: "doc", Title: "a\nb", Files: one("index.md", "a")}},
		{"a title too long", "bad_request", "one line", Publish{Kind: "doc", Title: strings.Repeat("t", artifact.MaxTitle+1), Files: one("index.md", "a")}},
		{"a note too long", "bad_request", "a note", Publish{Kind: "doc", Title: "x", Note: strings.Repeat("n", artifact.MaxNote+1), Files: one("index.md", "a")}},
		{"no files", "too_big", "1 to 200 files", Publish{Kind: "doc", Title: "x"}},
		{"too many files", "too_big", "1 to 200 files", Publish{Kind: "doc", Title: "x", Files: many}},
		{"a path out of its folder", "bad_request", "..", Publish{Kind: "doc", Title: "x", Files: one("../index.md", "a")}},
		{"a hidden file", "bad_request", ".env", Publish{Kind: "doc", Title: "x", Files: one(".env", "a")}},
		{"a page with no index.html", "bad_request", "index.html", Publish{Kind: "html", Title: "x", Files: one("page.html", "a")}},
		{"a doc with two pages and no index.md", "bad_request", "found 2", Publish{Kind: "doc", Title: "x", Files: append(one("a.md", "a"), one("b.md", "b")...)}},
		{"a secret's value", "secret", "index.md line 2", Publish{Kind: "doc", Title: "x", Files: one("index.md", "# Keys\ntoken ghp_"+strings.Repeat("a", 36))}},
		{"a file named like secrets", "secret", "named like a file of secrets", Publish{Kind: "doc", Title: "x", Files: append(one("index.md", "a"), one("id_rsa", "x")...)}},
	} {
		_, err := check(&c.p)
		if codeOf(err) != c.code || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %s saying %q", c.name, err, c.code, c.says)
		}
	}
}

func TestCheckTrimsAndFindsTheEntry(t *testing.T) {
	t.Parallel()
	p := Publish{Kind: "doc", Title: "  Q4 plan ", Note: " first ", Files: append(one("notes/plan.md", "# Plan"), one("chart.svg", "<svg/>")...)}
	entry, err := check(&p)
	if err != nil || entry != "notes/plan.md" || p.Title != "Q4 plan" || p.Note != "first" {
		t.Fatalf("entry %q, title %q, note %q, err %v", entry, p.Title, p.Note, err)
	}
	if entry, err := check(&Publish{Kind: "html", Title: "x", Files: append(one("index.html", "<p>"), one("app.js", "1")...)}); err != nil || entry != "index.html" {
		t.Fatalf("html entry %q, %v", entry, err)
	}
}
