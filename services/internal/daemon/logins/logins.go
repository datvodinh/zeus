// Package logins is the daemon's side of signing in: which agents are signed in on this computer (found.go), each
// harness's own device-code sign-in run here when a run needs it, and the model lists. A sign-in is made on this
// computer and stays on it; a provider key is read from the daemon's own environment. Nothing of either is sent to
// the broker or to another computer.
package logins

import (
	"context"
	"log/slog"
	"sync"

	pb "example.com/app/services/gen/protocolv1"
)

// Service holds the sign-ins in flight on this computer.
type Service struct {
	dir  string
	bins map[string]string
	log  *slog.Logger
	host Host

	// mu guards flights (the device-code sign-ins in flight per harness), probing and life.
	mu      sync.Mutex
	flights map[string]*SignIn
	// probing marks harnesses whose model list is being read.
	probing map[string]bool
	// life ends when the daemon stops; sign-ins run under it.
	life context.Context

	// foundMu guards foundNow: which harnesses are signed in here, as WatchFound last read.
	foundMu  sync.Mutex
	foundNow *pb.MachineSignIns
	foundCh  chan struct{}
}

// Host is what sign-ins need from the daemon: a request to the broker on the current connection.
type Host interface {
	Call(ctx context.Context, req *pb.Request) (*pb.Response, error)
}

// New makes the service. dir is the daemon's state folder, bins the harness executables set by hand.
func New(dir string, bins map[string]string, log *slog.Logger, host Host) *Service {
	return &Service{dir: dir, bins: bins, log: log, host: host, foundCh: make(chan struct{}, 1)}
}

// SetLife gives the context sign-ins run under.
func (d *Service) SetLife(ctx context.Context) {
	d.mu.Lock()
	d.life = ctx
	d.mu.Unlock()
}

// Life is that context, or the background one before the daemon runs.
func (d *Service) Life() context.Context {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.life == nil {
		return context.Background()
	}
	return d.life
}

// Flights are the device-code sign-ins in flight.
func (d *Service) Flights() []*SignIn {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []*SignIn
	for _, f := range d.flights {
		out = append(out, f)
	}
	return out
}

// Ready closes once the sign-in has a code or has ended; Done once it has ended; Err is why, after Done.
func (f *SignIn) Ready() <-chan struct{} { return f.ready }
func (f *SignIn) Done() <-chan struct{}  { return f.done }
func (f *SignIn) Err() error             { return f.err }
