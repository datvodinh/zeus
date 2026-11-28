package broker

import (
	"context"
	"crypto/tls"
	"embed"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/blob"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/broker/pairing"
	"example.com/app/services/internal/broker/push"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/common/ids"
)

// Config is the broker's runtime configuration.
type Config struct {
	DataDir     string
	DatabaseURL string
	// HTTPAddr serves the web app, the app socket, auth and the coordinator socket (put TLS in front in production).
	HTTPAddr string
	// DaemonAddr serves pairing and the mutual-TLS daemon socket.
	DaemonAddr string
	// PublicURL is the app origin, e.g. https://agents.example.com (also the passkey relying party).
	PublicURL string
	// DaemonURL is how machines reach DaemonAddr, e.g. https://agents.example.com:8443.
	DaemonURL string
	// WebDir holds the built web app. Empty serves nothing at /.
	WebDir string
	// DownloadDir holds daemon binaries (daemon-<os>-<arch>[.exe]) that the install scripts fetch.
	DownloadDir string
	// Migrate runs goose migrations on start.
	Migrate bool
	// Timing knobs (tests shorten them).
	HeartbeatEvery time.Duration
	OfflineAfter   time.Duration
	MoveAfter      time.Duration
	// HandBack is how long a desktop you drive stays yours once the app goes to the background or quiet.
	HandBack    time.Duration
	ApprovalTTL time.Duration
	// How long ask_user waits for a quick answer before the agent goes on.
	QuestionWait time.Duration
	// Retention keeps raw deltas and terminal chunks this long; the final record of each item is kept with its thread.
	Retention time.Duration
	// ScheduleJitter delays runs due on the hour by up to this much; ScheduleRetryBackoff spaces retries.
	ScheduleJitter       time.Duration
	ScheduleRetryBackoff time.Duration
	// Sign-in. Without SMTP, codes go to <data>/mail-outbox.jsonl (0600) for the operator.
	SMTPURL, MailFrom                                              string
	GitHubClientID, GitHubClientSecret, GitHubWebURL, GitHubAPIURL string
	// GitHub App for git pushes and pull requests (installation tokens per task); its key stays on the broker.
	GitHubAppID, GitHubAppKeyFile string
	// LiveKit carries live screens as WebRTC video when set; screen.frame over the socket otherwise.
	LiveKitURL, LiveKitKey, LiveKitSecret string
	// Checkpoints: the largest archive carried by a move (bigger asks to push a work branch), and how long a
	// resolved thread's checkpoints are kept.
	CheckpointMaxBytes                                             int64
	CheckpointKeep                                                 time.Duration
	AppleClientID, AppleTeamID, AppleKeyID, AppleKeyFile, AppleURL string
	// Native apps ("TEAMID.bundle.id") for passkeys, links and sign-in handoff.
	AppIDs []string
	// APNs for approval pushes to the apps. The .p8 key file stays on the broker; URL overrides the Apple host.
	APNsKeyFile, APNsKeyID, APNsTeamID, APNsURL string
	// LoginRenewEvery is the longest a shared sign-in goes without the keeper renewing it.
	LoginRenewEvery time.Duration
}

// Server is the broker.
type Server struct {
	cfg Config
	// lastMemoryTick throttles memoryTick, lastFilesUpkeep the hourly files pass (housekeeping goroutine only).
	lastMemoryTick, lastFilesUpkeep time.Time
	pool                            *pgxpool.Pool
	q                               *store.Queries
	schedules                       *schedules.Service
	log                             *eventlog.Log
	ca                              *pairing.CA
	auth                            *auth.Auth
	lease                           *lease.Leaser
	logger                          *slog.Logger
	gh                              *github.App
	sw                              sessionWaits
	blobs                           *blob.Store
	apns                            *push.APNs

	coordToken string

	mu           sync.Mutex
	daemons      map[string]*daemonSess
	coords       map[*coordSess]struct{}
	watchers     map[string]map[*appSess]watchMode // screen key (desktop id) -> apps watching it
	driving      map[string]*appSess               // screen key -> the app you drive it from
	desks        map[string]*pb.Desktop            // desktop id -> where it stands, as its daemon reported
	handBack     map[string]*time.Timer            // screen key -> the hand-back after the app went quiet
	screens      map[string]bool                   // run -> live screen announced
	lastActivity map[string]string                 // machine -> activity last sent to the fleet
	release      map[string]bool                   // run -> place the thread again when it stops (its credential was revoked)
	// claudeSetup is the machine running the one-time Claude token setup, and claudeShown whether its Inbox item is up.
	claudeSetup string
	claudeShown bool
	// signins are the sign-ins the app started that run on a computer now, by login id; renewing the logins
	// being renewed, since when.
	signins  map[string]*signinRun
	renewing map[string]time.Time
	// modelProbes are the model-list probes running, by harness, since when.
	modelProbes map[string]time.Time
	approvals   map[string]chan *pb.ApprovalDecision
	hostsSeen   map[string]bool
	// ask_user calls waiting for a quick answer, by question id.
	questionWaits map[string]chan *pb.Question
	// Threads whose work branch was pushed because the work outgrew a checkpoint.
	workBranches map[string]bool
	// rows paces project.changed on the projects stream.
	rows   rowPacer
	covers coverStore
	// steps numbers each thread's steps (thread -> the last index given).
	steps   map[string]int32
	stepsMu sync.Mutex
	// releaseAt is when the signed release in the downloads folder last changed.
	releaseAt time.Time
	// capCalls are capability calls waiting on their node's answer.
	capCalls map[string]chan *pb.CapabilityResult
	wakeKick chan struct{}
	inflight map[string]*coordSess // wake id -> coordinator running it
	// replied holds a *wakeReply per running wake that posted its reply with post_message.
	replied sync.Map
	// wakes holds a *wakeTurn per running wake: its kind, start and the read calls it used.
	wakes    sync.Map
	runLogin sync.Map   // run id -> subscription | api_key (from its last lease)
	placeMu  sync.Mutex // one re-placement pass at a time
	turns    sync.Map   // run id -> *turnState
}

// turnState knows whether a run is mid-turn and how many of your messages are queued behind the current turn,
// so a turn that ends with more queued does not report the thread done.
type turnState struct {
	mu     sync.Mutex
	inTurn bool
	queued int
}

func (s *Server) turnOf(run string) *turnState {
	v, _ := s.turns.LoadOrStore(run, &turnState{inTurn: true})
	return v.(*turnState)
}

//go:embed all:db/migrations
var migrationsFS embed.FS

// New opens the database, runs migrations and loads keys.
func New(ctx context.Context, cfg Config, logger *slog.Logger) (*Server, error) {
	if cfg.HeartbeatEvery == 0 {
		cfg.HeartbeatEvery = 15 * time.Second
	}
	if cfg.OfflineAfter == 0 {
		cfg.OfflineAfter = 2 * cfg.HeartbeatEvery
	}
	if cfg.HandBack == 0 {
		cfg.HandBack = 120 * time.Second
	}
	if cfg.MoveAfter == 0 {
		cfg.MoveAfter = time.Minute
	}
	if cfg.Retention == 0 {
		cfg.Retention = 30 * 24 * time.Hour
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
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	if cfg.Migrate {
		if err := migrate(cfg.DatabaseURL); err != nil {
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	q := store.New(pool)
	ca, err := pairing.LoadOrCreateCA(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	leaser, err := lease.Open(cfg.DataDir, q)
	if err != nil {
		return nil, err
	}
	setupToken, err := readOrCreate(filepath.Join(cfg.DataDir, "owner-setup-token"), ids.Token(12))
	if err != nil {
		return nil, err
	}
	coordToken, err := readOrCreate(filepath.Join(cfg.DataDir, "coordinator-token"), ids.Token(24))
	if err != nil {
		return nil, err
	}
	pu, err := url.Parse(cfg.PublicURL)
	if err != nil {
		return nil, err
	}
	a, err := auth.New(q, auth.Config{
		RPID: pu.Hostname(), Origins: []string{strings.TrimRight(cfg.PublicURL, "/")},
		SetupToken: setupToken, Secure: pu.Scheme == "https", PublicURL: cfg.PublicURL,
		Mail: smtpMailer(cfg.SMTPURL, cfg.MailFrom), MailOutbox: filepath.Join(cfg.DataDir, "mail-outbox.jsonl"),
		GitHub: auth.GitHubConfig{ClientID: cfg.GitHubClientID, ClientSecret: cfg.GitHubClientSecret, WebURL: cfg.GitHubWebURL, APIURL: cfg.GitHubAPIURL},
		Apple:  auth.AppleConfig{ClientID: cfg.AppleClientID, TeamID: cfg.AppleTeamID, KeyID: cfg.AppleKeyID, KeyFile: cfg.AppleKeyFile, URL: cfg.AppleURL},
		AppIDs: cfg.AppIDs,
	})
	if err != nil {
		return nil, err
	}
	apns, err := push.New(cfg.APNsKeyFile, cfg.APNsKeyID, cfg.APNsTeamID, cfg.APNsURL)
	if err != nil {
		return nil, err
	}
	blobs, err := blob.Open(filepath.Join(cfg.DataDir, "blobs"))
	if err != nil {
		return nil, err
	}
	gh, err := github.Load(cfg.GitHubAppID, cfg.GitHubAppKeyFile, cfg.GitHubAPIURL, cfg.GitHubWebURL)
	if err != nil {
		return nil, err
	}
	a.OnGitHubToken = func(ctx context.Context, _ string, token string) error {
		return leaser.Put(ctx, "github_token", "github", "", "github", token, time.Time{})
	}
	s := &Server{
		cfg: cfg, pool: pool, q: q, log: eventlog.New(pool), ca: ca, auth: a, lease: leaser, logger: logger, gh: gh, blobs: blobs, apns: apns,
		coordToken: coordToken, daemons: map[string]*daemonSess{}, coords: map[*coordSess]struct{}{},
		watchers: map[string]map[*appSess]watchMode{}, driving: map[string]*appSess{}, desks: map[string]*pb.Desktop{}, handBack: map[string]*time.Timer{}, screens: map[string]bool{}, lastActivity: map[string]string{}, release: map[string]bool{},
		approvals: map[string]chan *pb.ApprovalDecision{}, capCalls: map[string]chan *pb.CapabilityResult{}, wakeKick: make(chan struct{}, 1), inflight: map[string]*coordSess{},
	}
	s.schedules = schedules.New(schedules.Config{Jitter: cfg.ScheduleJitter, RetryBackoff: cfg.ScheduleRetryBackoff}, pool, q, s.log, scheduleHost{s})
	s.assignAvatars(ctx)
	if n, _ := q.CountUsers(ctx); n == 0 {
		// The setup link claims the workspace; only someone who can read this log or the data folder has it.
		logger.Info("no owner yet: open the setup link to claim this workspace", "url", strings.TrimRight(cfg.PublicURL, "/")+"/#setup="+setupToken)
	}
	return s, nil
}

func readOrCreate(path, fresh string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		return strings.TrimSpace(string(b)), nil
	}
	if err := os.WriteFile(path, []byte(fresh+"\n"), 0o600); err != nil {
		return "", err
	}
	return fresh, nil
}

func migrate(dsn string) error {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}
	db := stdlib.OpenDB(*cfg)
	defer func() { _ = db.Close() }()
	sub, err := fs.Sub(migrationsFS, "db/migrations")
	if err != nil {
		return err
	}
	goose.SetBaseFS(sub)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, ".")
}

// Run serves both listeners until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	_ = s.q.RequeueRunningWakes(ctx)
	appSrv := &http.Server{Addr: s.cfg.HTTPAddr, Handler: s.appMux(), ReadHeaderTimeout: 10 * time.Second}
	dmn, err := s.daemonServer()
	if err != nil {
		return err
	}
	errc := make(chan error, 2)
	go func() { errc <- serve(appSrv, func() error { return appSrv.ListenAndServe() }) }()
	go func() { errc <- serve(dmn, func() error { return dmn.ListenAndServeTLS("", "") }) }()
	go s.wakeLoop(ctx)
	go s.housekeeping(ctx)
	s.logger.Info("broker listening", "app", s.cfg.HTTPAddr, "daemon", s.cfg.DaemonAddr)
	select {
	case <-ctx.Done():
	case err := <-errc:
		return err
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = appSrv.Shutdown(sctx)
	_ = dmn.Shutdown(sctx)
	s.pool.Close()
	return nil
}

func serve(_ *http.Server, f func() error) error {
	if err := f(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) appMux() http.Handler {
	mux := http.NewServeMux()
	s.auth.Routes(mux)
	mux.Handle("GET /v1/ws", s.auth.Require(http.HandlerFunc(s.serveApp)))
	mux.Handle("GET /v1/threads/{id}/cover", s.auth.Require(http.HandlerFunc(s.threadCover)))
	mux.Handle("GET /v1/threads/{id}/steps/{index}", s.auth.Require(http.HandlerFunc(s.stepShot)))
	mux.Handle("POST /v1/files/{project}/upload", s.auth.Require(http.HandlerFunc(s.fileUpload)))
	mux.Handle("GET /v1/files/{project}/raw", s.auth.Require(http.HandlerFunc(s.fileDownload)))
	mux.Handle("GET /v1/files/{project}/thumb", s.auth.Require(http.HandlerFunc(s.fileThumb)))
	mux.HandleFunc("GET /v1/coordinator", s.serveCoordinator)
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.Handle("GET /v1/install.sh", http.HandlerFunc(s.installScript))
	mux.Handle("GET /v1/install.ps1", http.HandlerFunc(s.installPowerShell))
	mux.Handle("GET /v1/download/{file}", http.HandlerFunc(s.download))
	if s.cfg.WebDir != "" {
		files := http.FileServer(http.Dir(s.cfg.WebDir))
		mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Single-page app: unknown paths get index.html.
			p := filepath.Join(s.cfg.WebDir, filepath.Clean(r.URL.Path))
			if st, err := os.Stat(p); err != nil || st.IsDir() && r.URL.Path != "/" {
				http.ServeFile(w, r, filepath.Join(s.cfg.WebDir, "index.html"))
				return
			}
			files.ServeHTTP(w, r)
		}))
	}
	return securityHeaders(mux)
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		h.ServeHTTP(w, r)
	})
}

func (s *Server) daemonServer() (*http.Server, error) {
	u, err := url.Parse(s.cfg.DaemonURL)
	if err != nil {
		return nil, err
	}
	hosts := []string{u.Hostname(), "localhost", "127.0.0.1"}
	certPEM, key, err := s.ca.ServerCert(hosts)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(certPEM)
	if blk == nil {
		return nil, errors.New("server certificate is not PEM")
	}
	leaf := tls.Certificate{Certificate: [][]byte{blk.Bytes, s.ca.Cert.Raw}, PrivateKey: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/pair", s.servePair)
	mux.HandleFunc("GET /v1/daemon", s.serveDaemon)
	mux.HandleFunc("PUT /v1/checkpoints/{run}", s.checkpointPut)
	mux.HandleFunc("GET /v1/checkpoints/{run}", s.checkpointGet)
	mux.HandleFunc("GET /v1/files/{run}", s.filesList)
	mux.HandleFunc("GET /v1/files/{run}/raw", s.filesGet)
	mux.HandleFunc("PUT /v1/files/{run}/raw", s.filesPut)
	mux.HandleFunc("DELETE /v1/files/{run}/raw", s.filesDelete)
	mux.HandleFunc("GET /v1/download/{file}", s.download)
	return &http.Server{
		Addr:              s.cfg.DaemonAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{leaf},
			// Pairing has no client certificate yet; /v1/daemon requires one and verifies it in the handler,
			// so a machine that was away past its 24 h certificate can still come back and renew it.
			ClientAuth: tls.RequestClientCert,
		},
	}, nil
}

// housekeeping marks machines offline, moves runs off machines that stay away and expires approvals.
func (s *Server) housekeeping(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var lastCompact, lastRelease, lastRenew time.Time
	renewCheck := min(time.Minute, max(time.Second, s.cfg.LoginRenewEvery/4))
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.checkHeartbeats(ctx)
		s.expireApprovals(ctx)
		s.schedules.Tick(ctx)
		s.briefTick(ctx)
		s.memoryTick(ctx)
		s.sweepCheckpoints(ctx)
		if time.Since(lastRelease) > 30*time.Second {
			lastRelease = time.Now()
			s.releaseTick(ctx)
		}
		if time.Since(lastRenew) >= renewCheck {
			lastRenew = time.Now()
			s.renewLogins(ctx)
		}
		if time.Since(lastCompact) > time.Hour {
			lastCompact = time.Now()
			s.compactEvents(ctx)
		}
	}
}

// compactEvents drops superseded events (streamed deltas, terminal chunks, earlier states of the same item) older
// than the retention window. The latest event of every id stays, so a thread still replays its final messages,
// tool summaries, outputs and approvals for as long as it exists.
func (s *Server) compactEvents(ctx context.Context) {
	for {
		tag, err := s.pool.Exec(ctx, `DELETE FROM events WHERE ctid IN (
  SELECT e.ctid FROM events e WHERE e.ts < now() - make_interval(secs => $1)
    AND EXISTS (SELECT 1 FROM events f WHERE f.stream = e.stream AND f.id = e.id AND f.seq > e.seq)
  LIMIT 5000)`, s.cfg.Retention.Seconds())
		if err != nil {
			s.logger.Error("compact events", "err", err)
			return
		}
		if tag.RowsAffected() > 0 {
			s.logger.Info("compacted events", "rows", tag.RowsAffected())
		}
		if tag.RowsAffected() < 5000 {
			return
		}
	}
}

func (s *Server) audit(ctx context.Context, actor, action string, detail any) {
	b, _ := json.Marshal(detail)
	_ = s.q.Audit(ctx, store.AuditParams{Actor: actor, Action: action, Detail: b})
}

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

func (s *Server) emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	out, err := s.log.Append(ctx, stream, ev)
	if err != nil {
		s.logger.Error("append event", "stream", stream, "err", err)
		return ev
	}
	if project, ok := strings.CutPrefix(stream, "chat:"); ok {
		s.projectChanged(ctx, project, false)
	}
	return out
}

// ListenAddr helps tests that bind port 0.
func ListenAddr(l net.Listener) string { return l.Addr().String() }
