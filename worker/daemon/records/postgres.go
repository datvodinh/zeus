package records

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// server is a Postgres the daemon started: its own data folder, loopback only, one password in the state folder.
type server struct {
	url  string
	bin  string
	data string
	// pid is the postmaster this daemon started. A newer daemon may have replaced it since; stop leaves that one be.
	pid string
	log *slog.Logger
}

// start makes the data folder on first use and starts Postgres on a free loopback port.
func start(ctx context.Context, cfg Config, log *slog.Logger) (*server, error) {
	if runtime.GOOS != "windows" && os.Geteuid() == 0 {
		return nil, errors.New("the database does not run as root: run the daemon as a user, or give it a database with -records-url")
	}
	bin := cfg.BinDir
	if bin == "" {
		var err error
		if bin, err = binaries(ctx, cfg.CacheDir, log); err != nil {
			return nil, fmt.Errorf("get Postgres: %w", err)
		}
	}
	if err := os.MkdirAll(cfg.Dir, 0o700); err != nil {
		return nil, err
	}
	data := filepath.Join(cfg.Dir, "data")
	pwFile := filepath.Join(cfg.Dir, "password")
	if _, err := os.Stat(filepath.Join(data, "PG_VERSION")); err != nil {
		// A folder initdb did not finish is of no use: start it again.
		_ = os.RemoveAll(data)
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		if err := os.WriteFile(pwFile, []byte(hex.EncodeToString(b)+"\n"), 0o600); err != nil {
			return nil, err
		}
		if out, err := run(ctx, bin, "initdb", "-D", data, "-U", "records", "--pwfile", pwFile, "--auth=scram-sha-256", "-E", "UTF8", "--locale=C"); err != nil {
			_ = os.RemoveAll(data)
			return nil, fmt.Errorf("initdb: %w: %s", err, out)
		}
		conf := "\n# Set by the daemon: this computer only, small.\nlisten_addresses = '127.0.0.1'\nunix_socket_directories = ''\nmax_connections = 40\nshared_buffers = 64MB\n"
		f, err := os.OpenFile(filepath.Join(data, "postgresql.conf"), os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		_, werr := f.WriteString(conf)
		if cerr := f.Close(); werr != nil || cerr != nil {
			return nil, errors.Join(werr, cerr)
		}
	}
	pw, err := os.ReadFile(pwFile)
	if err != nil {
		return nil, err
	}
	// One left running by a daemon that died holds the folder: stop it and start our own.
	if _, err := run(ctx, bin, "pg_ctl", "status", "-D", data); err == nil {
		_, _ = run(ctx, bin, "pg_ctl", "stop", "-D", data, "-m", "fast", "-w")
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	// Not cut short: a Postgres that comes up after that would have nobody to stop it.
	if out, err := run(context.WithoutCancel(ctx), bin, "pg_ctl", "start", "-D", data, "-w", "-t", "60", "-l", filepath.Join(cfg.Dir, "postgres.log"), "-o", fmt.Sprintf("-p %d", port)); err != nil {
		return nil, fmt.Errorf("start Postgres: %w: %s", err, out)
	}
	u := url.URL{
		Scheme: "postgres", User: url.UserPassword("records", strings.TrimSpace(string(pw))),
		Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), Path: "/postgres", RawQuery: "sslmode=disable",
	}
	return &server{url: u.String(), bin: bin, data: data, pid: postmaster(data), log: log}, nil
}

// postmaster is the process id in the data folder's lock file; empty when nothing runs there.
func postmaster(data string) string {
	b, err := os.ReadFile(filepath.Join(data, "postmaster.pid"))
	if err != nil {
		return ""
	}
	pid, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(pid)
}

// lasts waits until this Postgres has ended or ctx has, whichever is first. A database the daemon was given is nil here: it
// is up to whoever runs it.
func (s *server) lasts(ctx context.Context) {
	if s == nil {
		<-ctx.Done()
		return
	}
	if c, err := pgx.Connect(ctx, s.url); err == nil {
		_, _ = c.WaitForNotification(ctx) // nobody sends one, so this is over when the connection is
		_ = c.Close(context.WithoutCancel(ctx))
	}
}

func (s *server) stop() {
	if s == nil || s.pid == "" || postmaster(s.data) != s.pid {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := run(ctx, s.bin, "pg_ctl", "stop", "-D", s.data, "-m", "fast", "-w"); err != nil {
		s.log.Warn("stop Postgres", "err", err, "out", out)
	}
}

func run(ctx context.Context, bin, name string, args ...string) (string, error) {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	// The output goes to a file, not a pipe: on Windows the postgres that pg_ctl start leaves running keeps pg_ctl's
	// handles, and a pipe would make this call wait on the server rather than on pg_ctl.
	f, err := os.CreateTemp("", "pg_ctl-*.out")
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close(); _ = os.Remove(f.Name()) }()
	cmd := exec.CommandContext(ctx, filepath.Join(bin, name), args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, f, f
	cmd.Env = append(os.Environ(), "LC_ALL=C", "TZ=UTC")
	err = cmd.Run()
	out, rerr := os.ReadFile(f.Name())
	if err == nil {
		err = rerr
	}
	return strings.TrimSpace(string(out)), err
}

func freePort() (int, error) {
	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}
