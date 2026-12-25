// Package records is the database a coordinator's computer keeps its projects' records in. The daemon
// runs a Postgres of its own in the state folder, or uses one it was given, and opens it the first time this
// computer hosts a project.
package records

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/shared/gen/protocolv1"
)

// Config is where the records live.
type Config struct {
	// Dir is the records folder in the daemon's state folder.
	Dir string
	// URL is a database to use as it is; empty has the daemon run its own.
	URL string
	// BinDir holds Postgres binaries to run in place of the pinned download.
	BinDir string
	// CacheDir is where the pinned download is unpacked (the user's cache folder when empty).
	CacheDir string
	// Opened runs once the database answers, before the records count as ready: it brings the schema up to date,
	// starts what works on the records, and returns the schema's version.
	Opened func(ctx context.Context, url string) (schema int64, err error)
	// Closed runs before the database stops, and ends what Opened started.
	Closed func()
}

// Service opens the database once and keeps it up.
type Service struct {
	cfg Config
	log *slog.Logger

	mu     sync.Mutex
	state  string
	err    string
	engine string
	since  int64
	schema int64
	url    string
	server *server
	// opening ends what opens the database, and waits until it has; nil when nothing does.
	opening func()
	retryAt time.Time
}

// New prepares the records; nothing starts until Ensure.
func New(cfg Config, log *slog.Logger) *Service {
	return &Service{cfg: cfg, log: log}
}

// Exists says whether this computer opened a records database before: its own, or one it was given.
func (s *Service) Exists() bool {
	_, err := os.Stat(s.cfg.Dir)
	return err == nil
}

// Ensure opens the database in the background unless it is open or opening. A failure is tried again after a minute.
func (s *Service) Ensure(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opening != nil || s.state == "ready" || time.Now().Before(s.retryAt) {
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.opening, s.state, s.err = func() { cancel(); <-done }, "starting", ""
	go func() {
		defer close(done)
		defer cancel()
		s.open(ctx)
	}()
}

func (s *Service) open(ctx context.Context) {
	url, srv, err := s.cfg.URL, (*server)(nil), error(nil)
	if url == "" {
		srv, err = start(ctx, s.cfg, s.log)
		if err == nil {
			url = srv.url
		}
	}
	var engine string
	var since int64
	if err == nil {
		engine, since, err = prepare(ctx, url)
	}
	var schema int64
	if err == nil && s.cfg.Opened != nil {
		schema, err = s.cfg.Opened(ctx, url)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opening = nil
	if err != nil {
		if srv != nil {
			srv.stop()
		}
		s.state, s.err, s.retryAt = "failed", err.Error(), time.Now().Add(time.Minute)
		s.log.Error("records", "err", err)
		return
	}
	// The folder is the mark that this computer keeps records, also when the database is one it was given.
	_ = os.MkdirAll(s.cfg.Dir, 0o700)
	s.state, s.engine, s.since, s.schema, s.url, s.server = "ready", engine, since, schema, url, srv
	s.log.Info("records ready", "engine", engine, "managed", srv != nil)
}

// prepare connects and writes down when the database was first made.
func prepare(ctx context.Context, url string) (engine string, since int64, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	c, err := pgx.Connect(ctx, url)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()
	if _, err := c.Exec(ctx, `CREATE TABLE IF NOT EXISTS records_meta (one bool PRIMARY KEY DEFAULT true CHECK (one), created_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return "", 0, err
	}
	if _, err := c.Exec(ctx, `INSERT INTO records_meta DEFAULT VALUES ON CONFLICT DO NOTHING`); err != nil {
		return "", 0, err
	}
	var version string
	var created time.Time
	if err := c.QueryRow(ctx, `SELECT current_setting('server_version'), created_at FROM records_meta`).Scan(&version, &created); err != nil {
		return "", 0, err
	}
	if version == "" {
		return "", 0, errors.New("the database did not say what it is")
	}
	// "17.12 (Debian 17.12-1)" reads as "PostgreSQL 17.12".
	version, _, _ = strings.Cut(version, " ")
	return "PostgreSQL " + version, created.UnixMilli(), nil
}

// URL is how to connect once the records are ready; empty until then.
func (s *Service) URL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.url
}

// Info is the state of the records for the apps; nil when this computer never needed them.
func (s *Service) Info() *pb.Records {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == "" {
		return nil
	}
	return &pb.Records{State: s.state, Engine: s.engine, Managed: s.cfg.URL == "", Error: s.err, SinceMs: s.since, Schema: s.schema}
}

// Close lets go of the database, and stops it if it is the daemon's own. Ensure opens it again.
func (s *Service) Close() {
	s.mu.Lock()
	opening := s.opening
	s.mu.Unlock()
	if opening != nil {
		opening()
	}
	if s.cfg.Closed != nil {
		s.cfg.Closed()
	}
	s.mu.Lock()
	srv := s.server
	s.server, s.state, s.url, s.retryAt = nil, "", "", time.Time{}
	s.mu.Unlock()
	if srv != nil {
		srv.stop()
	}
}
