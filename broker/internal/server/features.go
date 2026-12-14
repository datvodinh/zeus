// Package server is the broker: one Go service behind the gateway. Subpackages hold each part.
package server

import (
	"context"
	"crypto/ed25519"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/gateway"
	"example.com/app/broker/internal/gateway/deletes"
	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/credentials"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/grants"
	"example.com/app/broker/pkg/logins"
	"example.com/app/broker/pkg/models"
	"example.com/app/project/projects"
	"example.com/app/project/side"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam/remote"
)

// features are the broker's feature packages. Each reaches the rest of the broker only through its Host, in a
// *_host.go file. They are in two sides, so the project side can move to the computer that hosts each project;
// depguard keeps the control side from importing the project side.
type features struct {
	controlSide
	*side.Side
	edge
}

// controlSide is who you are, your computers and your secrets.
type controlSide struct {
	online      *computers.Online
	installs    *fleet.Installs
	pairing     *fleet.Pairing
	machines    *fleet.Machines
	logins      *logins.Service
	credentials *credentials.Service
	models      *models.Service
}

// edge is the sockets: they route requests to both sides, and become the relay.
type edge struct {
	gateway *gateway.App
	daemons *gateway.Daemons
	relay   *relay.Service
	homes   *homes.Service
}

//nolint:gocritic // hugeParam: called once at start
func newFeatures(s *Server, cfg Config, pool *pgxpool.Pool, q *store.Queries) features {
	online := computers.NewOnline()
	pair := fleet.NewPairing(q, s.ca, cfg.DaemonURL, pairHost{s})
	// A joining computer waits for you as long as any approval does, and at most fifteen minutes.
	pair.Wait = min(pair.Wait, cfg.ApprovalTTL)
	var f features
	// The GitHub App is the broker's: a workspace beside the first uses it only where its own connection can push.
	gh := forgeGitHub{api: cfg.GitHubAPIURL, app: github.NewGate(s.gh, cfg.GitHubAPIURL, s.first, func(ctx context.Context) string {
		v, _ := s.lease.Named(ctx, "github_token", "github")
		return v
	})}
	// The control side first. Its hosts reach the project side through s, once it is built below.
	f.online = online
	f.installs = fleet.NewInstalls(fleet.InstallConfig{
		PublicURL: cfg.PublicURL, DaemonURL: cfg.DaemonURL, DownloadDir: cfg.DownloadDir, ReleaseKey: cfg.ReleaseKey, Unsigned: cfg.UnsignedDownloads,
	}, q, online, s.logger)
	f.pairing = pair
	f.logins = logins.New(loginsHost{s})
	f.credentials = credentials.New(q, s.lease, credentialsHost{s})
	f.models = models.New(q, s.logger, modelsHost{s})
	f.machines = fleet.NewMachines(q, pool, s.ca, online, pair, f.installs, machinesHost{s})
	f.Side = side.New(side.Config{
		HandBack:    cfg.HandBack,
		ApprovalTTL: cfg.ApprovalTTL, QuestionWait: cfg.QuestionWait, Retention: cfg.Retention,
		ScheduleJitter: cfg.ScheduleJitter, ScheduleRetryBackoff: cfg.ScheduleRetryBackoff,
		CheckpointMaxBytes: cfg.CheckpointMaxBytes, CheckpointKeep: cfg.CheckpointKeep,
		PullPoll: cfg.PullPoll, PullIdle: cfg.PullIdle,
	}, side.Deps{
		Pool: pool, Q: q, Log: s.log, Blobs: s.blobs, Online: online, Logger: s.logger, ScheduleLate: metrics.ScheduleLate,
		Leases: s.lease, Logins: f.logins, Credentials: f.credentials, Models: f.models, StepUp: s.auth,
		GitHub: gh, Control: controlHost{s}, Elsewhere: elsewhere{s},
	})
	f.relay = relay.New(q, s.ca, online, cfg.RelayTimeout)
	f.homes = homes.New(pool, online, s.log, eventlog.InboxStream, projects.Stream, &remote.Server{
		Leases: s.lease, Logins: f.logins, Credentials: f.credentials, Models: f.models, StepUp: s.auth, GitHub: gh,
		Control: controlHost{s}, Online: online,
		// A project's computer gets stand-ins for the secrets it grants, never their values (broker/grants).
		Stands: grants.New(),
		Audit:  func(ctx context.Context, actor, action string, detail any) { s.Audit(ctx, actor, action, detail) },
		Key: func(ctx context.Context, machine string) ed25519.PublicKey {
			m, err := q.GetMachine(ctx, machine)
			if err != nil {
				return nil
			}
			return m.PublicKey
		},
	}, s.logger)
	f.homes.MachinesChanged = controlHost{s}.MachinesChanged
	f.homes.Paces = homes.Paces{
		PullPoll: cfg.PullPoll, PullIdle: cfg.PullIdle, QuestionWait: cfg.QuestionWait, Retention: cfg.Retention,
		CheckpointMaxBytes: cfg.CheckpointMaxBytes, CheckpointKeep: cfg.CheckpointKeep, ApprovalTTL: cfg.ApprovalTTL,
		ScheduleJitter: cfg.ScheduleJitter, ScheduleRetry: cfg.ScheduleRetryBackoff,
	}
	f.homes.Scrub(context.Background())
	f.relay.Home = func(ctx context.Context, project string) string { return f.homes.Owner(ctx, "project", project) }
	// A request about a project whose records are on one of your computers goes there; the rest stay here.
	routed := &gateway.Routed{Local: f.Side, Homes: f.homes, Relay: f.relay, NewOnHost: cfg.RecordsOnHost, PickHost: s.pickHost, CheckHost: f.Side.CheckHost, MachineName: s.machineName, Audit: s.audit}
	routed.Delete = deletes.New(pool, f.homes, online, deletes.Hooks{
		Local: func(ctx context.Context, who auth.Identity, req *pb.Request) error {
			done := f.homes.Own()
			defer done()
			_, _, err := f.Side.Request(ctx, who, nil, req)
			return err
		},
		Backup: func(ctx context.Context, project string) error { return s.backups.Forget(ctx, project) },
		Audit:  s.audit,
	}, s.logger).Delete
	parts := gateway.Parts{Credentials: f.credentials, Logins: f.logins, Models: f.models, Relay: f.relay, Homes: f.homes, Project: routed, Editor: s.editors}
	f.gateway = gateway.New(q, gateway.RoutedStreams{Local: s.log, Homes: f.homes}, cfg.PublicURL, parts, gatewayHost{controlHost{s}})
	f.daemons = gateway.NewDaemons(gateway.DaemonConfig{HeartbeatEvery: cfg.HeartbeatEvery, OfflineAfter: cfg.OfflineAfter, MoveAfter: cfg.MoveAfter},
		q, s.ca, online, pair, f.installs, s.logger, parts, daemonsHost{s})
	return f
}
