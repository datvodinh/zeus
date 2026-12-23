package stack

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/codehost"
)

// Broker is a running broker on fresh ports and a fresh database.
type Broker struct {
	t         testing.TB
	URL       string // http://localhost:P
	DaemonURL string // https://localhost:Q, or via+http://localhost:P with Options.Via
	// DirectURL is the daemon listener's own port, whatever DaemonURL says.
	DirectURL string
	DataDir   string
	DB        string
	Proc      *Proc
	httpPort  int
	// EditorURL is the origin editors are shown on, when the broker was started with Options.Editor.
	EditorURL string
	// ContentURL is the host artifacts' pages run on, when the broker was started with Options.Content.
	ContentURL string
	dmnPort    int
	extra      []string
	env        []string
	// owner is the browser Owner signed up with.
	owner *Browser
	// setupToken is the first workspace's, as SetupToken first read it.
	setupToken string
	// api is the report of the OpenAPI check (apicheck.go), nil with Options.NoAPICheck.
	api *apiReport
	// GitHub is the stand-in GitHub whose App the broker has, nil when the test brought its own or none.
	GitHub *codehost.Host
	// coord is the computer StartCoordinator paired, nil before; hostMu keeps two first projects from pairing two.
	coord  *Coordinator
	hostMu sync.Mutex
	// noAutoHost is Options.NoAutoHost; askFirst is Options.AskFirst.
	noAutoHost bool
	askFirst   bool
	// bin is the broker binary it runs: broker, or broker-files for Options.KeysInFiles.
	bin string
	// StepUpBy, when set, stands in for a browser's passkey step-up: for an owner whose passkey is in a real browser.
	StepUpBy func()
}

// Options tune timing for tests.
type Options struct {
	Heartbeat   time.Duration
	MoveAfter   time.Duration
	ApprovalTTL time.Duration
	// WebURL is the web server the broker passes the web app's requests to (StartWebServer for a built app).
	WebURL string
	// Via has computers reach the broker through its public address (the app listener), as behind a tunnel.
	Via bool
	// Env is extra broker environment (sign-in providers, mail).
	Env []string
	// Args are extra broker flags.
	Args []string
	// DB is the database the broker runs on; a fresh one when empty.
	DB string
	// DataDir is the broker's data folder, as a release before left it; a new one when empty.
	DataDir string
	// KeysInFiles starts the broker without OpenBao, as releases before connectors P4 did (broker-files): it
	// stores no connector, and RestartWith(OpenBaoArgs()...) gives it OpenBao.
	KeysInFiles bool
	// Editor gives the broker an origin for editors: the same listener under another host name (Broker.EditorURL).
	Editor bool
	// Content gives the broker a host for artifacts' pages, as Editor does (Broker.ContentURL).
	Content bool
	// NoAPICheck runs the broker without checking its HTTP against proto/openapi (the speed tests, whose numbers
	// it would skew).
	NoAPICheck bool
	// NoGitHubApp runs the broker with no GitHub App. Otherwise it gets the stand-in GitHub's App (Broker.GitHub)
	// unless Env names an App of its own: a project needs a repository the App reaches.
	NoGitHubApp bool
	// NoMailOutbox runs the broker as a stack with no mail server does: no email sign-in. Otherwise sign-in codes go
	// to the outbox file MailCode reads (BROKER_MAIL_OUTBOX=1).
	NoMailOutbox bool
	// S3ViaBroker gives workers the broker's own address for its bucket (-s3-public set to its public URL), as the
	// stack does for a SeaweedFS only its network reaches: the broker relays their requests.
	S3ViaBroker bool
	// NoAutoHost leaves a project made with no computer to take it refused. Otherwise the owner's coordinator
	// computer is paired first (StartCoordinator), since the broker holds no project.
	NoAutoHost bool
	// AskFirst leaves a project with only the computer its coordinator runs on, so it asks before it uses another.
	// Otherwise every project may use every paired computer (access.go).
	AskFirst bool
}

// StartBroker runs a broker.
func StartBroker(t testing.TB, o Options) *Broker {
	if o.Heartbeat == 0 {
		o.Heartbeat = time.Second
	}
	if o.MoveAfter == 0 {
		o.MoveAfter = 3 * time.Second
	}
	if o.ApprovalTTL == 0 {
		o.ApprovalTTL = 2 * time.Minute
	}
	if o.DB == "" {
		o.DB = FreshDB(t)
	}
	if o.DataDir == "" {
		o.DataDir = t.TempDir()
	}
	b := &Broker{t: t, DataDir: o.DataDir, DB: o.DB, httpPort: FreePort(t), dmnPort: FreePort(t), noAutoHost: o.NoAutoHost, askFirst: o.AskFirst}
	b.URL = fmt.Sprintf("http://localhost:%d", b.httpPort)
	b.DirectURL = fmt.Sprintf("https://localhost:%d", b.dmnPort)
	b.DaemonURL = b.DirectURL
	if o.Via {
		b.DaemonURL = "via+" + b.URL
	}
	b.extra = []string{"-heartbeat", o.Heartbeat.String(), "-move-after", o.MoveAfter.String(), "-approval-ttl", o.ApprovalTTL.String()}
	if o.WebURL != "" {
		b.extra = append(b.extra, "-web-url", o.WebURL)
	}
	if o.Editor {
		// A name of its own: nothing else reaches the broker by it. A browser takes *.localhost for this computer;
		// a Go test dials the listener itself (see e2e/go/editor).
		b.EditorURL = fmt.Sprintf("http://editor.localhost:%d", b.httpPort)
		b.extra = append(b.extra, "-editor-url", b.EditorURL)
	}
	if o.Content {
		b.ContentURL = fmt.Sprintf("http://content.localhost:%d", b.httpPort)
		b.extra = append(b.extra, "-content-url", b.ContentURL)
	}
	if o.S3ViaBroker {
		b.extra = append(b.extra, "-s3-public", b.URL)
	}
	b.extra = append(b.extra, o.Args...)
	b.env = slices.Clone(o.Env)
	b.bin = "broker"
	if o.KeysInFiles {
		b.bin = "broker-files"
		b.env = append(b.env, "BROKER_BAO_ADDR=", "BROKER_BAO_TOKEN_FILE=")
	}
	if !o.NoMailOutbox {
		b.env = append([]string{"BROKER_MAIL_OUTBOX=1"}, b.env...)
	}
	// A test that brings its own GitHub (an App, or the sign-in server) keeps it: one GitHub a broker.
	ownGitHub := slices.ContainsFunc(o.Env, func(e string) bool {
		return strings.HasPrefix(e, "BROKER_GITHUB_APP_ID=") || strings.HasPrefix(e, "BROKER_GITHUB_API_URL=") || strings.HasPrefix(e, "BROKER_GITHUB_WEB_URL=")
	})
	if !o.NoGitHubApp && !ownGitHub {
		b.GitHub = codehost.Start(t, RepoOwner, "web")
		b.env = append(b.env, b.GitHub.Env()...)
	}
	if !o.NoAPICheck {
		b.env = append(b.apiCheckEnv(t), b.env...)
	}
	b.start()
	return b
}

func (b *Broker) start() {
	args := append([]string{
		"-data", b.DataDir, "-db", b.DB,
		"-http", fmt.Sprintf("127.0.0.1:%d", b.httpPort), "-daemon", fmt.Sprintf("127.0.0.1:%d", b.dmnPort),
		"-public-url", b.URL, "-daemon-url", b.DaemonURL,
	}, b.extra...)
	b.Proc = Start(b.t, "broker", Bin(b.t, b.bin), b.env, args...)
	Eventually(b.t, Patience(30*time.Second), "broker health", func() bool {
		r, err := http.Get(b.URL + "/v1/health")
		if err != nil {
			return false
		}
		_ = r.Body.Close()
		return r.StatusCode == http.StatusOK
	})
}

// Restart stops and starts the broker on the same ports, data and database.
func (b *Broker) Restart() {
	b.Proc.Stop()
	b.start()
}

// OpenBaoArgs are the broker flags for the dev stack's OpenBao, which every broker started here has already.
func OpenBaoArgs() []string { return []string{"-bao", BaoAddr, "-bao-token-file", BaoTokenFile} }

// RestartWith is Restart with more flags from here on.
func (b *Broker) RestartWith(args ...string) {
	b.extra = append(b.extra, args...)
	b.Restart()
}

// RestartWithEnv is Restart with more environment from here on, as OpenBao's secret/broker gives it.
func (b *Broker) RestartWithEnv(env ...string) {
	b.env = append(b.env, env...)
	b.Restart()
}

// Stop stops the broker process (its data and database stay).
func (b *Broker) Stop() { b.Proc.Stop() }

// Start starts a stopped broker again on the same ports, data and database.
func (b *Broker) Start() { b.start() }

// SQL runs a statement on the broker's database, to stand in for the world while the broker is down
// (for example, time passing). Tests never use it while the broker runs.
func (b *Broker) SQL(query string, args ...any) {
	ctx := context.Background()
	c, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	if _, err := c.Exec(ctx, query, args...); err != nil {
		b.t.Fatalf("sql: %v", err)
	}
}

// StreamSchema is the schema whose events hold a stream: a project's computer keeps its records in a schema of its
// own in the test database, the broker its streams in public.
func (b *Broker) StreamSchema(stream string) string {
	for _, sc := range b.Strings(`SELECT table_schema::text FROM information_schema.tables
		WHERE table_name = 'stream_heads' AND table_schema LIKE 'records\_%' ORDER BY table_schema`) {
		if b.Strings(`SELECT count(*)::text FROM `+sc+`.stream_heads WHERE stream = $1`, stream)[0] != "0" {
			return sc
		}
	}
	return "public"
}

// holdsSQL counts the rows of the project tables the broker's own database still has, in public.
const holdsSQL = `SELECT coalesce(sum((xpath('/row/n/text()',
	query_to_xml(format('SELECT count(*) AS n FROM public.%I', t), false, true, '')))[1]::text::int), 0)::text
	FROM unnest(ARRAY['projects', 'threads', 'runs', 'wakes', 'approvals', 'questions', 'schedules', 'schedule_runs',
		'coordinator_state', 'conversations', 'peer_messages', 'project_outbox', 'memory_entries', 'pull_requests',
		'project_files', 'checkpoints', 'capability_calls', 'state_changes']) t
	WHERE to_regclass('public.' || t) IS NOT NULL`

// Holds is how many rows of a project the broker's own database keeps, "0" since it holds no project. A table it
// dropped counts none.
func (b *Broker) Holds() string { return b.Strings(holdsSQL)[0] }

// Strings runs a query that returns one text column and gives its rows.
func (b *Broker) Strings(query string, args ...any) []string {
	ctx := context.Background()
	c, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	rows, err := c.Query(ctx, query, args...)
	if err != nil {
		b.t.Fatalf("sql: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			b.t.Fatalf("sql: %v", err)
		}
		out = append(out, s)
	}
	return out
}

// SetupToken is the owner setup token the broker wrote on first start.
func (b *Broker) SetupToken() string {
	if b.setupToken != "" {
		return b.setupToken
	}
	v, err := os.ReadFile(filepath.Join(b.DataDir, "owner-setup-token"))
	if errors.Is(err, os.ErrNotExist) {
		// Sealed in OpenBao (-bao): the operator's command opens it.
		cmd := exec.Command(Bin(b.t, b.bin), append(append([]string{"-data", b.DataDir, "-db", b.DB, "-public-url", b.URL}, b.extra...), "-cmd", "setup-link")...)
		cmd.Env = append(os.Environ(), b.env...)
		v, err = cmd.Output()
		_, v, _ = bytes.Cut(v, []byte("#setup="))
	}
	if err != nil || len(bytes.TrimSpace(v)) == 0 {
		b.t.Fatalf("setup token: %v %s", err, v)
	}
	// The broker deletes the token once the workspace has an owner; tests that try it again after that keep it.
	b.setupToken = strings.TrimSpace(string(v))
	return b.setupToken
}

// MailCode is the latest six-digit sign-in code mailed to an address (from the broker's outbox file).
func (b *Broker) MailCode(to string) string {
	raw, _ := os.ReadFile(filepath.Join(b.DataDir, "mail-outbox.jsonl"))
	code := ""
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		var m struct{ To, Body string }
		if json.Unmarshal([]byte(line), &m) != nil || !strings.EqualFold(m.To, to) {
			continue
		}
		if i := strings.Index(m.Body, "code is "); i >= 0 && len(m.Body) >= i+14 {
			code = m.Body[i+8 : i+14]
		}
	}
	return code
}

// Browser is an HTTP client with a cookie jar and a passkey, like one signed-in browser.
type Browser struct {
	t       testing.TB
	b       *Broker
	HTTP    *http.Client
	Passkey *Passkey
}

// NewBrowser makes a browser with a fresh authenticator.
func (b *Broker) NewBrowser() *Browser {
	jar, _ := cookiejar.New(nil)
	return &Browser{t: b.t, b: b, HTTP: &http.Client{Jar: jar, Timeout: 30 * time.Second}, Passkey: NewPasskey("localhost", b.URL)}
}

// Post sends JSON and returns status and body.
func (br *Browser) Post(path string, body any) (int, []byte) {
	var rd io.Reader = http.NoBody
	if body != nil {
		j, _ := json.Marshal(body)
		rd = bytes.NewReader(j)
	}
	req, _ := http.NewRequest(http.MethodPost, br.b.URL+path, rd)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", br.b.URL)
	res, err := br.HTTP.Do(req)
	if err != nil {
		br.t.Fatalf("POST %s: %v", path, err)
	}
	defer func() { _ = res.Body.Close() }()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

// Get fetches a path.
func (br *Browser) Get(path string) (int, []byte) {
	res, err := br.HTTP.Get(br.b.URL + path)
	if err != nil {
		br.t.Fatalf("GET %s: %v", path, err)
	}
	defer func() { _ = res.Body.Close() }()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

// Register creates a passkey (first owner with the setup token, or an extra passkey when signed in).
func (br *Browser) Register(name, setupToken string) (int, []string) {
	st, opts := br.Post("/v1/auth/register/begin", map[string]string{"name": name, "setupToken": setupToken})
	if st != 200 {
		return st, nil
	}
	cred, err := br.Passkey.Create(opts)
	if err != nil {
		br.t.Fatal(err)
	}
	st, body := br.Post("/v1/auth/register/finish", json.RawMessage(cred))
	var res struct {
		RecoveryCodes []string `json:"recoveryCodes"`
	}
	_ = json.Unmarshal(body, &res)
	if st != 200 {
		br.t.Logf("register finish: %d %s", st, body)
	}
	return st, res.RecoveryCodes
}

// SignIn uses the passkey.
func (br *Browser) SignIn() int {
	st, opts := br.Post("/v1/auth/login/begin", nil)
	if st != 200 {
		return st
	}
	cred, err := br.Passkey.Get(opts)
	if err != nil {
		br.t.Fatal(err)
	}
	st, body := br.Post("/v1/auth/login/finish", json.RawMessage(cred))
	if st != 200 {
		br.t.Logf("login finish: %d %s", st, body)
	}
	return st
}

// State reads /v1/auth/state.
func (br *Browser) State() map[string]any {
	_, b := br.Get("/v1/auth/state")
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

// Cookie is the session cookie header value.
func (br *Browser) Cookie() string {
	u, _ := url.Parse(br.b.URL)
	var parts []string
	for _, c := range br.HTTP.Jar.Cookies(u) {
		parts = append(parts, c.Name+"="+c.Value)
	}
	return strings.Join(parts, "; ")
}

// SetCookie puts a session cookie (name=value; …) from a real browser into this one.
func (br *Browser) SetCookie(cookie string) {
	u, _ := url.Parse(br.b.URL)
	var cs []*http.Cookie
	for kv := range strings.SplitSeq(cookie, "; ") {
		if name, value, ok := strings.Cut(kv, "="); ok {
			cs = append(cs, &http.Cookie{Name: name, Value: value, Path: "/"})
		}
	}
	br.HTTP.Jar.SetCookies(u, cs)
}

// ActAs sets the signed-in browser the stack pairs the coordinator's computer with, for a test that signed the owner
// in itself.
func (b *Broker) ActAs(br *Browser) { b.owner = br }

// Owner signs up the owner and opens the app socket.
func (b *Broker) Owner() (*Browser, *App) {
	br := b.NewBrowser()
	if st, codes := br.Register("Dana", b.SetupToken()); st != 200 || len(codes) != 8 {
		b.t.Fatalf("owner sign-up: status %d, %d recovery codes", st, len(codes))
	}
	b.owner = br
	app := br.Open()
	return br, app
}

// AddWorkspace has the broker's operator make a workspace (`broker workspace add`) and returns the token of the
// one-time setup link the command prints.
func (b *Broker) AddWorkspace(name string) string {
	b.t.Helper()
	out, err := exec.Command(Bin(b.t, "broker"), "-data", b.DataDir, "-db", b.DB, "-public-url", b.URL, "workspace", "add", name).Output()
	if err != nil {
		b.t.Fatalf("workspace add: %v", err)
	}
	_, token, ok := strings.Cut(strings.TrimSpace(string(out)), "#setup=")
	if !ok || !strings.HasPrefix(string(out), b.URL) {
		b.t.Fatalf("workspace add printed %q", out)
	}
	return token
}

// Workspace runs one of the operator's `broker workspace` commands on this broker's data and database, and gives
// what it printed (stdout, then stderr) and how it ended.
func (b *Broker) Workspace(args ...string) (string, error) {
	b.t.Helper()
	cmd := exec.Command(Bin(b.t, "broker"), append([]string{"-data", b.DataDir, "-db", b.DB, "-public-url", b.URL, "workspace"}, args...)...)
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	return out.String() + errOut.String(), err
}

// RepoOwner is the organization the stand-in GitHub's App is installed on, in every test.
const RepoOwner = "acme"

// NewRepository is a repository name no project of the test has: a project makes it through the App
// (MakeRepository), since a project needs one GitHub repository of its own.
func NewRepository(name string) string {
	raw := make([]byte, 3)
	_, _ = rand.Read(raw)
	slug := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		}
		return '-'
	}, name)
	slug = strings.Trim(slug, "-")
	if len(slug) > 30 {
		slug = slug[:30]
	}
	if slug == "" {
		slug = "project"
	}
	return RepoOwner + "/" + slug + "-" + hex.EncodeToString(raw)
}
