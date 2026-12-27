// Package workspaces is the front of a broker that serves several workspaces: the listeners, sign-in,
// the list of workspaces, and a server.Server for each.
package workspaces

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/fleet"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/gateway/apicheck"
	"example.com/app/broker/internal/gateway/content"
	"example.com/app/broker/internal/gateway/editor"
	"example.com/app/broker/internal/gateway/web"
	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/internal/worker/alive"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/certmanager"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/push"
	"example.com/app/shared/common"
	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/reach"
	"example.com/app/shared/db/gen/store"
)

// Host is the broker: it owns the two listeners, signs people in and hands each request to its workspace (a person's,
// or the one whose CA a computer's certificate names). Each workspace is a Server of its own, so nothing one keeps is
// within reach of a request for another.
type Host struct {
	cfg    server.Config
	pool   *pgxpool.Pool
	q      *store.Queries
	auth   *auth.Auth
	gh     *github.App
	apns   *push.APNs
	logger *slog.Logger
	// editors are the editors open through this broker, on their own origin.
	editors *editor.Hub
	// signer signs and checks the addresses of artifacts' pages for every workspace.
	signer *content.Signer
	// home is the first workspace: the one a broker had before it served several.
	home string
	// Restart starts the broker over with these variables added, once the owner made its GitHub App; nil does not.
	Restart func(env []string)
	// Stuck starts a broker over that answers nobody any more; nil leaves it as it is.
	Stuck func()
	// watch is the broker's own look at itself, and opening when the workspace that opens now began to, 0 for none.
	watch   *alive.Watch
	opening atomic.Int64
	// via takes the computers that come in through the public address ("via+" daemon URL), nil without one.
	via *reach.Listener
	// web serves the web app at / from its web server. Nil serves nothing there.
	web http.Handler
	// tokenGone is set once the first workspace's owner signed in and its setup token was deleted.
	tokenGone atomic.Bool

	mu sync.Mutex
	// servers are the open workspaces by id, and pinned every claimed workspace's id, open or not, by the
	// fingerprint of its CA. uses is what is in each open workspace now (open.go).
	servers map[string]*server.Server
	pinned  map[string]string
	uses    uses
	// stops end the work of each open workspace, for its removal.
	stops map[string]context.CancelFunc
	// running is set once the broker serves: a workspace opened after that starts its work at once.
	running context.Context //nolint:containedctx // the broker's own lifetime, for workspaces opened later
	// locks holds the lock of each open workspace, which its removal waits for (closing.go).
	locks *pgx.Conn
	// sweepEvery is how often the broker looks for workspaces being removed.
	sweepEvery time.Duration
}

// New opens the database, runs migrations, and opens every workspace that has an owner.
//
//nolint:gocritic // hugeParam: called once at start
func New(ctx context.Context, cfg server.Config, logger *slog.Logger) (*Host, error) {
	cfg.Defaults()
	app, err := webApp(&cfg)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return nil, err
	}
	h := &Host{
		cfg: cfg, pool: pool, q: q, web: app, logger: logger, servers: map[string]*server.Server{}, pinned: map[string]string{}, uses: newUses(),
		stops: map[string]context.CancelFunc{}, sweepEvery: 2 * time.Second, signer: content.NewSigner(),
	}
	h.watch = alive.New(cfg.StuckAfter, h.look, h.stuck)
	if _, via := reach.Split(cfg.DaemonURL); via {
		h.via = reach.NewListener()
	}
	if h.home, err = firstWorkspace(ctx, q); err != nil {
		return nil, err
	}
	// The first workspace's setup link is the one in the data folder, as before there were several.
	setupToken, err := openSetupToken(ctx, cfg.DataDir, tokenSealerFor(&cfg, h.home), h.owner(ctx, h.home) != "")
	if err != nil {
		return nil, err
	}
	if setupToken != "" {
		if err := q.SetWorkspaceSetup(ctx, store.SetWorkspaceSetupParams{ID: h.home, SetupHash: setupHash(setupToken)}); err != nil {
			return nil, err
		}
	}
	pu, err := url.Parse(cfg.PublicURL)
	if err != nil {
		return nil, err
	}
	h.auth, err = auth.New(q, auth.Config{
		RPID: pu.Hostname(), Origins: []string{strings.TrimRight(cfg.PublicURL, "/")},
		Claim: h.claim, Secure: pu.Scheme == "https", PublicURL: cfg.PublicURL,
		Mail: auth.SMTPMailer(cfg.SMTPURL, cfg.MailFrom), MailOutbox: mailOutbox(cfg),
		Recover: h.recoverOwner,
		GitHub:  auth.GitHubConfig{ClientID: cfg.GitHubClientID, ClientSecret: cfg.GitHubClientSecret, WebURL: cfg.GitHubWebURL, APIURL: cfg.GitHubAPIURL},
		Apple:   auth.AppleConfig{ClientID: cfg.AppleClientID, TeamID: cfg.AppleTeamID, KeyID: cfg.AppleKeyID, KeyFile: cfg.AppleKeyFile, URL: cfg.AppleURL},
		AppIDs:  cfg.AppIDs, TrustedProxies: cfg.TrustedProxies,
	})
	if err != nil {
		return nil, err
	}
	if h.editors, err = editor.New(editor.Config{URL: cfg.EditorURL, AppURL: cfg.PublicURL}, logger); err != nil {
		return nil, err
	}
	if err = contentHost(cfg.ContentURL, cfg.PublicURL, cfg.EditorURL); err != nil {
		return nil, err
	}
	h.auth.OnSignOut = h.editors.UserGone
	h.auth.OnSignIn = h.signedIn
	if h.apns, err = push.New(cfg.APNsKeyFile, cfg.APNsKeyID, cfg.APNsTeamID, cfg.APNsURL); err != nil {
		return nil, err
	}
	if h.gh, err = loadApp(&cfg); err != nil {
		return nil, err
	}
	// The repository token from Connect GitHub goes into the vault of the workspace of the person who connected.
	h.auth.OnGitHubToken = func(ctx context.Context, user, token string) error {
		u, err := q.GetUser(ctx, user)
		if err != nil {
			return err
		}
		s, err := h.server(ctx, u.WorkspaceID)
		if err != nil {
			return err
		}
		return s.PutGitHubToken(ctx, token)
	}
	all, err := q.ListWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	for _, ws := range all {
		// A workspace nobody claimed yet has nothing to serve: it is opened when its owner first signs in.
		if ws.ID != h.home && h.owner(ctx, ws.ID) == "" {
			if ws.SetupHash == nil {
				logger.Warn("a workspace removal did not finish: run `broker workspace remove <id> -yes` again", "workspace", ws.ID, "name", ws.Name)
			}
			continue
		}
		// Only the first is open from the start; another opens when an app or one of its computers reaches it.
		if pin := h.pinOf(ws); pin != "" && ws.ID != h.home {
			h.pinned[pin] = ws.ID
		}
	}
	if _, err := h.server(ctx, h.home); err != nil {
		return nil, err
	}
	if h.owner(ctx, h.home) == "" {
		// The setup link claims the workspace; only someone who can read this log or the data folder has it.
		logger.Info("no owner yet: open the setup link to claim this workspace", "url", setupLink(cfg.PublicURL, setupToken))
	}
	return h, nil
}

func setupHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func setupLink(publicURL, token string) string {
	return strings.TrimRight(publicURL, "/") + "/#setup=" + token
}

// claim is the workspace a setup link's token claims: one nobody signs in to yet. A workspace beside the first is
// claimed only on a broker that serves several.
func (h *Host) claim(ctx context.Context, token string) (string, bool) {
	id, err := h.q.UnclaimedWorkspace(ctx, setupHash(token))
	if err != nil || (id != h.home && !h.cfg.Workspaces) {
		return "", false
	}
	return id, true
}

// owner is the person a workspace belongs to, "" while nobody claimed it.
func (h *Host) owner(ctx context.Context, workspace string) string {
	id, err := h.q.WorkspaceOwner(ctx, workspace)
	if err != nil {
		return ""
	}
	return id
}

// server is a workspace's Server, opened if it is closed, for something that does not stay in it.
func (h *Host) server(ctx context.Context, workspace string) (*server.Server, error) {
	s, _, err := h.reach(ctx, workspace, false)
	return s, err
}

// reach opens a workspace if it is closed. With stay it counts as in it until done is called.
func (h *Host) reach(ctx context.Context, workspace string, stay bool) (s *server.Server, done func(), err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s = h.servers[workspace]; s == nil {
		if s, err = h.openClosed(ctx, workspace); err != nil {
			return nil, nil, err
		}
	}
	if !stay {
		h.uses.touch(workspace, time.Now())
		return s, func() {}, nil
	}
	h.uses.take(workspace)
	var once sync.Once
	return s, func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.uses.give(workspace, time.Now())
		})
	}, nil
}

// openClosed opens a closed workspace's Server. Called with h.mu held.
func (h *Host) openClosed(ctx context.Context, workspace string) (*server.Server, error) {
	h.opening.Store(time.Now().UnixNano())
	defer h.opening.Store(0)
	ws, err := h.q.GetWorkspace(ctx, workspace)
	if err != nil {
		return nil, errors.New("no such workspace")
	}
	if gone, err := h.removing(ctx, []string{ws.ID}); err != nil || len(gone) > 0 {
		h.unpin(ws.ID)
		return nil, errors.New("no such workspace")
	}
	// A lock held elsewhere is a removal that began since, or another broker on this database.
	held, err := h.hold(ctx, ws.ID)
	if err != nil {
		return nil, err
	}
	if gone, err := h.removing(ctx, []string{ws.ID}); !held && (err != nil || len(gone) > 0) {
		return nil, errors.New("no such workspace")
	}
	s, err := h.openServer(ctx, ws)
	if err != nil {
		if held {
			h.unhold(ctx, ws.ID)
		}
		return nil, err
	}
	h.servers[ws.ID], h.pinned[s.Pin()] = s, ws.ID
	if h.running != nil {
		h.start(ws.ID, s)
	}
	h.logger.Info("workspace open", "workspace", ws.ID, "schema", ws.SchemaName)
	return s, nil
}

// openServer opens a workspace's Server in its own schema and data folder.
func (h *Host) openServer(ctx context.Context, ws store.Workspace) (*server.Server, error) {
	cfg, err := workspaceConfig(ctx, h, ws)
	if err != nil {
		return nil, err
	}
	return server.Open(context.WithoutCancel(ctx), ws.ID, cfg, server.Shared{
		Auth: h.auth, GitHub: h.gh, APNs: h.apns, Logger: h.logger, Editor: h.editors, Content: h.signer, Owner: h.owner,
		First: h.home, RepositoryTaken: h.repositoryTaken,
	})
}

// namedID is the workspace a computer asks for with its TLS server name (the fingerprint of the workspace's CA).
// A name that is no workspace's gets the first one: computers paired before a broker served several send none.
func (h *Host) namedID(serverName string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if id, ok := h.pinned[common.FingerprintOf(serverName)]; ok {
		return id
	}
	return h.home
}

// named is the Server of the workspace a computer names, opened if it is closed; the first one if it cannot be.
func (h *Host) named(serverName string) *server.Server {
	if s, err := h.server(context.Background(), h.namedID(serverName)); err == nil {
		return s
	}
	s, _ := h.server(context.Background(), h.home)
	return s
}

// unpin forgets a removed workspace's pin. Called with h.mu held.
func (h *Host) unpin(id string) {
	for pin, of := range h.pinned {
		if of == id {
			delete(h.pinned, pin)
		}
	}
}

// Run serves both listeners until ctx ends.
func (h *Host) Run(ctx context.Context) error {
	go h.sweepEditors(ctx)
	go fleet.NewFetch(h.cfg.Installs(), h.cfg.ReleaseURL, h.logger).Run(ctx)
	app, err := h.bucketRelay(h.editorGate(h.contentGate(apicheck.Wrap("app", h.appMux()))))
	if err != nil {
		return err
	}
	app = metrics.HTTP("app", app)
	appSrv := &http.Server{Addr: h.cfg.HTTPAddr, Handler: app, ReadHeaderTimeout: 10 * time.Second}
	httpsSrv, acmeSrv, err := h.httpsServers(app)
	if err != nil {
		return err
	}
	dmn := &http.Server{
		Addr: h.cfg.DaemonAddr,
		Handler: metrics.HTTP("daemon", apicheck.Wrap("daemon", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := ""
			if r.TLS != nil {
				name = r.TLS.ServerName
			}
			if !h.serving(w, r, h.namedID(name), (*server.Server).Daemon) && !h.serving(w, r, h.home, (*server.Server).Daemon) {
				http.Error(w, "the workspace is not available", http.StatusServiceUnavailable)
				return
			}
		}))),
		ReadHeaderTimeout: 10 * time.Second,
		// The most there is: what a computer sends from far away waits for the broker's word after so much.
		HTTP2: &http.HTTP2Config{MaxReceiveBufferPerConnection: 4<<20 - 1, MaxReceiveBufferPerStream: 4<<20 - 1},
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			// Each workspace has its own CA: the certificate is the one of the workspace the computer names.
			GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
				return h.named(hello.ServerName).Leaf(), nil
			},
			// Pairing has no client certificate yet; /v1/daemon requires one and verifies it in the handler,
			// so a machine that was away past its 24 h certificate can still come back and renew it.
			ClientAuth: tls.RequestClientCert,
		},
	}
	h.serve(ctx)
	errc := make(chan error, 6)
	mtr := h.metricsServer()
	if mtr != nil {
		go func() { errc <- serve(mtr, mtr.ListenAndServe) }()
		h.logger.Info("serving metrics", "addr", h.cfg.MetricsAddr)
	}
	go func() { errc <- serve(appSrv, func() error { return appSrv.ListenAndServe() }) }()
	go func() { errc <- serve(dmn, func() error { return dmn.ListenAndServeTLS("", "") }) }()
	if httpsSrv != nil {
		go func() { errc <- serve(httpsSrv, func() error { return httpsSrv.ListenAndServeTLS("", "") }) }()
		go func() { errc <- serve(acmeSrv, acmeSrv.ListenAndServe) }()
	}
	if h.via != nil {
		// The same server, certificates and checks as the daemon port, on the connections the app listener hands over.
		go func() { errc <- serve(dmn, func() error { return dmn.ServeTLS(h.via, "", "") }) }()
		defer func() { _ = h.via.Close() }()
	}
	h.logger.Info("broker listening", "app", h.cfg.HTTPAddr, "daemon", h.cfg.DaemonAddr)
	h.watchItself(ctx)
	if httpsSrv != nil {
		h.logger.Info("serving HTTPS with certificates from ACME", "https", h.cfg.TLS.HTTPSAddr, "acme", h.cfg.TLS.ACMEAddr, "hosts", certmanager.HostsOf(h.cfg.PublicURL, h.cfg.EditorURL, h.cfg.ContentURL))
	}
	select {
	case <-ctx.Done():
	case err := <-errc:
		return err
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = appSrv.Shutdown(sctx)
	_ = dmn.Shutdown(sctx)
	if mtr != nil {
		_ = mtr.Shutdown(sctx)
	}
	if httpsSrv != nil {
		_ = httpsSrv.Shutdown(sctx)
		_ = acmeSrv.Shutdown(sctx)
	}
	h.mu.Lock()
	for _, s := range h.servers {
		s.Close()
	}
	h.dropLocks()
	h.mu.Unlock()
	h.pool.Close()
	return nil
}

func serve(_ *http.Server, f func() error) error {
	if err := f(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// webApp passes the web app's requests to its web server, nil when the broker has none.
func webApp(cfg *server.Config) (http.Handler, error) {
	if cfg.WebURL == "" {
		return nil, nil //nolint:nilnil // no web app is a way to run a broker, not an error
	}
	return web.Proxy(cfg.WebURL)
}

func (h *Host) appMux() http.Handler {
	mux := http.NewServeMux()
	h.auth.Routes(mux)
	// Everything else under /v1 is a signed-in request: it goes to the workspace of the person who asks.
	mux.Handle("/v1/", h.auth.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := auth.FromContext(r.Context())
		if !h.serving(w, r, id.Workspace, (*server.Server).App) {
			http.Error(w, "your workspace is not available", http.StatusServiceUnavailable)
			return
		}
	})))
	app := h.githubApp()
	app.Routes(mux)
	app.AppRoutes(mux, h.auth.Require)
	mux.HandleFunc("GET /v1/health", h.health)
	mux.HandleFunc("GET /c/{token}/{path...}", h.content)
	mux.HandleFunc("/c/", http.NotFound)
	mux.Handle("GET /lib/{path...}", content.NewLib(filepath.Join(h.cfg.DataDir, "lib"), h.cfg.LibSource, artifact.Libraries, nil))
	mux.HandleFunc("/lib/", http.NotFound)
	if h.via != nil {
		mux.Handle("GET "+reach.Path, h.via)
	}
	// The install scripts and the daemon binaries are the same for every workspace.
	installs := h.named("").Installs()
	mux.Handle("GET /v1/install.sh", http.HandlerFunc(installs.Script))
	mux.Handle("GET /v1/install.ps1", http.HandlerFunc(installs.PowerShell))
	mux.Handle("GET /v1/download/{file}", http.HandlerFunc(installs.Download))
	if app := h.web; app != nil {
		// Every method, as "/v1/" above: the mux refuses a pattern with fewer methods and a wider path beside it.
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			app.ServeHTTP(w, r)
		})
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
