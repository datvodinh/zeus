//go:build unix

package records

import (
	"bytes"
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return bin, calls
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

func TestStartMakesALoopbackOnlyDatabaseWithItsOwnPassword(t *testing.T) {
	t.Parallel()
	skipRoot(t)
	bin, calls := fakePostgres(t)
	dir := filepath.Join(t.TempDir(), "records")
	srv, err := start(context.Background(), Config{Dir: dir, BinDir: bin}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	pw, err := os.ReadFile(filepath.Join(dir, "password"))
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{48}\n$`).Match(pw) {
		t.Fatalf("password file %q, %v", pw, err)
	}
	if st, _ := os.Stat(filepath.Join(dir, "password")); st.Mode().Perm() != 0o600 {
		t.Fatalf("password file mode %v", st.Mode().Perm())
	}
	u, err := url.Parse(srv.url)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := u.User.Password()
	if u.Scheme != "postgres" || u.User.Username() != "records" || got != strings.TrimSpace(string(pw)) ||
		u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Path != "/postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatalf("url %s", srv.url)
	}
	conf, _ := os.ReadFile(filepath.Join(dir, "data", "postgresql.conf"))
	for _, want := range []string{"# stock", "listen_addresses = '127.0.0.1'", "unix_socket_directories = ''"} {
		if !strings.Contains(string(conf), want) {
			t.Fatalf("postgresql.conf lacks %q:\n%s", want, conf)
		}
	}
	cs := callsOf(t, calls)
	if len(cs) != 3 || !strings.HasPrefix(cs[0], "initdb ") || !strings.HasPrefix(cs[1], "pg_ctl status") || !strings.HasPrefix(cs[2], "pg_ctl start") {
		t.Fatalf("calls %q", cs)
	}
	for _, want := range []string{"-U records", "--auth=scram-sha-256", "--pwfile " + filepath.Join(dir, "password")} {
		if !strings.Contains(cs[0], want) {
			t.Fatalf("initdb call %q lacks %q", cs[0], want)
		}
	}
	if !strings.Contains(cs[2], "-o -p "+u.Port()) {
		t.Fatalf("start call %q does not use port %s", cs[2], u.Port())
	}
	if strings.Contains(strings.Join(cs, "\n"), strings.TrimSpace(string(pw))) {
		t.Fatal("the password is on a command line")
	}
	if srv.pid != "4242" {
		t.Fatalf("pid %q", srv.pid)
	}
}

func TestStartKeepsTheDataAndPasswordItHasAndStopsADatabaseLeftRunning(t *testing.T) {
	t.Parallel()
	skipRoot(t)
	bin, calls := fakePostgres(t)
	dir := filepath.Join(t.TempDir(), "records")
	first, err := start(context.Background(), Config{Dir: dir, BinDir: bin}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	pw, _ := os.ReadFile(filepath.Join(dir, "password"))
	if err := os.Remove(calls); err != nil {
		t.Fatal(err)
	}
	// The first daemon died: its postmaster's lock file is still there.
	second, err := start(context.Background(), Config{Dir: dir, BinDir: bin}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, "password")); !bytes.Equal(again, pw) {
		t.Fatal("the password changed on a second start")
	}
	a, _ := url.Parse(first.url)
	b, _ := url.Parse(second.url)
	if pa, _ := a.User.Password(); func() bool { pb, _ := b.User.Password(); return pa != pb }() {
		t.Fatal("the second start's address has another password")
	}
	cs := callsOf(t, calls)
	if len(cs) != 3 || !strings.HasPrefix(cs[0], "pg_ctl status") || !strings.HasPrefix(cs[1], "pg_ctl stop") || !strings.HasPrefix(cs[2], "pg_ctl start") {
		t.Fatalf("calls %q, want status, stop, start and no initdb", cs)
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
