// Package host is the project side on a computer that holds projects' records: the same assembly the
// broker runs (project/side), on this computer's own records database.
package host

import (
	"context"
	"crypto/ecdh"
	"log/slog"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/files"
	"example.com/app/project/side"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/computers"
	"example.com/app/shared/db"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/patient"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
	"example.com/app/worker/daemon/bucket"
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
	// announce is set by a hello: after the mirror that answers it, every project's row is sent again, so the apps
	// see the projects of a computer that came back.
	announce atomic.Bool
	// emits are the stored events on their way to the broker.
	emits chan *pb.StreamEvent

	mu     sync.Mutex
	side   *side.Side
	events *eventlog.Log
	pool   *pgxpool.Pool
	q      *store.Queries
	url    string
	schema int64
	stop   context.CancelFunc
	// passing are the HTTP requests the broker passed on that are not answered yet.
	passing map[string]*passing
	blobs   *blob.Store

	// taking is the project the broker is carrying here, if one is; moveMu takes its steps one at a time.
	moveMu sync.Mutex
	taking *taking
	// giving is the project the broker is carrying from here to another computer, if one is.
	giving *giving
	// copies are the projects this computer is the standby of.
	copies copies
	// lates are the reports of late records on their way out of here and in.
	lates lateState
	// Box is this computer's box key: a restore's data key arrives sealed for it.
	Box func() *ecdh.PrivateKey
	// Sign signs with this computer's machine key: the grants for the secrets its projects' runs get. Set once,
	// before Open.
	Sign func(msg []byte) []byte
	// Assets is the projects' bucket folders through this worker's keys, which write only its staging folder; set
	// once, before Open. A broker with no bucket gives no keys, and then a project's binaries stay sealed blobs.
	Assets *bucket.Store
	// Kept is told each project whose copy this computer now keeps as its standby; set once, before Open.
	Kept func(project string)
}

// New prepares the project side; dir is where it keeps files beside the database, and call reaches the broker.
// Nothing runs until Open.
func New(dir string, call Caller, log *slog.Logger) *Service {
	s := &Service{dir: dir, log: log, online: computers.NewOnline(), emits: make(chan *pb.StreamEvent, 4096), passing: map[string]*passing{}}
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
	// What the project side asks the control side goes through the tunnel; what it reads from it (your computers,
	// the settings) is mirrored into the records.
	c := &remote.Client{Sign: s.Sign, Ask: func(ctx context.Context, body []byte) ([]byte, error) {
		return s.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindControl, Body: body})
	}}
	elog := eventlog.New(pool)
	elog.Tap(func(ev *pb.StreamEvent) {
		select {
		case s.emits <- ev:
		default:
		}
	})
	q := store.New(patient.New(pool))
	sd := side.New(side.Config{}.WithDefaults(), side.Deps{
		Pool: pool, Q: q, Log: elog, Blobs: blobs, Assets: s.assets(ctx, c), Online: s.online, Logger: s.log,
		Leases: c, Logins: c, Credentials: c, Models: c, StepUp: c, GitHub: c, Control: c,
	})
	run, stop := context.WithCancel(context.WithoutCancel(ctx))
	// The writer waits for the broker's mirror (Hello).
	sd.State.Pause()
	sd.Start(run)
	go tick(run, sd)
	go s.forward(run)
	s.side, s.pool, s.q, s.url, s.events, s.schema, s.stop, s.blobs = sd, pool, q, url, elog, schema, stop, blobs
	s.log.Info("project side running", "schema", schema)
	go s.Hello(run)
	return schema, nil
}

// assets is the bucket when this worker can open it, else nil: read with its keys, written by the broker.
func (s *Service) assets(ctx context.Context, broker bucket.Broker) files.Assets {
	if s.Assets == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := s.Assets.Ready(ctx); err != nil {
		s.log.Info("the projects' binaries stay sealed blobs here", "why", err)
		return nil
	}
	return &bucket.Assets{Store: s.Assets, Broker: broker}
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

// elog is the project side's event log.
func (s *Service) elog() *eventlog.Log {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.events
}

// Close stops the project side and lets go of the database. A project on its way in or out is given up: it holds a
// connection from one frame to the next, and closing waits for them all.
func (s *Service) Close() {
	s.moveMu.Lock()
	defer s.moveMu.Unlock()
	s.moveDrop()
	s.outDrop()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.side == nil {
		return
	}
	s.stop()
	s.pool.Close()
	s.side, s.pool, s.q = nil, nil, nil
}
