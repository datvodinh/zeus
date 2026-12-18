//go:build unix

package records

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// fakePostgres is a folder of initdb and pg_ctl scripts that keep the files the real ones would and write down
// each call. The tests here pin what the daemon asks of them; a real Postgres is the integration test's.
func fakePostgres(t *testing.T) (bin, calls string) {
	t.Helper()
	bin = t.TempDir()
	calls = filepath.Join(bin, "calls.log")
	initdb := `#!/bin/sh
echo "initdb $*" >> "` + calls + `"
while [ $# -gt 0 ]; do [ "$1" = "-D" ] && data="$2"; shift; done
[ -n "$FAKE_INITDB_FAILS" ] && { mkdir -p "$data"; echo "half" > "$data/half"; echo "no locale" >&2; exit 1; }
mkdir -p "$data" && echo 17 > "$data/PG_VERSION" && echo "# stock" > "$data/postgresql.conf"
`
	pgctl := `#!/bin/sh
echo "pg_ctl $*" >> "` + calls + `"
verb="$1"; shift
while [ $# -gt 0 ]; do [ "$1" = "-D" ] && data="$2"; shift; done
case "$verb" in
  status) [ -f "$data/postmaster.pid" ] ;;
  start) echo 4242 > "$data/postmaster.pid" ;;
  stop) rm -f "$data/postmaster.pid" ;;
esac
`
	for name, body := range map[string]string{"initdb": initdb, "pg_ctl": pgctl} {
		writeScript(t, filepath.Join(bin, name), body)
	}
	return bin, calls
}

// writeScript writes a script a test then runs. No test forks while it is open for writing: a child that inherits
// the descriptor makes the script's own exec fail with "text file busy", and stop then calls nothing (2 runs in 1500).
func writeScript(t *testing.T, path, body string) {
	t.Helper()
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
}

func callsOf(t *testing.T, calls string) []string {
	t.Helper()
	b, err := os.ReadFile(calls)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func skipRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("the database does not run as root")
	}
}

func TestStartClearsAFolderInitdbDidNotFinish(t *testing.T) {
	skipRoot(t)
	bin, calls := fakePostgres(t)
	dir := filepath.Join(t.TempDir(), "records")
	t.Setenv("FAKE_INITDB_FAILS", "1")
	_, err := start(context.Background(), Config{Dir: dir, BinDir: bin}, quiet())
	if err == nil || !strings.Contains(err.Error(), "initdb") || !strings.Contains(err.Error(), "no locale") {
		t.Fatalf("err %v, want initdb's own words", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data")); err == nil {
		t.Fatal("the half-made data folder was kept")
	}
	if cs := callsOf(t, calls); len(cs) != 1 {
		t.Fatalf("calls %q: nothing may start after initdb failed", cs)
	}
}

func TestStopLeavesAPostmasterItDidNotStart(t *testing.T) {
	t.Parallel()
	bin, calls := fakePostgres(t)
	data := t.TempDir()
	lock := filepath.Join(data, "postmaster.pid")
	if err := os.WriteFile(lock, []byte("5000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, pid := range []string{"", "4242"} {
		(&server{bin: bin, data: data, pid: pid, log: quiet()}).stop()
		if cs := callsOf(t, calls); len(cs) != 0 {
			t.Fatalf("pid %q: stopped a postmaster that is not ours: %q", pid, cs)
		}
	}
	(&server{bin: bin, data: data, pid: "5000", log: quiet()}).stop()
	cs := callsOf(t, calls)
	if len(cs) != 1 || !strings.HasPrefix(cs[0], "pg_ctl stop -D "+data) || !strings.Contains(cs[0], "-m fast") {
		t.Fatalf("calls %q", cs)
	}
	if _, err := os.Stat(lock); err == nil {
		t.Fatal("our postmaster was not stopped")
	}
}

func TestCloseStopsTheDatabaseTheDaemonRuns(t *testing.T) {
	t.Parallel()
	bin, calls := fakePostgres(t)
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "postmaster.pid"), []byte("4242\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(Config{Dir: t.TempDir()}, quiet())
	s.state, s.url, s.server = "ready", "postgres://x", &server{bin: bin, data: data, pid: "4242", log: quiet()}
	s.Close()
	if cs := callsOf(t, calls); len(cs) != 1 || !strings.HasPrefix(cs[0], "pg_ctl stop") {
		t.Fatalf("calls %q", cs)
	}
	if s.Info() != nil || s.URL() != "" {
		t.Fatalf("after Close: %v %q", s.Info(), s.URL())
	}
}
