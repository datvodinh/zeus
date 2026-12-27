// Package stack starts the real broker, coordinator and daemons (with the fake harness) for end-to-end tests.
package stack

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// Root is the repository root.
var Root = func() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(f), "..", "..", ".."))
}()

// RecordsVersion is the version of the records' newest migration: the frozen set runs on into records/.
func RecordsVersion(t testing.TB) int64 {
	t.Helper()
	var newest int64
	for _, set := range []string{"migrations", "records"} {
		names, err := filepath.Glob(filepath.Join(Root, "shared", "db", set, "*.sql"))
		if err != nil {
			t.Fatalf("migrations: %v", err)
		}
		for _, n := range names {
			v, err := strconv.ParseInt(filepath.Base(n)[:5], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			newest = max(newest, v)
		}
	}
	return newest
}

// AdminDB is the Postgres of e2e/compose.yaml.
var AdminDB = envOr("E2E_DATABASE_URL", "postgres://app:app-dev@127.0.0.1:54330/app?sslmode=disable")

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// The OpenBao of e2e/compose.yaml, on the loopback port it publishes, with its placeholder token.
const (
	BaoAddr  = "http://127.0.0.1:8210"
	baoToken = "dev-only-broker-token"
)

// BaoTokenFile holds the token every broker started here uses; ensureOpenBao writes it.
var BaoTokenFile string

// ensureOpenBao starts the dev stack's OpenBao, which a broker needs, and points every broker this process starts at
// it through BROKER_BAO_ADDR and BROKER_BAO_TOKEN_FILE.
func ensureOpenBao() error {
	file := filepath.Join(Root, "e2e", "compose.yaml")
	if _, err := exec.LookPath("docker"); err == nil || !baoUp() {
		if out, err := exec.Command("docker", "compose", "-f", file, "up", "-d", "--wait", "openbao").CombinedOutput(); err != nil {
			return fmt.Errorf("start openbao: %w\n%s", err, out)
		}
		// A container of its own each time: `up` starts the old one again, with the setup script of the checkout that
		// made it. One package at a time, since two cannot both initialize a new server.
		lock, err := os.OpenFile(filepath.Join(os.TempDir(), "e2e-openbao.lock"), os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return err
		}
		defer func() { _ = lock.Close() }()
		if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
			return fmt.Errorf("lock the setup of openbao: %w", err)
		}
		if out, err := exec.Command("docker", "compose", "-f", file, "run", "--rm", "-T", "--no-deps", "openbao-init").CombinedOutput(); err != nil {
			return fmt.Errorf("set openbao up: %w\n%s", err, out)
		}
	}
	BaoTokenFile = filepath.Join(binDir, "bao-token")
	if err := os.WriteFile(BaoTokenFile, []byte(baoToken+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.Setenv("BROKER_BAO_ADDR", BaoAddr); err != nil {
		return err
	}
	return os.Setenv("BROKER_BAO_TOKEN_FILE", BaoTokenFile)
}

// baoUp says an OpenBao answers at BaoAddr unsealed: on a computer with no Docker (the Mac runner), one it started.
func baoUp() bool {
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get(BaoAddr + "/v1/sys/health")
	if err != nil {
		return false
	}
	_ = r.Body.Close()
	return r.StatusCode == http.StatusOK
}

// DaemonAt builds the daemon reporting the given version into dir/name.
func DaemonAt(t testing.TB, version, dir, name string) string {
	t.Helper()
	return daemonWith(t, filepath.Join(dir, name), version)
}

func daemonWith(t testing.TB, out, version string, more ...string) string {
	t.Helper()
	args := append([]string{"build", "-ldflags", "-X example.com/app/shared/common.Version=" + version, "-o", out}, more...)
	cmd := exec.Command("go", append(args, "./cmd/daemon")...)
	cmd.Dir = filepath.Join(Root, "worker", "daemon")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build a daemon of version %s: %v\n%s", version, err, b)
	}
	return out
}

// Upgrade is RestartWith on a broker of that version, as its next release is.
func (b *Broker) Upgrade(version string, args ...string) {
	b.t.Helper()
	b.bin = "broker-" + version
	cmd := exec.Command("go", "build", "-tags", "apicheck", "-ldflags", "-X example.com/app/shared/common.Version="+version, "-o", Bin(b.t, b.bin), "./cmd/broker")
	cmd.Dir = filepath.Join(Root, "broker")
	if out, err := cmd.CombinedOutput(); err != nil {
		b.t.Fatalf("build a broker of version %s: %v\n%s", version, err, out)
	}
	b.RestartWith(args...)
}

// NextDaemonAt builds the daemon of a release to come into dir/name: its records have one migration more than today's.
// Beside it today's daemon is the computer that has not updated yet. It returns the version its records go to.
func NextDaemonAt(t testing.TB, version, dir, name string) (string, int64) {
	t.Helper()
	schema := RecordsVersion(t) + 1
	at := t.TempDir()
	next := filepath.Join(at, "next.sql")
	if err := os.WriteFile(next, []byte("-- +goose Up\nALTER TABLE projects ADD COLUMN next text NOT NULL DEFAULT 'next';\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(Root, "shared", "db", "records", fmt.Sprintf("%05d_next.sql", schema)): next}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(at, "overlay.json")
	if err := os.WriteFile(file, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	return daemonWith(t, filepath.Join(dir, name), version, "-overlay", file), schema
}

func ensurePostgres() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	c, err := pgx.Connect(ctx, AdminDB)
	cancel()
	if err == nil {
		_ = c.Close(context.Background())
		return nil
	}
	cmd := exec.Command("docker", "compose", "-f", filepath.Join(Root, "e2e", "compose.yaml"), "up", "-d", "--wait", "database")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("start postgres: %w\n%s", err, out)
	}
	for range 60 {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		c, err := pgx.Connect(ctx, AdminDB)
		cancel()
		if err == nil {
			_ = c.Close(context.Background())
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("postgres did not come up")
}

// FreshDB creates an empty database and drops it after the test.
func FreshDB(t testing.TB) string {
	return database(t, func(context.Context, *pgx.Conn) (string, error) { return "", nil })
}

// The schemas of a migratedDB that wait for the first computers with records in it (recordsURL).
const readySchema, readySchemas = "ready_", 2

// migratedDB is a FreshDB as a broker's first start leaves it, with a few schemas for computers' records.
func migratedDB(t testing.TB) string {
	return database(t, func(ctx context.Context, c *pgx.Conn) (string, error) {
		name, err := dbtest.Ready(ctx, c, AdminDB, "broker", func(dsn string) error {
			if err := db.UpBroker(dsn, nil); err != nil {
				return err
			}
			for i := range readySchemas {
				if err := readyRecords(ctx, dsn, readySchema+strconv.Itoa(i)); err != nil {
					return err
				}
			}
			return nil
		})
		return " TEMPLATE " + name, err
	})
}

func readyRecords(ctx context.Context, dsn, schema string) error {
	c, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	_, err = c.Exec(ctx, "CREATE SCHEMA "+schema)
	if err := errors.Join(err, c.Close(ctx)); err != nil {
		return err
	}
	_, err = db.Up(dsn + "&search_path=" + schema)
	return err
}

func database(t testing.TB, from func(context.Context, *pgx.Conn) (string, error)) string {
	Bin(t, "broker") // builds and starts Postgres once
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "e2e_" + hex.EncodeToString(b)
	ctx := context.Background()
	c, err := pgx.Connect(ctx, AdminDB)
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	defer func() { _ = c.Close(ctx) }()
	template, err := from(ctx, c)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := c.Exec(ctx, "CREATE DATABASE "+name+template); err != nil {
		t.Fatalf("create db: %v", err)
	}
	t.Cleanup(func() {
		c, err := pgx.Connect(ctx, AdminDB)
		if err != nil {
			return
		}
		defer func() { _ = c.Close(ctx) }()
		_, _ = c.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
	})
	return strings.Replace(AdminDB, "/app?", "/"+name+"?", 1)
}

// handedPorts are the ports FreePort gave out in this process. The kernel may offer a port again as soon as its
// probe listener closes, so two stacks starting at once could be given the same one.
var handedPorts sync.Map

// FreePortLow and FreePortHigh are the range FreePort picks from: below the ephemeral ports of Linux (32768 up), macOS and Windows
// (49152 up), where every outbound connection takes its local port and could take one between probe and bind.
const FreePortLow, FreePortHigh = 20000, 32767

// FreePort picks a free localhost port, never the same one twice in a test process.
func FreePort(t testing.TB) int {
	for range 10000 {
		port := FreePortLow + mrand.IntN(FreePortHigh-FreePortLow+1)
		if _, taken := handedPorts.Load(port); taken {
			continue
		}
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		_ = l.Close()
		if _, taken := handedPorts.LoadOrStore(port, true); !taken {
			return port
		}
	}
	t.Fatal("no free port below the ephemeral range")
	return 0
}

// Proc is a running process with its log.
type Proc struct {
	Name string
	Cmd  *exec.Cmd
	Log  string
	done chan struct{}
	err  error
}

// Start runs a binary with extra env; it is killed when the test ends and its log is printed if the test failed.
func Start(t testing.TB, name, bin string, env []string, args ...string) *Proc {
	dir := t.TempDir()
	logPath := filepath.Join(dir, name+".log")
	lf, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = lf, lf
	if err := cmd.Start(); err != nil {
		t.Fatalf("start %s: %v", name, err)
	}
	p := &Proc{Name: name, Cmd: cmd, Log: logPath, done: make(chan struct{})}
	go func() { p.err = cmd.Wait(); _ = lf.Close(); close(p.done) }()
	t.Cleanup(func() {
		p.Stop()
		if t.Failed() || os.Getenv("E2E_LOGS") != "" {
			b, _ := os.ReadFile(logPath)
			t.Logf("---- %s log ----\n%s", name, tail(string(b), 120))
		}
	})
	return p
}

func tail(s string, n int) string {
	ls := strings.Split(s, "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// Stop ends the process (SIGTERM, then SIGKILL).
func (p *Proc) Stop() {
	select {
	case <-p.done:
		return
	default:
	}
	_ = p.Cmd.Process.Signal(os.Interrupt)
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		_ = p.Cmd.Process.Kill()
		<-p.done
	}
}

// Kill ends the process at once, like a machine losing power.
func (p *Proc) Kill() {
	_ = p.Cmd.Process.Kill()
	<-p.done
}

// Wait waits for exit.
func (p *Proc) Wait(d time.Duration) error {
	select {
	case <-p.done:
		return p.err
	case <-time.After(d):
		return fmt.Errorf("%s still running after %s", p.Name, d)
	}
}

// Output is the log so far.
func (p *Proc) Output() string {
	b, _ := os.ReadFile(p.Log)
	return string(b)
}

// Eventually polls until f is true.
func Eventually(t testing.TB, d time.Duration, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if f() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out after %s waiting for %s", d, what)
}
