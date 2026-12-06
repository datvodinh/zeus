// Package logins is the shared sign-ins: one per harness, started from the app, kept on one of your own computers
// and handed to the others sealed (ADR 0007). The broker records who keeps each one and never holds the sign-in.
package logins

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"example.com/app/services/internal/common/relaytoken"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/db/gen/store"
)

// Host is what logins needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineName(ctx context.Context, id string) string
	// BackOnPrimary sends projects back to the coordinator's first host once it is signed in.
	BackOnPrimary(ctx context.Context)
	// OwnRun is a run, when it is on that computer.
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
	// Run and Thread read a run and a thread from whichever records hold them: the broker's own, or those of the
	// computer that holds their project.
	Run(ctx context.Context, id string) (store.Run, error)
	Thread(ctx context.Context, id string) (store.Thread, error)
	SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread
	// SetThreadSignIn writes down the sign-in a thread waits for and tells the apps.
	SetThreadSignIn(ctx context.Context, id, signIn string)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	// SetCredential stores an API key (never a subscription sign-in).
	SetCredential(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error
	// ModelsChanged reads the harness's model list again, where its CLI lists models.
	ModelsChanged(ctx context.Context, harness string)
	// HasCLI reports whether a computer has the harness's CLI, whatever it is paired to run.
	HasCLI(m store.Machine, harness string) bool
	// Hosts is how many projects' coordinators run on a computer.
	Hosts(ctx context.Context, machine string) int
	// Provider is the model provider behind a harness and model.
	Provider(harness, model string) string
}

// Config is the part of the broker's settings logins reads.
type Config struct {
	// RenewEvery is the longest a shared sign-in goes without the keeper renewing it.
	RenewEvery time.Duration
	// SealWait is how long the computer that keeps a sign-in has to seal it for a run (10 s when zero).
	SealWait time.Duration
}

// Signer signs relay tokens with the key every paired computer can check (the broker CA).
type Signer interface {
	RelayToken(c relaytoken.Claims) (string, error)
}

type Service struct {
	cfg    Config
	q      *store.Queries
	lease  *lease.Leaser
	signer Signer
	online *computers.Online
	logger *slog.Logger
	host   Host

	mu sync.Mutex
	// claudeSetup is the machine running the one-time Claude token setup, and claudeShown whether its Inbox item is up.
	claudeSetup string
	claudeShown bool
	// signins are the sign-ins the app started that run on a computer now, by login id; renewing the logins
	// being renewed, since when.
	signins  map[string]*signinRun
	renewing map[string]time.Time
	// sealing are the seals asked of a keeper, by id; pendingToken a token pasted before any computer could keep it,
	// by harness, held in memory only until one takes it.
	sealing      map[string]sealWait
	pendingToken map[string]string
}

func New(cfg Config, q *store.Queries, leaser *lease.Leaser, signer Signer, online *computers.Online, logger *slog.Logger, host Host) *Service {
	if cfg.SealWait <= 0 {
		cfg.SealWait = 10 * time.Second
	}
	return &Service{cfg: cfg, q: q, lease: leaser, signer: signer, online: online, logger: logger, host: host}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }
