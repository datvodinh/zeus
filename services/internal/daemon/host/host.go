// Package host is the project side on a computer that holds projects' records (ADR 0007): the same assembly the
// broker runs (internal/project/side), on this computer's own records database.
package host

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
	"example.com/app/services/internal/project/blob"
	"example.com/app/services/internal/project/side"
)

// Service runs the project side once the records are open.
type Service struct {
	dir string
	log *slog.Logger
	// tun is this computer's end of the tunnel to the broker; online is the connected computers as the broker
	// last said, and mirroring takes one mirror at a time.
	tun       *tunnel.Tunnel
	online    *computers.Online
	mirroring sync.Mutex

	mu     sync.Mutex
	side   *side.Side
	pool   *pgxpool.Pool
	schema int64
	stop   context.CancelFunc
}

// New prepares the project side; dir is where it keeps files beside the database, and call reaches the broker.
// Nothing runs until Open.
func New(dir string, call Caller, log *slog.Logger) *Service {
	s := &Service{dir: dir, log: log, online: computers.NewOnline()}
	s.tun = s.uplink(call)
	return s
}

// Open brings the records at url to the newest schema and runs the project side on them until ctx ends or Close.
// It returns the schema's version. Opening twice keeps the first.
func (s *Service) Open(ctx context.Context, url string) (schema int64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.side != nil {
		return s.schema, nil
	}
	if schema, err = db.Up(url); err != nil {
		return 0, err
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return 0, err
	}
	blobs, err := blob.Open(filepath.Join(s.dir, "blobs"))
	if err != nil {
		pool.Close()
		return 0, err
	}
	// What the project side asks the control side is away until the tunnel carries it: the broker still runs the
	// work of every project, so nothing here asks yet. What it reads (your computers, the settings) is mirrored.
	c := away{}
	sd := side.New(side.Config{}.WithDefaults(), side.Deps{
		Pool: pool, Q: store.New(pool), Log: eventlog.New(pool), Blobs: blobs, Online: s.online, Logger: s.log,
		Leases: c, Logins: c, Credentials: c, Models: c, StepUp: c, GitHub: c, Control: c,
	})
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	sd.Start(run)
	go tick(run, sd)
	s.side, s.pool, s.schema, s.stop = sd, pool, schema, stop
	s.log.Info("project side running", "schema", schema)
	go s.Hello(run)
	return schema, nil
}

func tick(ctx context.Context, sd *side.Side) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			sd.Tick(ctx)
		}
	}
}

// Side is the running project side; nil until Open.
func (s *Service) Side() *side.Side {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.side
}

// Close stops the project side and lets go of the database.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.side == nil {
		return
	}
	s.stop()
	s.pool.Close()
	s.side, s.pool = nil, nil
}
