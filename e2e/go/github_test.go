package e2e

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// fakeGitHub is a GitHub with one App: installation lookups and tokens (JWT checked against the app's key), a
// repository read, pull requests, and real git smart HTTP (git http-backend) that accepts only tokens scoped to the
// pushed repository.
type fakeGitHub struct {
	t       *testing.T
	srv     *httptest.Server
	key     *rsa.PrivateKey
	keyFile string
	appID   string
	root    string

	mu        sync.Mutex
	n         int
	tokens    map[string][]string
	tokenAsks [][]string
	pulls     []map[string]any
	pushes    []string
	refused   []string
}

func newFakeGitHub(t *testing.T, owner string, repos ...string) *fakeGitHub {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &fakeGitHub{t: t, key: key, appID: "4242", root: t.TempDir(), tokens: map[string][]string{}}
	g.keyFile = filepath.Join(t.TempDir(), "app.pem")
	_ = os.WriteFile(g.keyFile, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}), 0o600)
	for _, r := range repos {
		bare := filepath.Join(g.root, owner, r+".git")
		gitRun(t, "", "init", "-q", "--bare", "-b", "main", bare)
		gitRun(t, bare, "config", "http.receivepack", "true")
		seed := t.TempDir()
		gitRun(t, seed, "init", "-q", "-b", "main")
		_ = os.WriteFile(filepath.Join(seed, "README.md"), []byte("# "+r+"\n"), 0o600)
		gitRun(t, seed, "add", ".")
		gitRun(t, seed, "-c", "user.name=seed", "-c", "user.email=seed@example.com", "commit", "-q", "-m", "first")
		gitRun(t, seed, "push", "-q", bare, "main")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/{o}/{r}/installation", func(w http.ResponseWriter, r *http.Request) {
		if !g.appAuth(r) {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		if r.PathValue("o") != owner {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprint(w, `{"id":77}`)
	})
	mux.HandleFunc("POST /app/installations/77/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		if !g.appAuth(r) {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		var in struct {
			Repositories []string          `json:"repositories"`
			Permissions  map[string]string `json:"permissions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		g.mu.Lock()
		g.n++
		tok := fmt.Sprintf("ghs_fake%04d", g.n)
		var scope []string
		for _, n := range in.Repositories {
			scope = append(scope, owner+"/"+n)
		}
		g.tokens[tok] = scope
		g.tokenAsks = append(g.tokenAsks, scope)
		g.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"token": tok, "expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)})
	})
	mux.HandleFunc("GET /repos/{o}/{r}", func(w http.ResponseWriter, r *http.Request) {
		if !g.tokenFor(r, r.PathValue("o")+"/"+r.PathValue("r")) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprint(w, `{"default_branch":"main"}`)
	})
	mux.HandleFunc("POST /repos/{o}/{r}/pulls", func(w http.ResponseWriter, r *http.Request) {
		repo := r.PathValue("o") + "/" + r.PathValue("r")
		if !g.tokenFor(r, repo) {
			http.Error(w, `{"message":"Resource not accessible by integration"}`, http.StatusForbidden)
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		in["repo"] = repo
		g.mu.Lock()
		g.pulls = append(g.pulls, in)
		n := len(g.pulls)
		g.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"number": n, "html_url": fmt.Sprintf("%s/%s/pull/%d", g.srv.URL, repo, n)})
	})
	backend := filepath.Join(strings.TrimSpace(gitOut(t, "", "--exec-path")), "git-http-backend")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		i := strings.Index(r.URL.Path, ".git/")
		if i < 0 {
			http.NotFound(w, r)
			return
		}
		repo := strings.Trim(r.URL.Path[:i], "/")
		_, pass, _ := r.BasicAuth()
		g.mu.Lock()
		ok := slices.Contains(g.tokens[pass], repo)
		if !ok {
			g.refused = append(g.refused, repo)
		} else if strings.HasSuffix(r.URL.Path, "/git-receive-pack") {
			g.pushes = append(g.pushes, repo+" "+pass)
		}
		g.mu.Unlock()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="GitHub"`)
			http.Error(w, "Invalid username or token.", http.StatusUnauthorized)
			return
		}
		h := &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + g.root, "GIT_HTTP_EXPORT_ALL=1", "REMOTE_USER=x-access-token"}}
		h.ServeHTTP(w, r)
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

func (g *fakeGitHub) appAuth(r *http.Request) bool {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return false
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return false
	}
	head, _ := base64.RawURLEncoding.DecodeString(parts[0])
	body, _ := base64.RawURLEncoding.DecodeString(parts[1])
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	var h struct {
		Alg string `json:"alg"`
	}
	var c struct {
		Iss string `json:"iss"`
		Exp int64  `json:"exp"`
	}
	if json.Unmarshal(head, &h) != nil || json.Unmarshal(body, &c) != nil || h.Alg != "RS256" {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(&g.key.PublicKey, crypto.SHA256, sum[:], sig) != nil {
		return false
	}
	return c.Iss == g.appID && c.Exp > time.Now().Unix() && c.Exp <= time.Now().Add(10*time.Minute).Unix()
}

func (g *fakeGitHub) tokenFor(r *http.Request, repo string) bool {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "token ")
	if !ok {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Contains(g.tokens[tok], repo)
}

// web is where git remotes point: a name, so git inside an agent's network namespace goes through the egress proxy.
func (g *fakeGitHub) web() string { return strings.Replace(g.srv.URL, "127.0.0.1", "localhost", 1) }

func (g *fakeGitHub) env() []string {
	return []string{"BROKER_GITHUB_APP_ID=" + g.appID, "BROKER_GITHUB_APP_KEY_FILE=" + g.keyFile,
		"BROKER_GITHUB_API_URL=" + g.srv.URL, "BROKER_GITHUB_WEB_URL=" + g.web()}
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	gitOut(t, dir, args...)
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

const coordRepo = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
 {"match":["New event"],"steps":[{"text":"noted"}]}
]}`

// A worker pushes a branch and opens a pull request without ever holding a GitHub token: git asks the daemon, the
// daemon asks the broker, and the broker mints an hour-long App token for the task's repository only. Pushing and
// opening the pull request each ask in the Inbox first; a repository outside the task gets no credential.
func TestGitHubPushAndPullRequest(t *testing.T) {
	gh := newFakeGitHub(t, "acme", "web", "billing")
	commit := `git checkout -q -b fix-total && echo fixed > total.txt && git add total.txt && git -c user.name=agent -c user.email=agent@example.com commit -q -m "Fix the total"`
	worker := fmt.Sprintf(`{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":%q,"description":"Commit the fix"}},
   {"tool":"Bash","input":{"command":"env | grep -c -E '^(GH_TOKEN|GITHUB_TOKEN)=' ; git push -q origin fix-total 2>&1 && echo pushed","description":"Push the branch"}},
   {"mcp":"open_pull_request","args":{"title":"Fix the total","body":"Rounds once, at the end."}},
   {"tool":"Bash","input":{"command":"git push -q %s/acme/billing.git fix-total 2>&1; echo exit=$?","description":"Push to another repository"}},
   {"text":"opened"}]}
]}`, commit, gh.web())

	b := stack.StartBroker(t, stack.Options{Env: gh.env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(coordRepo)
	checkout := filepath.Join(t.TempDir(), "web")
	gitRun(t, "", "clone", "-q", filepath.Join(gh.root, "acme", "web.git"), checkout)
	gitRun(t, checkout, "remote", "set-url", "origin", gh.web()+"/acme/web.git")
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": checkout}})

	th := startThread(t, app, pr.Id, "start: fix")
	// 1. git push is a push: it waits in the Inbox, then git gets its token from the broker.
	seen := map[string]bool{}
	push := pendingCard(t, app, th, seen)
	if push.Action != "push" || !strings.Contains(push.Detail, "git push") {
		t.Fatalf("push card %+v", push)
	}
	if err := resolve(app, push.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	// 2. Opening the pull request is a push too, and the card says exactly what will happen.
	card := pendingCard(t, app, th, seen)
	if card.Action != "push" || card.Detail != "Open a pull request on acme/web: fix-total into the default branch" || card.Why != "Fix the total" {
		t.Fatalf("pull request card %+v", card)
	}
	if err := resolve(app, card.Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
	// 3. The push to a repository outside the task asks too; allowed, git still gets no credential.
	other := pendingCard(t, app, th, seen)
	if !strings.Contains(other.Detail, "billing") {
		t.Fatalf("second push card %+v", other)
	}
	_ = resolve(app, other.Id, "allow", "once", nil)
	waitFinished(t, app, th.Id, 1)

	if tc := toolsBy(app, th.Id, "Bash"); len(tc) != 3 || !strings.HasPrefix(tc[1].Output, "0\n") || !strings.Contains(tc[1].Output, "pushed") {
		t.Fatalf("push output %+v", tc)
	} else if !strings.Contains(tc[2].Output, "exit=128") {
		t.Fatalf("push outside the task: %q", tc[2].Output)
	}
	if got := strings.TrimSpace(gitOut(t, filepath.Join(gh.root, "acme", "web.git"), "log", "-1", "--format=%s", "fix-total")); got != "Fix the total" {
		t.Fatalf("remote branch has %q", got)
	}
	gh.mu.Lock()
	asks, pulls, pushes, refused := slices.Clone(gh.tokenAsks), slices.Clone(gh.pulls), slices.Clone(gh.pushes), slices.Clone(gh.refused)
	gh.mu.Unlock()
	for _, a := range asks {
		if !slices.Equal(a, []string{"acme/web"}) {
			t.Fatalf("a token reached past the task's repository: %v", asks)
		}
	}
	if len(pushes) != 1 || !strings.HasPrefix(pushes[0], "acme/web ghs_") || !slices.Contains(refused, "acme/billing") {
		t.Fatalf("pushes %v refused %v", pushes, refused)
	}
	if len(pulls) != 1 || pulls[0]["head"] != "fix-total" || pulls[0]["base"] != "main" || pulls[0]["title"] != "Fix the total" || pulls[0]["repo"] != "acme/web" {
		t.Fatalf("pull requests %v", pulls)
	}
	// The agent got the link back, and the thread shows the pull request as an output.
	res := calls(box.Calls(), "mcp")
	var opened map[string]any
	for _, c := range res {
		if c["tool"] == "open_pull_request" {
			_ = json.Unmarshal([]byte(c["result"].(string)), &opened)
		}
	}
	if opened["ok"] != true || !strings.HasSuffix(fmt.Sprint(opened["url"]), "/acme/web/pull/1") {
		t.Fatalf("tool result %v", opened)
	}
	var out *pb.Output
	for _, ev := range app.Events("thread:" + th.Id) {
		if o := ev.GetOutputAdded(); o != nil && o.Output.Kind == "pr" {
			out = o.Output
		}
	}
	if out == nil || out.Name != "#1 Fix the total" || out.Url != fmt.Sprint(opened["url"]) {
		t.Fatalf("output %+v", out)
	}
}

func toolsBy(app *stack.App, thread, native string) []*pb.ToolCall {
	byID := map[string]*pb.ToolCall{}
	var order []string
	for _, ev := range app.Events("thread:" + thread) {
		if tc := ev.GetToolCall(); tc != nil && tc.Tool.GetNative() == native {
			if _, ok := byID[ev.Id]; !ok {
				order = append(order, ev.Id)
			}
			byID[ev.Id] = tc
		}
	}
	out := make([]*pb.ToolCall, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out
}

// pendingCard waits for the thread's next Inbox card that is not in seen.
func pendingCard(t *testing.T, app *stack.App, th *pb.Thread, seen map[string]bool) *pb.Approval {
	t.Helper()
	var card *pb.Approval
	stack.Eventually(t, 60*time.Second, "next card for "+th.Title, func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Thread == th.Id && !seen[a.Id] {
				card = a
				seen[a.Id] = true
				return true
			}
		}
		return false
	})
	return card
}

// Without a GitHub App the broker still opens pull requests with the workspace's own GitHub connection, and that
// token never reaches the computer: git gets no credential at all.
func TestPullRequestWithTheWorkspaceToken(t *testing.T) {
	gh := newFakeGitHub(t, "acme", "web")
	gh.tokens["gho_workspace0001"] = []string{"acme/web"}
	worker := `{"rules":[
 {"match":["start: fix"],"steps":[
   {"tool":"Bash","input":{"command":"git ls-remote origin 2>&1 >/dev/null; echo exit=$?","description":"Read the remote"}},
   {"mcp":"open_pull_request","args":{"title":"Fix the total","head":"fix-total","base":"main"}},
   {"text":"opened"}]}
]}`
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_GITHUB_API_URL=" + gh.srv.URL, "BROKER_GITHUB_WEB_URL=" + gh.web()}})
	_, app := b.Owner()
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: "gho_workspace0001"}})
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(coordRepo)
	checkout := filepath.Join(t.TempDir(), "web")
	gitRun(t, "", "clone", "-q", filepath.Join(gh.root, "acme", "web.git"), checkout)
	gitRun(t, checkout, "remote", "set-url", "origin", gh.web()+"/acme/web.git")
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: worker, Repos: map[string]string{"acme/web": checkout}})

	th := startThread(t, app, pr.Id, "start: fix")
	card := pendingCard(t, app, th, map[string]bool{})
	if card.Detail != "Open a pull request on acme/web: fix-total into main" {
		t.Fatalf("card %+v", card)
	}
	_ = resolve(app, card.Id, "allow", "once", nil)
	waitFinished(t, app, th.Id, 1)
	if tc := toolsBy(app, th.Id, "Bash"); len(tc) != 1 || !strings.Contains(tc[0].Output, "exit=128") {
		t.Fatalf("git got a credential: %+v", tc)
	}
	gh.mu.Lock()
	defer gh.mu.Unlock()
	if len(gh.pulls) != 1 || gh.pulls[0]["head"] != "fix-total" || len(gh.tokenAsks) != 0 {
		t.Fatalf("pulls %v token asks %v", gh.pulls, gh.tokenAsks)
	}
}
