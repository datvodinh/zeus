package state

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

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
