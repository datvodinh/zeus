// Package broker is the broker: one Go service behind the gateway. Subpackages hold each part.
package broker

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/services/internal/broker/credentials"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/gateway"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/models"
	"example.com/app/services/internal/broker/relay"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/project/agents"
	"example.com/app/services/internal/project/chat"
	"example.com/app/services/internal/project/desktops"
	"example.com/app/services/internal/project/files"
	"example.com/app/services/internal/project/forge"
	"example.com/app/services/internal/project/inbox"
	"example.com/app/services/internal/project/memory"
	"example.com/app/services/internal/project/nodes"
	"example.com/app/services/internal/project/projects"
	"example.com/app/services/internal/project/schedules"
	"example.com/app/services/internal/project/sessions"
	"example.com/app/services/internal/project/threads"
)

// features are the broker's feature packages (docs/structure.md). Each one reaches the rest of the broker only
// through its Host, implemented in a *_host.go file: its own, or its area's (threads, agents, fleet, projects).
// They are in two sides (ADR 0007): the control side stays in the broker; the project side moves to the computer
// that hosts each project. depguard keeps the control side from importing the project side.
type features struct {
	controlSide
	projectSide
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

// projectSide is the work and its records: chat, threads, the Inbox, schedules, memory and files.
type projectSide struct {
	schedules   *schedules.Service
	memory      *memory.Service
	files       *files.Service
	desktops    *desktops.Service
	inbox       *inbox.Service
	projects    *projects.Service
	agents      *agents.Service
	covers      *threads.Covers
	steps       *threads.Steps
	checkpoints *threads.Checkpoints
	nodes       *nodes.Service
	forge       *forge.Service
	hub         *threads.Hub
	sessions    *sessions.Service
	messages    *chat.Messages
	coordinator *chat.Coordinator
}

// edge is the sockets: they route requests to both sides, and become the relay.
type edge struct {
	gateway *gateway.App
	daemons *gateway.Daemons
	relay   *relay.Service
}

//nolint:gocritic // hugeParam: called once at start
func newFeatures(s *Server, cfg Config, pool *pgxpool.Pool, q *store.Queries) features {
	online := computers.NewOnline()
	pair := fleet.NewPairing(q, s.ca, cfg.DaemonURL, pairHost{s})
	var f features
	f.online = online
	f.installs = fleet.NewInstalls(fleet.InstallConfig{PublicURL: cfg.PublicURL, DaemonURL: cfg.DaemonURL, DownloadDir: cfg.DownloadDir}, q, online, s.logger)
	f.pairing = pair
	f.schedules = schedules.New(schedules.Config{Jitter: cfg.ScheduleJitter, RetryBackoff: cfg.ScheduleRetryBackoff}, pool, q, s.log, scheduleHost{s})
	f.memory = memory.New(q, s.log, memoryHost{s})
	f.files = files.New(q, s.blobs, filesHost{s})
	f.logins = logins.New(logins.Config{RenewEvery: cfg.LoginRenewEvery, SealWait: cfg.RelayTimeout}, q, s.lease, s.ca, online, s.logger, loginsHost{s})
	f.desktops = desktops.New(desktops.Config{HandBack: cfg.HandBack, LiveKitURL: cfg.LiveKitURL, LiveKitKey: cfg.LiveKitKey, LiveKitSecret: cfg.LiveKitSecret},
		q, s.auth, online, desktopsHost{s})
	f.inbox = inbox.New(inbox.Config{ApprovalTTL: cfg.ApprovalTTL, QuestionWait: cfg.QuestionWait}, pool, q, s.auth, s.logger, inboxHost{s})
	f.projects = projects.New(q, s.log, projectsHost{s})
	f.agents = agents.New(q, agentsHost{s})
	f.credentials = credentials.New(q, s.lease, credentialsHost{agentsHost{s}})
	f.models = models.New(q, s.lease, s.logger, modelsHost{s})
	f.covers = threads.NewCovers(q, s.blobs, s.logger)
	f.steps = threads.NewSteps(q, s.log, s.blobs, s.logger)
	f.checkpoints = threads.NewCheckpoints(threads.CheckpointConfig{MaxBytes: cfg.CheckpointMaxBytes, Keep: cfg.CheckpointKeep}, q, s.log, s.blobs, filesHost{s}, online, s.logger, threadsHost{s})
	f.nodes = nodes.New(q, online, nodesHost{s})
	f.forge = forge.New(q, forgeGitHub{app: s.gh, api: cfg.GitHubAPIURL}, s.lease, s.log, online, s.blobs, s.logger, forgeHost{threadsHost{s}})
	f.machines = fleet.NewMachines(q, pool, s.ca, online, pair, f.installs, machinesHost{s})
	f.hub = threads.NewHub(q, pool, s.log, s.lease, online, s.logger, threads.Parts{
		Agents: f.agents, Checkpoints: f.checkpoints, Credentials: f.credentials,
		Desktops: f.desktops, Forge: f.forge, Inbox: f.inbox, Logins: f.logins, Memory: f.memory, Models: f.models, Nodes: f.nodes, Schedules: f.schedules,
		Steps: f.steps,
	}, hubHost{threadsHost{s}})
	f.sessions = sessions.New(q, s.log, f.hub, f.nodes, f.inbox, sessionsHost{hubHost{threadsHost{s}}})
	f.messages = chat.NewMessages(q, s.log, f.hub, f.forge, hubHost{threadsHost{s}})
	f.coordinator = chat.NewCoordinator(q, s.log, s.lease, online, s.logger, chat.Parts{
		Hub: f.hub, Messages: f.messages, Sessions: f.sessions,
		Memory: f.memory, Inbox: f.inbox, Files: f.files, Schedules: f.schedules, Logins: f.logins,
	}, chatHost{hubHost{threadsHost{s}}})
	f.relay = relay.New(q, s.ca, online, cfg.RelayTimeout)
	parts := gateway.Parts{
		Agents: f.agents, Credentials: f.credentials, Desktops: f.desktops, Files: f.files, Forge: f.forge,
		Hub: f.hub, Inbox: f.inbox, Logins: f.logins, Messages: f.messages, Models: f.models, Nodes: f.nodes, Projects: f.projects, Schedules: f.schedules,
		Sessions: f.sessions, Steps: f.steps, Relay: f.relay,
	}
	f.gateway = gateway.New(q, s.log, cfg.PublicURL, parts, gatewayHost{chatHost{hubHost{threadsHost{s}}}})
	f.daemons = gateway.NewDaemons(gateway.DaemonConfig{HeartbeatEvery: cfg.HeartbeatEvery, OfflineAfter: cfg.OfflineAfter, MoveAfter: cfg.MoveAfter},
		q, s.ca, online, pair, f.installs, s.logger, parts, f.coordinator, hubHost{threadsHost{s}})
	return f
}
