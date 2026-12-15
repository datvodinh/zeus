package records

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// settled polls until the records left "starting"; the first start on a runner fetches Postgres, so it waits minutes.
func settled(t *testing.T, s *Service) *pb.Records {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		if in := s.Info(); in != nil && in.State != "starting" {
			return in
		}
		if time.Now().After(deadline) {
			t.Fatal("the records never settled")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// deadURL is a database address nothing listens on.
func deadURL(t *testing.T) string {
	t.Helper()
	port, err := freePort()
	if err != nil {
		t.Fatal(err)
	}
	return "postgres://records:pw@" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/postgres?sslmode=disable&connect_timeout=5"
}

func TestInfoIsNilUntilTheRecordsAreNeeded(t *testing.T) {
	t.Parallel()
	s := New(Config{Dir: filepath.Join(t.TempDir(), "records")}, quiet())
	if s.Info() != nil || s.URL() != "" || s.Exists() {
		t.Fatalf("before Ensure: info %v url %q exists %v", s.Info(), s.URL(), s.Exists())
	}
	s.Close()
	if s.Info() != nil {
		t.Fatal("Close made up a state")
	}
}

func TestExistsFollowsTheRecordsFolder(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "records")
	s := New(Config{Dir: dir}, quiet())
	if s.Exists() {
		t.Fatal("exists with no folder")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if !s.Exists() {
		t.Fatal("does not exist with its folder there")
	}
}

func TestAGivenDatabaseThatDoesNotAnswerFailsAndIsNotTriedAgainAtOnce(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "records")
	var opened atomic.Int32
	s := New(Config{Dir: dir, URL: deadURL(t), Opened: func(context.Context, string) (int64, error) {
		opened.Add(1)
		return 7, nil
	}}, quiet())
	s.Ensure(context.Background())
	in := settled(t, s)
	if in.State != "failed" || in.Error == "" || in.Managed || in.Engine != "" || in.Schema != 0 || in.SinceMs != 0 {
		t.Fatalf("info %v", in)
	}
	if s.URL() != "" {
		t.Fatalf("a URL for records that are not ready: %q", s.URL())
	}
	if s.Exists() {
		t.Fatal("the folder marks records this computer never opened")
	}
	if opened.Load() != 0 {
		t.Fatal("Opened ran on a database that did not answer")
	}
	// Within the minute a second Ensure leaves the failure showing instead of starting over.
	s.Ensure(context.Background())
	if again := s.Info(); again.State != "failed" || again.Error != in.Error {
		t.Fatalf("a second Ensure at once: %v", again)
	}
	s.Close()
	if s.Info() != nil {
		t.Fatalf("after Close: %v", s.Info())
	}
}

func TestADatabaseAddressThatDoesNotParseFails(t *testing.T) {
	t.Parallel()
	for _, url := range []string{"not a url", "postgres://%zz", "http://127.0.0.1:1/x"} {
		s := New(Config{Dir: filepath.Join(t.TempDir(), "records"), URL: url}, quiet())
		s.Ensure(context.Background())
		if in := settled(t, s); in.State != "failed" || in.Error == "" {
			t.Fatalf("%q: %v", url, in)
		}
	}
}

func TestAManagedDatabaseWithNoBinariesFailsAndSaysItIsManaged(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("the database does not run as root")
	}
	dir := filepath.Join(t.TempDir(), "records")
	s := New(Config{Dir: dir, BinDir: filepath.Join(t.TempDir(), "no-postgres-here")}, quiet())
	s.Ensure(context.Background())
	in := settled(t, s)
	if in.State != "failed" || !in.Managed || in.Error == "" {
		t.Fatalf("info %v", in)
	}
	if _, err := os.Stat(filepath.Join(dir, "data")); err == nil {
		t.Fatal("a data folder initdb did not finish was left behind")
	}
}

func TestPostmasterReadsThePidFromTheLockFile(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"4242\n/var/data\n1700000000\n5432\n": "4242",
		"  77  \n":                            "77",
		"99":                                  "99",
		"":                                    "",
		"\n4242\n":                            "",
	}
	for body, want := range cases {
		data := t.TempDir()
		if err := os.WriteFile(filepath.Join(data, "postmaster.pid"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := postmaster(data); got != want {
			t.Errorf("%q: pid %q, want %q", body, got, want)
		}
	}
	if got := postmaster(t.TempDir()); got != "" {
		t.Fatalf("no lock file: %q", got)
	}
}

func TestFreePortIsOneThatCanBeListenedOn(t *testing.T) {
	t.Parallel()
	port, err := freePort()
	if err != nil || port <= 0 || port > 65535 {
		t.Fatalf("port %d, %v", port, err)
	}
	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("the free port cannot be listened on: %v", err)
	}
	_ = l.Close()
}
