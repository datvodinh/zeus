// Package codehost is a stand-in GitHub for the end-to-end tests.
package codehost

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Host is a GitHub with one App: installation lookups and tokens (JWT checked against the app's key), a
// repository read, pull requests, and real git smart HTTP (git http-backend) that accepts only tokens scoped to the
// pushed repository.
type Host struct {
	t       testing.TB
	Srv     *httptest.Server
	key     *rsa.PrivateKey
	keyFile string
	appID   string
	Root    string

	Mu     sync.Mutex
	n      int
	Tokens map[string][]string
	// ReadOnly are the tokens that read their repositories and cannot push.
	ReadOnly map[string]bool
	// NoPush are the repositories (owner/name) every token only reads, as when the App has read access alone.
	NoPush map[string]bool
	// Git makes pull requests follow the branches in the bare repositories: a pull request's head is its branch's
	// commit, and a merge merges, refused (405) on a conflict. Without it they are what Put says.
	Git bool
	// Away answers every request 503, as a git host that cannot be reached.
	Away atomic.Bool
	// Branches are the branches made through the API, "owner/name branch".
	Branches []string
	// Owner is the organization the App is installed on; Made are the repositories the App made there.
	Owner     string
	Made      []string
	TokenAsks [][]string
	Opened    []map[string]any
	Pushes    []string
	Refused   []string
	// Denied are the repositories a push to was refused because its token only reads.
	Denied []string
	API    *Pulls
	// Apps is the App manifest flow: the App it makes is this one.
	Apps *AppFlow
}

func Start(t testing.TB, owner string, repos ...string) *Host {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &Host{t: t, key: key, appID: "4242", Owner: owner, Root: t.TempDir(), Tokens: map[string][]string{}, ReadOnly: map[string]bool{}, NoPush: map[string]bool{}}
	g.keyFile = filepath.Join(t.TempDir(), "app.pem")
	_ = os.WriteFile(g.keyFile, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}), 0o600)
	for _, r := range repos {
		g.NewRepo(r)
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
		if in.Permissions["contents"] == "write" && g.readsOnly(owner, in.Repositories) {
			http.Error(w, `{"message":"The permissions requested are not granted to this installation."}`, http.StatusUnprocessableEntity)
			return
		}
		if asksChecks(in.Permissions) && g.checksRefused() {
			http.Error(w, `{"message":"The permissions requested are not granted to this installation."}`, http.StatusUnprocessableEntity)
			return
		}
		g.Mu.Lock()
		g.n++
		tok := fmt.Sprintf("ghs_fake%04d", g.n)
		var scope []string
		for _, n := range in.Repositories {
			scope = append(scope, owner+"/"+n)
		}
		if len(in.Repositories) == 0 {
			// No repositories named: the token reaches every repository of the installation.
			scope = []string{owner + "/*"}
		}
		g.Tokens[tok] = scope
		g.ReadOnly[tok] = in.Permissions["contents"] == "read"
		g.TokenAsks = append(g.TokenAsks, scope)
		g.Mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"token": tok, "expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)})
	})
	mux.HandleFunc("GET /repos/{o}/{r}", func(w http.ResponseWriter, r *http.Request) {
		repo := r.PathValue("o") + "/" + r.PathValue("r")
		if _, err := os.Stat(filepath.Join(g.Root, r.PathValue("o"), r.PathValue("r")+".git")); err != nil || !g.tokenFor(r, repo) {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "token ")
		g.Mu.Lock()
		push := !g.ReadOnly[token] && !g.NoPush[repo]
		g.Mu.Unlock()
		// As GitHub does, `permissions` is a person's: an installation token reads the repository without it.
		perms := fmt.Sprintf(`,"permissions":{"push":%t}`, push)
		if strings.HasPrefix(token, "ghs_") {
			perms = ""
		}
		_, _ = fmt.Fprint(w, repoAllows(g.API, perms))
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
		g.Mu.Lock()
		g.Opened = append(g.Opened, in)
		n := len(g.Opened)
		g.Mu.Unlock()
		title, _ := in["title"].(string)
		head, _ := in["head"].(string)
		base, _ := in["base"].(string)
		draft, _ := in["draft"].(bool)
		sha := fmt.Sprintf("sha%d", n)
		if g.Git {
			if branch := g.branchSHA(repo, head); branch != "" {
				sha = branch
			}
		}
		g.API.Put(fmt.Sprintf("%s#%d", repo, n), Pull{Title: title, Head: head, Base: base, Draft: draft, SHA: sha})
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"number": n, "html_url": fmt.Sprintf("%s/%s/pull/%d", g.Srv.URL, repo, n)})
	})
	addRepos(g, mux, owner)
	addGit(g, mux)
	g.API = addPulls(g, mux)
	g.Apps = addAppFlow(g, mux)
	backend := filepath.Join(strings.TrimSpace(gitOut(t, "", "--exec-path")), "git-http-backend")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		i := strings.Index(r.URL.Path, ".git/")
		if i < 0 {
			http.NotFound(w, r)
			return
		}
		repo := strings.Trim(r.URL.Path[:i], "/")
		_, pass, _ := r.BasicAuth()
		push := strings.HasSuffix(r.URL.Path, "/git-receive-pack") || r.URL.Query().Get("service") == "git-receive-pack"
		g.Mu.Lock()
		ok := reaches(g.Tokens[pass], repo)
		denied := ok && push && (g.ReadOnly[pass] || g.NoPush[repo])
		switch {
		case !ok:
			g.Refused = append(g.Refused, repo)
		case denied:
			g.Denied = append(g.Denied, repo)
		case strings.HasSuffix(r.URL.Path, "/git-receive-pack"):
			g.Pushes = append(g.Pushes, repo+" "+pass)
		}
		g.Mu.Unlock()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="GitHub"`)
			http.Error(w, "Invalid username or token.", http.StatusUnauthorized)
			return
		}
		if denied {
			http.Error(w, "Permission to "+repo+".git denied to x-access-token.", http.StatusForbidden)
			return
		}
		// net/http/cgi takes no chunked body, which git sends for a large push.
		if r.ContentLength < 0 {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			r.Body, r.ContentLength, r.TransferEncoding = io.NopCloser(bytes.NewReader(body)), int64(len(body)), nil
		}
		h := &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + g.Root, "GIT_HTTP_EXPORT_ALL=1", "REMOTE_USER=x-access-token"}}
		h.ServeHTTP(w, r)
	})
	addData(g, mux)
	g.Srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if g.Away.Load() {
			http.Error(w, `{"message":"Service Unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(g.Srv.Close)
	return g
}

// readsOnly is whether one of these repositories (names under owner) is one the App may only read.
func (g *Host) readsOnly(owner string, names []string) bool {
	g.Mu.Lock()
	defer g.Mu.Unlock()
	for _, n := range names {
		if g.NoPush[owner+"/"+n] {
			return true
		}
	}
	return false
}

func (g *Host) checksRefused() bool {
	g.API.Mu.Lock()
	defer g.API.Mu.Unlock()
	return g.API.NoChecks
}

func (g *Host) appAuth(r *http.Request) bool {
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

func (g *Host) tokenFor(r *http.Request, repo string) bool {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "token ")
	if !ok {
		return false
	}
	g.Mu.Lock()
	defer g.Mu.Unlock()
	return reaches(g.Tokens[tok], repo)
}

// reaches is whether a token's scope covers repo: by name, or owner/* for every repository of the installation.
func reaches(scope []string, repo string) bool {
	owner, _, _ := strings.Cut(repo, "/")
	return slices.Contains(scope, repo) || slices.Contains(scope, owner+"/*")
}

// web is where git remotes point: a name, so git inside an agent's network namespace goes through the egress proxy.
func (g *Host) Web() string { return strings.Replace(g.Srv.URL, "127.0.0.1", "localhost", 1) }

func (g *Host) Env() []string {
	return []string{
		"BROKER_GITHUB_APP_ID=" + g.appID, "BROKER_GITHUB_APP_KEY_FILE=" + g.keyFile,
		"BROKER_GITHUB_API_URL=" + g.Srv.URL, "BROKER_GITHUB_WEB_URL=" + g.Web(),
	}
}

// Checkout is a fresh clone of a repository, as a machine has it: its remote is this code host.
func (g *Host) Checkout(repo string) string {
	dir := filepath.Join(g.t.TempDir(), "checkout")
	gitRun(g.t, "", "clone", "-q", filepath.Join(g.Root, filepath.FromSlash(repo)+".git"), dir)
	gitRun(g.t, dir, "remote", "set-url", "origin", g.Web()+"/"+repo+".git")
	return dir
}
