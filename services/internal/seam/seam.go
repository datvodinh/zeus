// Package seam is what the project side (internal/project: the work and its records) needs from the control side
// (who you are, your computers, your secrets), as interfaces and the few types both sides share (ADR 0007). The
// broker implements them in process; the computer that hosts a project reaches them through the relay.
package seam

import (
	"context"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// Leases hands out stored secrets for outside systems. Never a model sign-in or key: the control side stores none,
// and an agent runs on what its own computer is signed in with.
type Leases interface {
	Named(ctx context.Context, kind, name, env string) (string, error)
}

// Logins shows the device-code sign-in a coordinator's host runs on its own computer.
type Logins interface {
	CoordinatorReport(ctx context.Context, l *pb.LoginReport)
}

// Credentials records what a run leased and sends it the secrets its thread needs.
type Credentials interface {
	RecordLease(ctx context.Context, kind, name, env string, r store.Run, exp time.Time)
	// LeaseSecrets adds the thread's secrets to a run's lease: plain values to its env, connections bound to hosts to
	// its connectors.
	LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, secrets []string, l *pb.Lease)
	// Scopes are the secrets of an environment by name, with the computers and agents each is for: never a value.
	// Placement reads them to know which computer can have what a thread needs.
	Scopes(ctx context.Context, env string) []store.ListCredentialsForEnvRow
	// Connections are the connections as an agent may read them: name, environment, description, the variables
	// their values reach a run as, and scope. Never a value.
	Connections(ctx context.Context) []*pb.CredentialInfo
}

// Models are the model lists each harness reported.
type Models interface {
	Lists(ctx context.Context, h, id string) bool
	Fits(ctx context.Context, h, provider, id string) bool
	ForRun(ctx context.Context, t store.Thread, h string) string
}

// StepUp says whether a person confirmed with a passkey a moment ago.
type StepUp interface {
	SteppedUp(ctx context.Context, id who.Identity) bool
}

// Certs reads which computer an HTTP request on the daemon port comes from.
type Certs interface {
	CertMachine(r *http.Request) (machine string, code int, why string)
}
