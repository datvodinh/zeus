package server

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"

	"example.com/app/broker/internal/gateway/content"
	"example.com/app/broker/internal/gateway/editor"
	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/homes/clock"
	"example.com/app/broker/internal/worker/backup"
	"example.com/app/broker/internal/worker/late"
	"example.com/app/broker/internal/worker/standby"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/bucket"
	"example.com/app/broker/pkg/fleet"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/lease"
	"example.com/app/broker/pkg/pairing"
	"example.com/app/broker/pkg/push"
	"example.com/app/broker/pkg/remotedesktop"
	"example.com/app/project/assets"
	"example.com/app/project/blob"
	"example.com/app/project/files"
	"example.com/app/shared/db"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Config is the broker's runtime configuration.
// TLS is the broker's own HTTPS (pkg/certmanager): the app listener's handler on HTTPSAddr, for the host names
// of PublicURL and EditorURL, and on ACMEAddr the ACME challenges and a redirect to HTTPS.
type TLS struct {
	On        bool
	HTTPSAddr string
	ACMEAddr  string
	Email     string
	Directory string
	CAFile    string
}

type Config struct {
	DataDir     string
	DatabaseURL string
	// HTTPAddr serves the web app, the app socket, auth and the coordinator socket (put TLS in front in production).
	HTTPAddr string
	// DaemonAddr serves pairing and the mutual-TLS daemon socket.
	DaemonAddr string
	// MetricsAddr serves Prometheus metrics on a listener of its own; empty is off. Never the public address.
	MetricsAddr string
	// PublicURL is the app origin, e.g. https://agents.example.com (also the passkey relying party).
	PublicURL string
	// DaemonURL is how machines reach DaemonAddr, e.g. https://agents.example.com:8443.
	DaemonURL string
	// EditorURL is the origin editors are shown on, e.g. https://editor.example.com: another host name than
	// PublicURL's that reaches HTTPAddr too. Empty: no editor opens (docs/product/infrastructure/security.md, The editor).
	EditorURL string
	// ContentURL is the origin artifacts' pages run on, another host name that reaches HTTPAddr; PublicURL's own when empty.
	ContentURL string
	// LibSource is where the libraries pages may load are fetched from, each once and checked against its pin.
	LibSource string
	// TLS has the broker serve HTTPS itself with certificates it gets over ACME; off, a proxy in front does.
	TLS TLS
	// WebURL is the web server the web app is served from (http://web:8080): the broker passes it every request
	// outside /v1. Empty serves nothing at /.
	WebURL string
	// DownloadDir holds daemon binaries (daemon-<os>-<arch>[.exe]) that the install scripts fetch.
	DownloadDir string
	// ReleaseKey is the key daemon releases are signed with: the broker serves and offers only a release it checks.
	ReleaseKey ed25519.PublicKey
	// TrustedProxies are the proxies whose X-Forwarded-For names a person's address in the sign-in audit.
	TrustedProxies []netip.Prefix
	// UnsignedDownloads serves a downloads folder with no signed release, checked against this broker only.
	UnsignedDownloads bool
	// Migrate runs goose migrations on start.
	Migrate bool
	// Blobs names the S3 bucket sealed blobs go to; the zero value keeps them in the data folder. The projects'
	// assets are in the same bucket, under <workspace>/assets/.
	Blobs blob.S3
	// Workers say how workers reach the bucket and get their keys to the assets (pkg/bucket).
	Workers WorkerBucket
	// VaultKeys say where the keys that seal stored credentials and the machine CA's key are: files in the data
	// folder, or OpenBao.
	VaultKeys lease.Keys
	// KeysInFiles opens a workspace without OpenBao, storing no connector; only tests set it (cmd/broker's keysInFiles).
	KeysInFiles bool
	// Timing knobs (tests shorten them).
	HeartbeatEvery time.Duration
	OfflineAfter   time.Duration
	MoveAfter      time.Duration
	// HandBack is how long a desktop you drive stays yours once the app goes to the background or quiet.
	HandBack    time.Duration
	ApprovalTTL time.Duration
	// StandbyEvery is how often a project that keeps changing is copied to its standby computer (30 s when zero).
	StandbyEvery time.Duration
	// StandbyAfter is how long a project's computer stays away before its standby takes it over (2 min when zero).
	StandbyAfter time.Duration
	// BackupEvery is how often a project that keeps changing is backed up again (10 min when zero).
	BackupEvery time.Duration
	// BackupMaxBytes is the largest sealed backup kept (4 GiB when zero); a bigger one leaves the one before.
	BackupMaxBytes int64
	// RelayTimeout is how long a project's computer has to answer a relayed call (15 s when zero).
	RelayTimeout time.Duration
	// How long ask_user waits for a quick answer before the agent goes on.
	QuestionWait time.Duration
	// Retention keeps raw deltas and terminal chunks this long; the final record of each item is kept with its thread.
	Retention time.Duration
	// ScheduleJitter delays runs due on the hour by up to this much; ScheduleRetryBackoff spaces retries.
	ScheduleJitter       time.Duration
	ScheduleRetryBackoff time.Duration
	// Sign-in. Email sign-in is on only with SMTP, or with MailOutbox: codes then go to <data>/mail-outbox.jsonl (0600)
	// for whoever reads the data folder.
	SMTPURL, MailFrom                                              string
	MailOutbox                                                     bool
	GitHubClientID, GitHubClientSecret, GitHubWebURL, GitHubAPIURL string
	// GitHub App for git pushes and pull requests (installation tokens per task); its key stays on the broker, in a file or as base64 of its PEM (a file wins).
	GitHubAppID, GitHubAppKeyFile, GitHubAppKeyB64 string
	// Checkpoints: the largest archive carried by a move (bigger asks to push a work branch), and how long a
	// resolved thread's checkpoints are kept.
	CheckpointMaxBytes                                             int64
	CheckpointKeep                                                 time.Duration
	AppleClientID, AppleTeamID, AppleKeyID, AppleKeyFile, AppleURL string
	// Native apps ("TEAMID.bundle.id") for passkeys, links and sign-in handoff.
	AppIDs []string
	// APNs for approval pushes to the apps. The .p8 key file stays on the broker; URL overrides the Apple host.
	APNsKeyFile, APNsKeyID, APNsTeamID, APNsURL string
	// PullPoll: how often an open pull request is asked about while an app shows a chat naming it; PullIdle otherwise.
	PullPoll, PullIdle time.Duration
	// Workspaces lets a setup link the operator made (`broker workspace add`) claim a workspace beside the first.
	Workspaces bool
	// WorkspaceIdle is how long a workspace beside the first stays open after its last app or computer left.
	WorkspaceIdle time.Duration
	// Media reaches the remote desktop's media process; with no API the remote desktop shows stills only.
	Media remotedesktop.Media
}

// Server is one workspace of the broker: its people's requests, its computers and its rows, apart from every
// other workspace's (its own schema, data folder, CA and vault key). The Host owns the listeners and sign-in.
type Server struct {
	features
	cfg    Config
	pool   *pgxpool.Pool
	q      *store.Queries
	log    *eventlog.Log
	ca     *pairing.CA
	auth   *auth.Auth
	lease  *lease.Leaser
	logger *slog.Logger
	gh     *github.App
	blobs  *blob.Store
	apns   *push.APNs
	// assets is the projects' bucket folders, nil without a bucket, written with the broker's own keys (assetStore);
	// bucket gives workers their keys to them and writes them for the computer that holds each project.
	assets     files.Assets
	assetStore *assets.Store
	bucket     *bucket.Service
	// editors are the editors open through this broker, shared by its workspaces.
	editors *editor.Hub
	moves   *moves
	// standby keeps each project's copy on its standby computer current; clock is the broker's start and its ticks.
	standby *standby.Service
	clock   *clock.Clock
	// backups keeps a sealed backup of each project.
	backups *backup.Service
	// late carries what a computer wrote after the copy its standby took over to the computer that holds it now.
	late *late.Service
	// workspace is the workspace this server is, and owner the person it belongs to ("" until it is claimed).
	workspace string
	first     bool
	owner     func(ctx context.Context) string
	// taken is the project of another workspace that has a repository (Shared.RepositoryTaken); nil for none.
	taken func(ctx context.Context, workspace, repo string) (string, error)
	// leaf is the daemon listener's certificate for this workspace's computers.
	leaf *tls.Certificate
	// app and dmn serve this workspace's signed-in requests and its computers.
	app, dmn http.Handler
	signer   *content.Signer
}

// Defaults fills the timing knobs that were left at zero.
func (cfg *Config) Defaults() {
	if cfg.HeartbeatEvery == 0 {
		cfg.HeartbeatEvery = 15 * time.Second
	}
	if cfg.OfflineAfter == 0 {
		cfg.OfflineAfter = 2 * cfg.HeartbeatEvery
	}
	if cfg.HandBack == 0 {
		cfg.HandBack = 120 * time.Second
	}
	if cfg.BackupEvery == 0 {
		cfg.BackupEvery = 10 * time.Minute
	}
	if cfg.BackupMaxBytes == 0 {
		cfg.BackupMaxBytes = 4 << 30
	}
	if cfg.StandbyAfter == 0 {
		cfg.StandbyAfter = 2 * time.Minute
	}
	if cfg.StandbyEvery == 0 {
		cfg.StandbyEvery = 30 * time.Second
	}
	if cfg.MoveAfter == 0 {
		cfg.MoveAfter = time.Minute
	}
	if cfg.Retention == 0 {
		cfg.Retention = 30 * 24 * time.Hour
	}
	if cfg.WorkspaceIdle == 0 {
		cfg.WorkspaceIdle = 10 * time.Minute
	}
	if cfg.CheckpointMaxBytes == 0 {
		cfg.CheckpointMaxBytes = 200 << 20
	}
	if cfg.CheckpointKeep == 0 {
		cfg.CheckpointKeep = 7 * 24 * time.Hour
	}
	if cfg.ApprovalTTL == 0 {
		cfg.ApprovalTTL = 30 * time.Minute
	}
	if cfg.QuestionWait == 0 {
		cfg.QuestionWait = 2 * time.Minute
	}
	if cfg.ScheduleRetryBackoff == 0 {
		cfg.ScheduleRetryBackoff = 30 * time.Second
	}
}

// Shared is what every workspace of a broker has in common: sign-in, the GitHub App, push, and who a workspace
// belongs to.
type Shared struct {
	Auth   *auth.Auth
	GitHub *github.App
	APNs   *push.APNs
	Logger *slog.Logger
	// Editor is every editor open through this broker; nil shows none.
	Editor *editor.Hub
	// Content signs the addresses of artifacts' pages for every workspace; nil makes one of the workspace's own.
	Content *content.Signer
	// Owner is the person a workspace belongs to, "" while nobody claimed it.
	Owner func(ctx context.Context, workspace string) string
	// First is the broker's first workspace: its operator's own.
	First string
	// RepositoryTaken is the project of a workspace other than workspace whose repository repo is, "" for none.
	RepositoryTaken func(ctx context.Context, workspace, repo string) (string, error)
}

// Open opens one workspace: its schema in the database, its data folder and its keys. cfg is the broker's with
// the workspace's own database URL and data folder.
//
//nolint:gocritic // hugeParam: called once for a workspace
func Open(ctx context.Context, workspace string, cfg Config, h Shared) (*Server, error) {
	logger := h.Logger.With("workspace", workspace)
	if h.Editor == nil {
		h.Editor, _ = editor.New(editor.Config{}, h.Logger)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	if cfg.VaultKeys.Addr == "" && !cfg.KeysInFiles {
		return nil, errors.New("OpenBao is required (-bao, BROKER_BAO_ADDR): the values of connectors are kept in its key-value store")
	}
	if cfg.Migrate {
		gone := func() { logger.Info("deleted vault.key: every credential value is in OpenBao now") }
		if err := Migrate(cfg.DatabaseURL, lease.MoveStep(workspace, cfg.DataDir, cfg.VaultKeys, gone)); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	q := store.New(pool)
	var caKey *pairing.Transit
	if k := cfg.VaultKeys; k.Addr != "" {
		caKey = &pairing.Transit{Addr: k.Addr, TokenFile: k.TokenFile, Mount: k.Mount, Key: "ca-" + workspace}
	}
	ca, err := pairing.OpenCA(ctx, cfg.DataDir, caKey)
	if err != nil {
		return nil, fmt.Errorf("machine CA: %w", err)
	}
	if ca.KeyFileRemoved {
		logger.Info("deleted ca.key: the machine CA's key is in OpenBao, and OpenBao's data is its only copy now")
	}
	leaser := &lease.Leaser{}
	if cfg.VaultKeys.Addr != "" {
		if leaser, err = lease.Open(ctx, workspace, cfg.VaultKeys); err != nil {
			return nil, err
		}
	}
	// Older brokers kept a bearer token here for a coordinator service; nothing reads it now.
	_ = os.Remove(filepath.Join(cfg.DataDir, "coordinator-token"))
	blobs, err := openBlobs(ctx, workspace, &cfg)
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg: cfg, pool: pool, q: q, log: eventlog.New(pool), ca: ca, auth: h.Auth, lease: leaser, logger: logger, gh: h.GitHub, blobs: blobs, apns: h.APNs, editors: h.Editor,
		workspace: workspace, first: workspace == h.First, owner: func(ctx context.Context) string { return h.Owner(ctx, workspace) },
		signer: h.Content, taken: h.RepositoryTaken,
	}
	if err := s.openAssets(ctx, &cfg, logger); err != nil {
		return nil, err
	}
	s.features = newFeatures(s, cfg, pool, q)
	if err := s.homes.LoadShared(ctx); err != nil {
		return nil, fmt.Errorf("kept shared events: %w", err)
	}
	s.moves = newMoves(s)
	if s.clock, err = clock.Start(ctx, pool); err != nil {
		return nil, fmt.Errorf("broker clock: %w", err)
	}
	s.standby = standby.New(s.homes, s.clock, cfg.StandbyEvery, cfg.StandbyAfter, s.online.Is, s.moves.open, logger)
	s.standby.Gone = s.homes.Deleted
	s.backups = backup.New(pool, s.homes, blobs, cfg.BackupEvery, cfg.BackupMaxBytes, backup.Hooks{
		Online: s.online.Is,
		Open:   s.moves.open,
		Take: func(ctx context.Context, p homes.Held, madeMs int64) error {
			return s.standby.TakeOver(ctx, p, false, madeMs)
		},
	}, logger)
	s.standby.Backed = s.backups.Has
	s.late = late.New(s.homes, func(machine string) string {
		if d := s.online.Get(machine); d != nil {
			return d.Name()
		}
		return machine
	}, logger)
	// Older brokers kept backups as files beside the blob store; a file that does not move stays for the next start.
	if n, err := s.backups.MoveFrom(filepath.Join(cfg.DataDir, "backups")); err != nil {
		logger.Warn("backups not moved into the blob store", "moved", n, "err", err)
	} else if n > 0 {
		logger.Info("moved backups into the blob store", "moved", n)
	}
	if s.leaf, err = s.daemonCert(); err != nil {
		return nil, err
	}
	s.mediaCert()
	s.app, s.dmn = s.appHandler(), s.daemonHandler()
	return s, nil
}

// Migrate brings the schema a database URL names to the newest control schema: the broker never runs a project's
// own set. It refuses, naming them, while the broker's own records still hold projects (db.RefuseHeld).
func Migrate(dsn string, steps ...db.Step) error {
	return db.UpBroker(dsn, db.RefuseHeld, steps...)
}

// Run starts the workspace's own work: its timers, and what it does for the computers that connect.
func (s *Server) Run(ctx context.Context) { go s.housekeeping(ctx) }

// NewestBackup is when this workspace's newest sealed backup was made.
func (s *Server) NewestBackup(ctx context.Context) (time.Time, bool) { return s.backups.Newest(ctx) }

// Close lets go of the workspace's database.
func (s *Server) Close() { s.pool.Close() }

// Shut ends what the workspace serves, for good: every app socket and computer socket is closed with reason, then
// its database. The caller has stopped its work (the context given to Run) and hands it no request after this.
func (s *Server) Shut(reason string) {
	s.gateway.CloseAll(reason)
	for _, d := range s.online.All() {
		d.Conn.Close(reason)
	}
	s.Close()
}

// App serves the signed-in requests of this workspace's people, and Daemon its computers.
func (s *Server) App() http.Handler    { return s.app }
func (s *Server) Daemon() http.Handler { return s.dmn }

// Leaf is the certificate the daemon listener answers this workspace's computers with, and Pin the fingerprint of
// the CA it comes from: a computer names its workspace by it.
func (s *Server) Leaf() *tls.Certificate { return s.leaf }
func (s *Server) Pin() string            { return s.ca.Fingerprint() }

// Installs serves the install scripts and the daemon binaries, which are the same for every workspace.
func (s *Server) Installs() *fleet.Installs { return s.installs }

// PutGitHubToken keeps the repository token from Connect GitHub in this workspace's vault.
func (s *Server) PutGitHubToken(ctx context.Context, token string) error {
	if err := s.lease.PutNamed(ctx, "github_token", "github", token); err != nil {
		return err
	}
	return s.q.PutCredential(ctx, store.PutCredentialParams{Kind: "github_token", Name: "github", Provider: "github"})
}

// appHandler serves the signed-in requests of this workspace's people.
func (s *Server) appHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/ws", s.gateway.Serve)
	for pattern, h := range s.AppRoutes() {
		mux.Handle(pattern, s.onItsComputer(false, h))
	}
	mux.HandleFunc("GET /v1/backups/{project}", s.backups.Download)
	mux.HandleFunc("GET /v1/artifacts/{project}/{name}/open", s.content.Open)
	return mux
}

// daemonCert is the certificate the daemon listener answers this workspace's computers with, from its own CA.
func (s *Server) daemonCert() (*tls.Certificate, error) {
	u, err := url.Parse(s.cfg.DaemonURL)
	if err != nil {
		return nil, err
	}
	certPEM, key, err := s.ca.ServerCert([]string{u.Hostname(), "localhost", "127.0.0.1"})
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(certPEM)
	if blk == nil {
		return nil, errors.New("server certificate is not PEM")
	}
	return &tls.Certificate{Certificate: [][]byte{blk.Bytes, s.ca.Cert.Raw}, PrivateKey: key}, nil
}

// daemonHandler serves this workspace's computers: pairing, the daemon socket and what a computer fetches.
func (s *Server) daemonHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/pair", s.pairing.Serve)
	mux.HandleFunc("GET /v1/daemon", s.daemons.Serve)
	mux.HandleFunc("GET /v1/editor/conn", s.editorConn)
	for pattern, h := range s.MachineRoutes() {
		mux.Handle(pattern, s.checked(pattern, s.onItsComputer(true, h)))
	}
	for pattern, h := range s.push.Routes() {
		mux.HandleFunc(pattern, h)
	}
	mux.HandleFunc("GET /v1/download/{file}", s.installs.Download)
	return mux
}

// housekeeping marks machines offline, expires setup codes and pair cards, and keeps each project's records with
// its coordinator, its standby copy and its backup.
func (s *Server) housekeeping(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var lastRelease, lastCompact time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.daemons.CheckHeartbeats(ctx)
		s.pairing.ExpireCodes(ctx)
		s.cards.Expire(ctx)
		s.homes.Sync(ctx)
		s.clock.Tick(ctx)
		go s.moves.Pass(ctx)
		go s.standby.Pass(ctx)
		go s.backups.Pass(ctx)
		go s.late.Pass(ctx)
		if time.Since(lastRelease) > 30*time.Second {
			lastRelease = time.Now()
			s.installs.ReleaseTick(ctx)
		}
		if time.Since(lastCompact) > time.Hour {
			lastCompact = time.Now()
			s.compact(ctx)
			s.mediaCert()
		}
	}
}

// mediaCert keeps the media process's certificate for this workspace fresh in its data folder.
func (s *Server) mediaCert() {
	if made, err := s.ca.MediaCert(s.cfg.DataDir); err != nil {
		s.logger.Warn("the media process's certificate", "err", err)
	} else if made {
		s.logger.Info("made the media process's certificate")
	}
}

func (s *Server) audit(ctx context.Context, actor, action string, detail any) {
	s.Audit(ctx, actor, action, detail)
}

var jsonOut = protojson.MarshalOptions{}

func (s *Server) emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return s.Emit(ctx, stream, ev)
}

func (s *Server) settings(ctx context.Context) *pb.Settings { return s.Settings(ctx) }
