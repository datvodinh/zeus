// Package server is the broker: one Go service behind the gateway. Subpackages hold each part.
package server

import (
	"context"
	"crypto/ed25519"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/gateway"
	"example.com/app/broker/internal/gateway/content"
	"example.com/app/broker/internal/gateway/deletes"
	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/pkg/credentials"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/grants"
	"example.com/app/broker/pkg/logins"
	"example.com/app/broker/pkg/machinesettings"
	"example.com/app/broker/pkg/models"
	"example.com/app/broker/pkg/pushgate"
	"example.com/app/broker/pkg/remotedesktop"
	"example.com/app/broker/pkg/snapshots"
	"example.com/app/project/agents"
	"example.com/app/project/projects"
	"example.com/app/project/side"
	"example.com/app/project/threads"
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
	// cards are the Inbox cards of computers that want to join.
	cards *fleet.Cards
	// push is the gate every git push of a computer goes through, with the GitHub App's write token.
	push *pushgate.Service
	// remote is each computer's remote desktop: your switch, where it stands, its newest still.
	remote *remotedesktop.Service
	// snapshots are the pictures of each computer's own screen, held in memory only.
	snapshots       *snapshots.Service
	machineSettings *machinesettings.Service
}

// edge is the sockets: they route requests to both sides, and become the relay.
type edge struct {
	gateway *gateway.App
	daemons *gateway.Daemons
	relay   *relay.Service
	homes   *homes.Service
	// content signs, checks and serves artifacts' pages and checks what is published for connector values.
	content *content.Service
}

// Installs is where the daemons of this broker's computers come from.
func (cfg *Config) Installs() fleet.InstallConfig {
	return fleet.InstallConfig{
		PublicURL: cfg.PublicURL, DaemonURL: cfg.DaemonURL, DownloadDir: cfg.DownloadDir, FetchedDir: cfg.FetchedDir, ReleaseKey: cfg.ReleaseKey, Unsigned: cfg.UnsignedDownloads,
	}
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
	f.push = &pushgate.Service{
		Machine: controlHost{s}.CertMachine,
		Token: func(ctx context.Context, repo string) (string, error) {
			t, err := gh.app.TokenFor(ctx, []string{repo})
			return t.Value, err
		},
		Web: func() string {
			web, _, _ := gh.App()
			return web
		},
		Audit: s.audit,
	}
	gh.permits = f.push
	gh.writes = func(ctx context.Context, host, repo string) error { return f.homes.Writes(ctx, host, repo) }
	f.installs = fleet.NewInstalls(cfg.Installs(), q, online, s.logger)
	f.installs.Changed = controlHost{s}.MachinesChanged
	f.installs.Freed = func(ctx context.Context) { go s.replacePaused(context.WithoutCancel(ctx)) }
	f.pairing = pair
	f.cards = fleet.NewCards(pool, cardsHost{controlHost{s}}, s.logger)
	f.logins = logins.New(loginsHost{s})
	f.credentials = credentials.New(q, s.lease, credentialsHost{s})
	f.models = models.New(q, s.logger, modelsHost{s})
	f.machines = fleet.NewMachines(q, pool, s.ca, online, pair, f.installs, machinesHost{s})
	f.remote = remotedesktop.New(q, s.auth, online, machinesHost{s})
	f.remote.Media, f.remote.Workspace = cfg.Media, s.ca.Fingerprint()
	f.snapshots = snapshots.New(pool, q, s.auth, online, machinesHost{s})
	f.machineSettings = machinesettings.New(q, s.auth, online, machinesHost{s})
	f.Side = side.New(side.Config{
		HandBack:    cfg.HandBack,
		ApprovalTTL: cfg.ApprovalTTL, QuestionWait: cfg.QuestionWait, Retention: cfg.Retention,
		ScheduleJitter: cfg.ScheduleJitter, ScheduleRetryBackoff: cfg.ScheduleRetryBackoff,
		CheckpointMaxBytes: cfg.CheckpointMaxBytes, CheckpointKeep: cfg.CheckpointKeep,
		PullPoll: cfg.PullPoll, PullIdle: cfg.PullIdle,
	}, side.Deps{
		Pool: pool, Q: q, Log: s.log, Blobs: s.blobs, Assets: s.assets, Online: online, Logger: s.logger, ScheduleLate: metrics.ScheduleLate,
		Leases: s.lease, Logins: f.logins, Credentials: f.credentials, Models: f.models, StepUp: s.auth,
		GitHub: gh, Control: controlHost{s}, Elsewhere: elsewhere{s},
	})
	f.relay = relay.New(s.ca, online, cfg.RelayTimeout)
	f.homes = homes.New(pool, online, s.log, eventlog.InboxStream, projects.Stream, &remote.Server{
		Leases: s.lease, Logins: f.logins, Credentials: f.credentials, Models: f.models, StepUp: s.auth, GitHub: gh,
		Control: controlHost{s}, Online: online,
		// A GitHub token leaves the broker only as one that reads; pushes come back through the gate (f.push), and
		// only the computer that holds a project writes to its repository, and has the broker write its assets.
		Permits: f.push, Writes: gh.writes, Bucket: s.bucket,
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
	if s.taken != nil {
		f.homes.OtherWorkspaces = func(ctx context.Context, repo string) (string, error) { return s.taken(ctx, s.workspace, repo) }
	}
	f.homes.Paces = homes.Paces{
		PullPoll: cfg.PullPoll, PullIdle: cfg.PullIdle, QuestionWait: cfg.QuestionWait, Retention: cfg.Retention,
		CheckpointMaxBytes: cfg.CheckpointMaxBytes, CheckpointKeep: cfg.CheckpointKeep, ApprovalTTL: cfg.ApprovalTTL,
		ScheduleJitter: cfg.ScheduleJitter, ScheduleRetry: cfg.ScheduleRetryBackoff,
	}
	f.homes.MoveAfter, f.homes.Zone = cfg.MoveAfter, f.Side.TimeZone
	f.homes.Scrub(context.Background())
	if s.signer == nil {
		s.signer = content.NewSigner()
	}
	f.content = content.New(content.Config{Workspace: s.workspace, PublicURL: cfg.PublicURL, ContentURL: cfg.ContentURL}, s.signer, f.homes, s.connectorValues)
	f.relay.Home = func(ctx context.Context, project string) string { return f.homes.Owner(ctx, "project", project) }
	s.bucket.Writer(s.assetStore, func(ctx context.Context, host, project string) bool {
		return f.homes.Owner(ctx, "project", project) == host
	}, s.audit)
	// A request about a project goes to the computer that holds its records; the broker answers only its own part.
	routed := &gateway.Routed{
		Local: own{s}, Homes: f.homes, Relay: f.relay, Cards: f.cards, PickHost: s.pickHost, CheckHost: f.Side.CheckHost,
		MachineName: s.machineName, Audit: s.audit, SteppedUp: s.auth.SteppedUp,
	}
	routed.Delete = deletes.New(pool, f.homes, online, deletes.Hooks{
		Backup: func(ctx context.Context, project string) error { return s.backups.Forget(ctx, project) },
		Audit:  s.audit,
	}, s.logger).Delete
	parts := gateway.Parts{Credentials: f.credentials, Logins: f.logins, Models: f.models, Relay: f.relay, Homes: f.homes, Project: routed, Editor: s.editors, Logger: s.logger}
	f.gateway = gateway.New(q, gateway.RoutedStreams{Local: s.log, Homes: f.homes}, cfg.PublicURL, parts, gatewayHost{controlHost{s}})
	f.daemons = gateway.NewDaemons(gateway.DaemonConfig{HeartbeatEvery: cfg.HeartbeatEvery, OfflineAfter: cfg.OfflineAfter},
		q, s.ca, online, pair, f.installs, s.logger, parts, daemonsHost{s})
	return f
}

// The thread and machine converters live with their packages; these keep the short names the broker uses.
type machineFacts = computers.Facts

func factsOf(m store.Machine) machineFacts    { return computers.FactsOf(m) }
func providerOf(harness, model string) string { return threads.ProviderOf(harness, model) }
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	return agents.Usable(m, has, as)
}
