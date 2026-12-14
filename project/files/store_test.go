package files

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCleanFilePathAcceptsRelativePaths(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, in string
		writing  bool
		want     string
	}{
		{"plain", "notes/plan.md", true, "notes/plan.md"},
		{"leading dot slash is dropped", "./notes/plan.md", true, "notes/plan.md"},
		{"surrounding space is dropped", "  a.txt\n", true, "a.txt"},
		{"512 bytes is the longest", strings.Repeat("a", 512), true, strings.Repeat("a", 512)},
		{"hidden file", ".env.example", true, ".env.example"},
		{"trash is a path like any other", ".trash/a.txt", true, ".trash/a.txt"},
		{"README.md may be read", "README.md", false, "README.md"},
		{"memory may be read", "memory/rules.md", false, "memory/rules.md"},
		{"a nested README.md is a stored file", "docs/README.md", true, "docs/README.md"},
		{"a file named memory is a stored file", "memory", true, "memory"},
		{"dots inside a name", "a..b/c...d", true, "a..b/c...d"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := cleanFilePath(c.in, c.writing)
			if err != nil {
				t.Fatalf("cleanFilePath(%q) refused: %v", c.in, err)
			}
			if got != c.want {
				t.Fatalf("cleanFilePath(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestCleanFilePathRefusesWhatLeavesTheFolder(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, in string
		writing  bool
	}{
		{"empty", "", false},
		{"only space", "   ", false},
		{"only dot slash", "./", false},
		{"dot", ".", false},
		{"absolute", "/etc/passwd", false},
		{"parent", "..", false},
		{"parent prefix", "../x", false},
		{"parent after dot slash", "./../x", false},
		{"parent in the middle", "a/../../x", false},
		{"parent that stays inside", "a/../b", false},
		{"dot part", "a/./b", false},
		{"double slash", "a//b", false},
		{"trailing slash", "a/", false},
		{"backslash", `a\b`, false},
		{"windows parent", `..\x`, false},
		{"nul byte", "a\x00b", false},
		{"513 bytes", strings.Repeat("a", 513), false},
		{"oversized", strings.Repeat("a/", 1<<16) + "x", false},
		{"README.md is rendered", "README.md", true},
		{"memory is rendered", "memory/rules.md", true},
		{"memory through dot slash", "./memory/x.md", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := cleanFilePath(c.in, c.writing)
			if err == nil {
				t.Fatalf("cleanFilePath(%q) = %q, want a refusal", c.in, got)
			}
			wantCode(t, err, "bad_request")
		})
	}
}

func TestGeneratedPathIsMemoryAndTheRootReadme(t *testing.T) {
	t.Parallel()
	for p, want := range map[string]bool{
		"README.md": true, "memory/rules.md": true, "memory/a/b": true,
		"readme.md": false, "docs/README.md": false, "memory": false, "memory.md": false, "notes/memory/x": false,
	} {
		if got := generatedPath(p); got != want {
			t.Errorf("generatedPath(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestShaHexIsTheLowercaseSha256(t *testing.T) {
	t.Parallel()
	if got := shaHex(nil); got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Errorf("shaHex(nil) = %s", got)
	}
	if got := shaHex([]byte("abc")); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("shaHex(abc) = %s", got)
	}
}

func TestSizeWordPicksTheUnit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0 bytes"},
		{1, "1 bytes"},
		{1023, "1023 bytes"},
		{1024, "1 KB"},
		{1536, "1 KB"},
		{1<<20 - 1, "1023 KB"},
		{1 << 20, "1.0 MB"},
		{3 << 19, "1.5 MB"},
		{fileMax, "25.0 MB"},
		{projectFileMax, "2048.0 MB"},
	}
	for _, c := range cases {
		if got := sizeWord(c.n); got != c.want {
			t.Errorf("sizeWord(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

// A Service without a store: every refusal below is decided before the first query.
func bare() (*Service, *fakeHost) {
	h := &fakeHost{}
	return New(nil, nil, h, nil), h
}

func TestPutFileRefusesBadAndRenderedPathsBeforeStoring(t *testing.T) {
	t.Parallel()
	s, h := bare()
	for _, p := range []string{"", "../x", "/abs", "README.md", "memory/rules.md", ".trash/a.txt", "./.trash/a.txt"} {
		_, conflict, err := s.putFile(context.Background(), "p1", p, -1, strings.NewReader("x"), "human", "", "you")
		if err == nil {
			t.Fatalf("putFile(%q) stored the file", p)
		}
		wantCode(t, err, "bad_request")
		if conflict {
			t.Errorf("putFile(%q) reported a conflict copy for a refused path", p)
		}
	}
	if got := h.changes(); len(got) != 0 {
		t.Errorf("a refused write told the apps: %v", got)
	}
}

func TestTrashFileRefusesBadAndRenderedPaths(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, p := range []string{"", "..", "a/../b", "README.md", "memory/knowledge.md"} {
		wantCode(t, s.trashFile(context.Background(), "p1", p, -1), "bad_request")
	}
}

func TestReadFileRefusesBadPathsAndWritesNothing(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, p := range []string{"", "../secret", "/etc/passwd", "a\x00"} {
		var buf bytes.Buffer
		wantCode(t, s.readFile(context.Background(), "p1", nil, p, &buf), "bad_request")
		if buf.Len() != 0 {
			t.Errorf("readFile(%q) wrote %d bytes before refusing", p, buf.Len())
		}
	}
}
