//go:build integration

package records

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Needs a Postgres: RECORDS_TEST_URL names one to use as it is. Without it the daemon's own is started, which
// downloads the pinned build on first use (RECORDS_TEST_BIN names a folder of binaries to use instead).
func TestRecordsOpenOnARealPostgres(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "records")
	given := os.Getenv("RECORDS_TEST_URL")
	var openedWith string
	s := New(Config{Dir: dir, URL: given, BinDir: os.Getenv("RECORDS_TEST_BIN"), Opened: func(_ context.Context, url string) (int64, error) {
		openedWith = url
		return 42, nil
	}}, quiet())
	t.Cleanup(s.Close)
	s.Ensure(context.Background())
	in := settled(t, s)
	if in.State != "ready" {
		t.Fatalf("info %v", in)
	}
	if !strings.HasPrefix(in.Engine, "PostgreSQL ") || strings.Contains(strings.TrimPrefix(in.Engine, "PostgreSQL "), " ") {
		t.Fatalf("engine %q", in.Engine)
	}
	if in.Managed != (given == "") || in.Schema != 42 || in.SinceMs <= 0 || in.Error != "" {
		t.Fatalf("info %v", in)
	}
	if s.URL() == "" || s.URL() != openedWith || !s.Exists() {
		t.Fatalf("url %q, opened with %q, exists %v", s.URL(), openedWith, s.Exists())
	}
	// The day the database was made does not move when it is opened again.
	_, since, err := prepare(context.Background(), s.URL())
	if err != nil || since != in.SinceMs {
		t.Fatalf("since %d then %d (%v)", in.SinceMs, since, err)
	}
	// Ensure on records that are ready starts nothing.
	s.Ensure(context.Background())
	if again := s.Info(); again.State != "ready" {
		t.Fatalf("a second Ensure: %v", again)
	}
}
