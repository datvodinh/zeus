// Package broker is the broker: one Go service behind the gateway. Subpackages hold each part.
package broker

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/chat"
	"example.com/app/services/internal/broker/credentials"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/desktops"
	"example.com/app/services/internal/broker/files"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/forge"
	"example.com/app/services/internal/broker/gateway"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/memory"
	"example.com/app/services/internal/broker/models"
	"example.com/app/services/internal/broker/nodes"
	"example.com/app/services/internal/broker/projects"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/broker/sessions"
	"example.com/app/services/internal/broker/threads"
)

// features are the broker's feature packages (docs/structure.md). Each one reaches the rest of the broker only
// through its Host, implemented in a *_host.go file: its own, or its area's (threads, agents, fleet, projects).
type features struct {
	online      *fleet.Online
	installs    *fleet.Installs
	pairing     *fleet.Pairing
	machines    *fleet.Machines
	schedules   *schedules.Service
	memory      *memory.Service
	files       *files.Service
	logins      *logins.Service
	desktops    *desktops.Service
	inbox       *inbox.Service
	projects    *projects.Service
	agents      *agents.Service
	credentials *credentials.Service
	models      *models.Service
	covers      *threads.Covers
	steps       *threads.Steps
	checkpoints *threads.Checkpoints
	nodes       *nodes.Service
	forge       *forge.Service
	hub         *threads.Hub
	sessions    *sessions.Service
	messages    *chat.Messages
	coordinator *chat.Coordinator
	gateway     *gateway.App
	daemons     *gateway.Daemons
}

//nolint:gocritic // hugeParam: called once at start
func newFeatures(s *Server, cfg Config, pool *pgxpool.Pool, q *store.Queries, coordToken string) features {
	online := fleet.NewOnline()
	pair := fleet.NewPairing(q, s.ca, cfg.DaemonURL, pairHost{s})
	f := features{
		online:    online,
		installs:  fleet.NewInstalls(fleet.InstallConfig{PublicURL: cfg.PublicURL, DaemonURL: cfg.DaemonURL, DownloadDir: cfg.DownloadDir}, q, online, s.logger),
		pairing:   pair,
		schedules: schedules.New(schedules.Config{Jitter: cfg.ScheduleJitter, RetryBackoff: cfg.ScheduleRetryBackoff}, pool, q, s.log, scheduleHost{s}),
		memory:    memory.New(q, s.log, memoryHost{s}),
		files:     files.New(q, s.blobs, filesHost{s}),
		logins:    logins.New(logins.Config{RenewEvery: cfg.LoginRenewEvery}, q, s.lease, online, s.logger, loginsHost{s}),
		desktops: desktops.New(desktops.Config{HandBack: cfg.HandBack, LiveKitURL: cfg.LiveKitURL, LiveKitKey: cfg.LiveKitKey, LiveKitSecret: cfg.LiveKitSecret},
			q, s.auth, online, desktopsHost{s}),
		inbox:       inbox.New(inbox.Config{ApprovalTTL: cfg.ApprovalTTL, QuestionWait: cfg.QuestionWait}, pool, q, s.auth, s.logger, inboxHost{s}),
		projects:    projects.New(q, s.log, projectsHost{s}),
		agents:      agents.New(q, agentsHost{s}),
		credentials: credentials.New(q, s.lease, credentialsHost{agentsHost{s}}),
		models:      models.New(q, s.lease, s.logger, modelsHost{s}),
		covers:      threads.NewCovers(q, s.blobs, s.logger),
		steps:       threads.NewSteps(q, s.log, s.blobs, s.logger),
		checkpoints: threads.NewCheckpoints(threads.CheckpointConfig{MaxBytes: cfg.CheckpointMaxBytes, Keep: cfg.CheckpointKeep}, q, s.log, s.blobs, pair, online, s.logger, threadsHost{s}),
		nodes:       nodes.New(q, online, nodesHost{s}),
		forge:       forge.New(q, s.gh, s.lease, cfg.GitHubAPIURL, s.log, online, s.blobs, s.logger, forgeHost{threadsHost{s}}),
	}
	f.machines = fleet.NewMachines(q, pool, s.ca, online, pair, f.installs, machinesHost{s})
	f.hub = threads.NewHub(q, pool, s.log, s.lease, online, s.logger, threads.Parts{
		Agents: f.agents, Checkpoints: f.checkpoints, Credentials: f.credentials,
		Desktops: f.desktops, Forge: f.forge, Inbox: f.inbox, Logins: f.logins, Memory: f.memory, Models: f.models, Nodes: f.nodes, Schedules: f.schedules,
		Steps: f.steps,
	}, hubHost{threadsHost{s}})
	f.sessions = sessions.New(q, s.log, f.hub, f.nodes, f.inbox, sessionsHost{hubHost{threadsHost{s}}})
	f.messages = chat.NewMessages(q, s.log, f.hub, f.forge, hubHost{threadsHost{s}})
	f.coordinator = chat.NewCoordinator(q, s.log, s.lease, s.logger, coordToken, chat.Parts{
		Hub: f.hub, Messages: f.messages, Sessions: f.sessions,
		Memory: f.memory, Inbox: f.inbox, Files: f.files, Schedules: f.schedules, Logins: f.logins,
	}, chatHost{hubHost{threadsHost{s}}})
	parts := gateway.Parts{
		Agents: f.agents, Credentials: f.credentials, Desktops: f.desktops, Files: f.files, Forge: f.forge,
		Hub: f.hub, Inbox: f.inbox, Logins: f.logins, Messages: f.messages, Models: f.models, Nodes: f.nodes, Projects: f.projects, Schedules: f.schedules,
		Sessions: f.sessions, Steps: f.steps,
	}
	f.gateway = gateway.New(q, s.log, cfg.PublicURL, parts, gatewayHost{chatHost{hubHost{threadsHost{s}}}})
	f.daemons = gateway.NewDaemons(gateway.DaemonConfig{HeartbeatEvery: cfg.HeartbeatEvery, OfflineAfter: cfg.OfflineAfter, MoveAfter: cfg.MoveAfter},
		q, s.ca, online, pair, f.installs, s.logger, parts, hubHost{threadsHost{s}})
	return f
}
