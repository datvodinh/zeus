package state

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

type noHost struct{}

func (noHost) Repo(context.Context, string) (seam.Repo, error) {
	return nil, errors.New("no git host in this test")
}
func (noHost) Changed(context.Context, string) {}
func (noHost) Hold(context.Context, string, []store.StateHold) (string, error) {
	return "", errors.New("no Inbox in this test")
}

// newService is the writer with no database: for what answers before the store is asked.
func newService() *Service {
	return New(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), noHost{})
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
}

func TestFileNamesLiveUnderTheStateFolder(t *testing.T) {
	t.Parallel()
	if got := File("memory/a.md"); got != ".zeus/memory/a.md" {
		t.Errorf("File = %q", got)
	}
	if InstructionsFile != ".zeus/instructions.md" {
		t.Errorf("InstructionsFile = %q", InstructionsFile)
	}
	if got := ThreadFile("th_1"); got != ".zeus/threads/th_1.md" {
		t.Errorf("ThreadFile = %q", got)
	}
}

var badPaths = []string{
	"", "/", "instructions.md", "/.zeus/a.md", ".zeus", ".zeus/", ".zeusx/a.md", ".zeus/../README.md", ".zeus/a/../../b",
	".zeus//a.md", ".zeus/./a.md", ".zeus/a/", "../.zeus/a.md", "src/.zeus/a.md", ".zeus/a/../b.md",
}

func TestWriteAndDeleteRefuseAPathOutsideTheStateFolder(t *testing.T) {
	t.Parallel()
	s := newService()
	ctx := context.Background()
	for _, p := range badPaths {
		wantCode(t, s.Write(ctx, "p1", p, []byte("x"), "m"), "bad_request")
		wantCode(t, s.Delete(ctx, "p1", p, "m"), "bad_request")
	}
}

func TestCheckPathAcceptsFilesUnderTheStateFolder(t *testing.T) {
	t.Parallel()
	s := newService()
	for _, p := range []string{".zeus/a.md", ".zeus/memory/deep/er/a.md", ".zeus/..a", ".zeus/a..b/c", InstructionsFile, ThreadFile("th_1")} {
		if err := s.checkPath(p); err != nil {
			t.Errorf("checkPath(%q): %v", p, err)
		}
	}
}

func TestWriteRefusesASecret(t *testing.T) {
	t.Parallel()
	s := newService()
	secret := []byte("deploy with AKIAIOSFODNN7EXAMPLE")
	err := s.Write(context.Background(), "p1", ".zeus/notes.md", secret, "m")
	wantCode(t, err, "secret_in_state")
	if !strings.Contains(err.Error(), ".zeus/notes.md") {
		t.Errorf("the refusal does not name the file: %v", err)
	}
}

func TestTheLongestImporterPrefixWins(t *testing.T) {
	t.Parallel()
	s := newService()
	var got string
	imp := func(name string) Import {
		return func(context.Context, string, string, []byte, bool, string) error { got = name; return nil }
	}
	s.Importer(".zeus/", imp("state"))
	s.Importer(".zeus/memory/", imp("memory"))
	s.Importer(".zeus/memory/rules/", imp("rules"))
	for p, want := range map[string]string{
		".zeus/memory/rules/a.md": "rules", ".zeus/memory/facts/a.md": "memory", ".zeus/policy.yaml": "state",
	} {
		got = ""
		if f := s.importer(p); f == nil || f(context.Background(), "", "", nil, false, "") != nil || got != want {
			t.Errorf("importer(%q) is %q, want %q", p, got, want)
		}
	}
	if s.importer("src/a.go") != nil {
		t.Error("a path under no prefix has an importer")
	}
}

func TestTheWritersOwnVersionIsRecognized(t *testing.T) {
	t.Parallel()
	write := store.StateChange{Body: []byte("a")}
	removal := store.StateChange{Deleted: true}
	sent := store.StateChange{Body: []byte("b"), Pushing: BlobSHA([]byte("a"))}
	for _, c := range []struct {
		name string
		c    store.StateChange
		now  string
		want bool
	}{
		{"what it waits to write", write, BlobSHA([]byte("a")), true},
		{"another version", write, BlobSHA([]byte("x")), false},
		{"a removal, gone", removal, "", true},
		{"a removal, still there", removal, BlobSHA([]byte("a")), false},
		{"what it sent before a newer write", sent, BlobSHA([]byte("a")), true},
		{"the newer write", sent, BlobSHA([]byte("b")), true},
	} {
		if got := ours(c.c, c.now); got != c.want {
			t.Errorf("%s: ours = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestInstructionsOfAProjectWithNoRepositoryAreTheRecords(t *testing.T) {
	t.Parallel()
	got := newService().Instructions(context.Background(), store.Project{ID: "p1", Instructions: "be brief"})
	if got != "be brief" {
		t.Fatalf("Instructions = %q", got)
	}
}

func TestKickNeverBlocks(t *testing.T) {
	t.Parallel()
	s := newService()
	done := make(chan struct{})
	go func() {
		for range 100 {
			s.Kick()
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Kick blocked with nobody reading")
	}
}

func TestBlobSHAIsGitsNameForTheBody(t *testing.T) {
	t.Parallel()
	// The values git hash-object prints for these bodies.
	for body, want := range map[string]string{
		"":              "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391",
		"hello\n":       "ce013625030ba8dba906f756967f9e9ca394464a",
		"hello world\n": "3b18e512dba79e4c8300dd08aeb37f8e728b8dad",
	} {
		if got := BlobSHA([]byte(body)); got != want {
			t.Errorf("BlobSHA(%q) = %s, want %s", body, got, want)
		}
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Deploy on Fridays":            "deploy-on-fridays",
		"  --Hello,   World!!  ":       "hello-world",
		"v2.0 release_notes":           "v2-0-release-notes",
		"":                             "",
		"!!! ???":                      "",
		"日本語":                          "",
		"Café au lait":                 "caf-au-lait",
		"a":                            "a",
		strings.Repeat("a", 48):        strings.Repeat("a", 48),
		strings.Repeat("a", 100):       strings.Repeat("a", 48),
		strings.Repeat("a", 47) + " b": strings.Repeat("a", 47),
		strings.Repeat("ab ", 40):      strings.TrimSuffix(strings.Repeat("ab-", 16), "-"),
	}
	for in, want := range cases {
		got := Slug(in)
		if got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
		if len(got) > 48 || strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") {
			t.Errorf("Slug(%q) = %q is too long or has a dash at an end", in, got)
		}
	}
}

func TestThreadSummaryFile(t *testing.T) {
	t.Parallel()
	started := time.Date(2026, 3, 1, 9, 0, 0, 0, time.FixedZone("east", 7*3600))
	resolved := time.Date(2026, 3, 2, 10, 30, 0, 0, time.UTC)
	th := store.Thread{ID: "th_1", Title: `Fix "login": now`, Goal: "line one\nline two", CreatedAt: pgtype.Timestamptz{Time: started, Valid: true}}
	got := threadSummary(th, "  It works.\n\n", resolved)
	want := "---\nthread: th_1\ntitle: \"Fix \\\"login\\\": now\"\ngoal: \"line one\\nline two\"\n" +
		"started: 2026-03-01T02:00:00Z\nresolved: 2026-03-02T10:30:00Z\n---\n\nIt works.\n"
	if got != want {
		t.Fatalf("threadSummary =\n%s\nwant\n%s", got, want)
	}
}

func TestThreadSummaryWithoutASummaryOrAStartSaysSo(t *testing.T) {
	t.Parallel()
	got := threadSummary(store.Thread{ID: "th_2"}, " \n ", time.Unix(0, 0))
	if strings.Contains(got, "started:") {
		t.Errorf("a thread with no start time has a started line:\n%s", got)
	}
	if !strings.HasSuffix(got, "---\n\n(No summary.)\n") {
		t.Errorf("an empty summary is not marked:\n%s", got)
	}
	if !strings.Contains(got, `title: ""`) {
		t.Errorf("an empty title is not quoted:\n%s", got)
	}
}

func TestThreadSummaryKeepsFrontMatterOnOneLineEach(t *testing.T) {
	t.Parallel()
	got := threadSummary(store.Thread{ID: "th_3", Title: "a\n---\nresolved: never", Goal: "x: y\n# z"}, "s", time.Unix(0, 0))
	head, _, _ := strings.Cut(strings.TrimPrefix(got, "---\n"), "---\n")
	if n := strings.Count(head, "\n"); n != 4 {
		t.Fatalf("the front matter has %d lines, want 4:\n%s", n, head)
	}
}

func TestOneLine(t *testing.T) {
	t.Parallel()
	if got := oneLine("  a\n b\t\tc  "); got != "a b c" {
		t.Errorf("oneLine = %q", got)
	}
	if got := oneLine(strings.Repeat("é", 60)); got != strings.Repeat("é", 60) {
		t.Errorf("60 characters were cut")
	}
	if got := oneLine(strings.Repeat("é", 61)); got != strings.Repeat("é", 60)+"…" {
		t.Errorf("61 characters became %q", got)
	}
	if got := oneLine(""); got != "" {
		t.Errorf("oneLine of nothing = %q", got)
	}
}
