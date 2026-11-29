// Package logins is the shared sign-ins: one per harness, started from the app, held by the broker for every computer.
package logins

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"example.com/app/services/internal/common/wire"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/lease"
)

// Host is what logins needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	MachineName(ctx context.Context, id string) string
	// BackOnPrimary sends projects back to the coordinator's first host once it is signed in.
	BackOnPrimary(ctx context.Context)
	// OwnRun is a run, when it is on that computer.
	OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error)
	SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread
	EmitThreadState(ctx context.Context, t store.Thread)
	// ReplacePaused places paused threads again.
	ReplacePaused(ctx context.Context)
	SetCredential(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error
	RevokeCredential(ctx context.Context, who auth.Identity, c *pb.CredentialRevoke) error
	// ModelsChanged reads the harness's model list again, where its CLI lists models.
	ModelsChanged(ctx context.Context, harness string)
	// HasHarness reports whether a computer has the harness's CLI.
	HasHarness(m store.Machine, harness string) bool
	// Provider is the model provider behind a harness and model.
	Provider(harness, model string) string
}

// Config is the part of the broker's settings logins reads.
type Config struct {
	// RenewEvery is the longest a shared sign-in goes without the keeper renewing it.
	RenewEvery time.Duration
}

type Service struct {
	cfg    Config
	q      *store.Queries
	lease  *lease.Leaser
	online *fleet.Online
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
}

func New(cfg Config, q *store.Queries, leaser *lease.Leaser, online *fleet.Online, logger *slog.Logger, host Host) *Service {
	return &Service{cfg: cfg, q: q, lease: leaser, online: online, logger: logger, host: host}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }
