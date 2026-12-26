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
	// keeping ends what keeps the database up, and waits until that has closed it; nil when nothing does.
	keeping func()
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

// Ensure has the database opened in the background and kept up until Close, unless it is already.
func (s *Service) Ensure(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keeping != nil {
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	closed, end := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})
	s.keeping, s.state = func() { cancel(); end(); <-done }, "starting"
	go func() {
		defer close(done)
		s.keep(ctx, closed)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.keeping, s.state, s.err, s.url = nil, "", "", ""
	}()
}

// keep opens the database, and opens it again when that failed or when a Postgres of the daemon's own has ended: nobody
// else starts that one. What is open stays open until closed ends, also when ctx, the daemon's life, is over before.
func (s *Service) keep(ctx, closed context.Context) {
	for pause := time.Second; ctx.Err() == nil; pause = min(2*pause, time.Minute) {
		began := time.Now()
		srv, err := s.open(ctx)
		if err != nil {
			s.log.Error("records", "err", err)
			s.says("failed", err.Error())
		} else {
			srv.lasts(closed)
			if s.cfg.Closed != nil {
				s.cfg.Closed()
			}
			if closed.Err() != nil {
				srv.stop()
				return
			}
			s.log.Warn("the database has ended, so it is started again")
			s.says("starting", "")
		}
		if time.Since(began) > time.Minute {
			pause = time.Second
		}
		select {
		case <-time.After(pause):
		case <-ctx.Done():
		}
	}
}

// says is how the records are while they are not open.
func (s *Service) says(state, err string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state, s.err, s.url = state, err, ""
}

func (s *Service) open(ctx context.Context) (srv *server, err error) {
	url := s.cfg.URL
	if url == "" {
		if srv, err = start(ctx, s.cfg, s.log); err != nil {
			return nil, err
		}
		url = srv.url
	}
	engine, since, err := prepare(ctx, url)
	var schema int64
	if err == nil && s.cfg.Opened != nil {
		schema, err = s.cfg.Opened(ctx, url)
	}
	if err != nil {
		srv.stop()
		return nil, err
	}
	// The folder is the mark that this computer keeps records, also when the database is one it was given.
	_ = os.MkdirAll(s.cfg.Dir, 0o700)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state, s.err, s.engine, s.since, s.schema, s.url = "ready", "", engine, since, schema, url
	s.log.Info("records ready", "engine", engine, "managed", srv != nil)
	return srv, nil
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
	keeping := s.keeping
	s.mu.Unlock()
	if keeping != nil {
		keeping()
	}
}
