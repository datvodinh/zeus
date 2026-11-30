// Package logins is the daemon's side of signing in: each harness's own sign-in run on this computer (device codes,
// the Claude token setup, sign-ins the app started), the shared sign-ins this computer keeps for your others, and
// the model lists.
package logins

import (
	"context"
	"crypto/ecdh"
	"crypto/x509"
	"log/slog"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// Service holds the sign-ins in flight on this computer.
type Service struct {
	dir       string
	bins      map[string]string
	setupPage time.Duration
	log       *slog.Logger
	host      Host

	// mu guards flights (the device-code sign-ins in flight per harness), setup, probing and life.
	mu      sync.Mutex
	flights map[string]*SignIn
	// setup is the one-time Claude token setup running here, if any.
	setup *claudeSetup
	// probing marks harnesses whose model list is being read.
	probing map[string]bool
	// life ends when the daemon stops; sign-ins run under it.
	life context.Context

	// signinMu guards appSignins (the sign-ins the app started that run here, by login id) and loginWatch (which
	// wakes runs waiting for a shared sign-in when it changes).
	signinMu   sync.Mutex
	appSignins map[string]*appSignin
	loginWatch map[string]chan struct{}
}

// Host is what sign-ins need from the daemon: a request to the broker on the current connection, and this computer's
// keys.
type Host interface {
	Call(ctx context.Context, req *pb.Request) (*pb.Response, error)
	// Box is the key this computer takes sealed messages on.
	Box() *ecdh.PrivateKey
	// CA is the broker CA's certificate, pinned at pairing.
	CA() (*x509.Certificate, error)
	// CheckToken says whether the broker CA signed this relay token for this computer and these bytes, once.
	CheckToken(token string, call []byte) error
}

// New makes the service. dir is the daemon's state folder, bins the harness executables set by hand, setupPage how
// long one Claude sign-in page waits for its code.
func New(dir string, bins map[string]string, setupPage time.Duration, log *slog.Logger, host Host) *Service {
	return &Service{dir: dir, bins: bins, setupPage: setupPage, log: log, host: host}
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
