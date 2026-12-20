// Package seam is what the project side (project: the work and its records) needs from the control side
// (who you are, your computers, your secrets), as interfaces and the few types both sides share. The
// broker implements them in process; the computer that hosts a project reaches them through the relay.
package seam

import (
	"context"
	"net/http"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Leases hands out stored secrets for outside systems. Never a model sign-in or key: the control side stores none,
// and an agent runs on what its own computer is signed in with.
type Leases interface {
	Named(ctx context.Context, kind, name string) (string, error)
}

// Logins shows the device-code sign-in a coordinator's host runs on its own computer.
type Logins interface {
	CoordinatorReport(ctx context.Context, l *pb.LoginReport)
}

// Credentials records what a run leased and sends it the secrets its thread needs.
type Credentials interface {
	RecordLease(ctx context.Context, kind, name string, r store.Run, exp time.Time)
	// LeaseSecrets adds the thread's secrets to a run's lease: plain values to its env, connections bound to hosts to
	// its connectors. title is the thread's, for Leases now: the control side may not hold the thread. An error when
	// one of them could not be read: the run does not start without it.
	LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, title string, secrets []string, l *pb.Lease) error
	// Scopes are the secrets by name, with the computers and agents each is for: never a value. Placement reads them
	// to know which computer can have what a thread needs.
	Scopes(ctx context.Context) []store.ListRunCredentialsRow
	// Connections are the connections as an agent may read them: name, description, the variables
	// their values reach a run as, and scope. Never a value.
	Connections(ctx context.Context) []*pb.CredentialInfo
	// Allow notes a connection allowed in a thread, or named by a schedule a person saved, for the Connections page:
	// the approval is the project's, and the control side may not hold the project.
	Allow(ctx context.Context, at ConnectionAt, name string)
	// Release ends every connection noted for at's thread (it resolved) or schedule (saved anew, or deleted).
	Release(ctx context.Context, at ConnectionAt)
}

// ConnectionAt is a thread or a schedule a connection is allowed in, with the names the page shows.
type ConnectionAt struct {
	Project     string `json:"project"`
	ProjectName string `json:"project_name,omitempty"`
	Thread      string `json:"thread,omitempty"`
	Schedule    string `json:"schedule,omitempty"`
	Title       string `json:"title,omitempty"`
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

// Bucket writes the projects' assets in the broker's bucket, which no computer's keys write: it copies in a file a
// computer staged once the project took it, and removes one, each only for the computer that holds the project.
type Bucket interface {
	// Promote copies the staged file key to p of project when its bytes hash to sum: ErrStale when they do not, or
	// it is gone.
	Promote(ctx context.Context, host, project, key, p, sum string) (int64, error)
	// Remove deletes p of project.
	Remove(ctx context.Context, host, project, p string) error
	// Unstage deletes a file staged for a project host holds.
	Unstage(ctx context.Context, host, key string) error
}
