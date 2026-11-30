// Package seam is what the project side (internal/project: the work and its records) needs from the control side
// (who you are, your computers, your secrets), as interfaces and the few types both sides share (ADR 0007). The
// broker implements them in process; the computer that hosts a project reaches them through the relay.
package seam

import (
	"context"
	"errors"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
)

// Grant is a model login for one run or turn: the environment to start the harness with.
type Grant struct {
	Env     map[string]string
	Login   string
	Expires time.Time
	// The stored credential behind it (empty for the machine's own sign-in), for the lease record.
	Kind, Name, CredEnv string
}

// ErrNoLogin means no subscription token or key is stored; the machine's own login is used.
var ErrNoLogin = errors.New("no login stored")

// LoginKind is the credential kind of a shared harness sign-in.
const LoginKind = "agent_login"

// PausedSignedOut is why a thread stopped when you signed out of the shared sign-in it ran on.
const PausedSignedOut = "Signed out"

// Leases hands out stored secrets.
type Leases interface {
	ModelLogin(ctx context.Context, harness, model string, useAPIKey bool) (Grant, error)
	HasAPIKey(ctx context.Context, provider string) bool
	Named(ctx context.Context, kind, name, env string) (string, error)
}

// Logins are the shared harness sign-ins.
type Logins interface {
	// Lease fills l with the shared sign-in for a run or turn on d; false when there is none to give.
	Lease(ctx context.Context, d *computers.Machine, h, model, ref string, l *pb.Lease) bool
	Shared(ctx context.Context, h string) (store.SharedLogin, error)
	CoordinatorReport(ctx context.Context, l *pb.LoginReport)
}

// Credentials records what a run leased and sends it the secrets its thread needs.
type Credentials interface {
	RecordLease(ctx context.Context, kind, name, env string, r store.Run, exp time.Time)
	LeaseSecrets(ctx context.Context, d *computers.Machine, r store.Run, secrets []string, env map[string]string)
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

// PullRequest is what the forge opens.
type PullRequest struct {
	Repo, Head, Base, Title, Body string
	Draft                         bool
}

// Opened is an open pull request.
type Opened struct {
	Number int    `json:"number"`
	URL    string `json:"html_url"`
}

// GitHub is the forge's way to GitHub: the App's installation tokens, and opening a pull request.
type GitHub interface {
	// App is where the GitHub App's remotes live and their host; ok is false when no App is set up.
	App() (web, host string, ok bool)
	// AppToken is an installation token for these repositories.
	AppToken(ctx context.Context, repos []string) (value string, expires time.Time, err error)
	// OpenPullRequest opens pr with token.
	OpenPullRequest(ctx context.Context, token string, pr PullRequest) (Opened, error)
}
