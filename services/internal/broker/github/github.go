// Package github is the broker's GitHub App client: installation tokens scoped to a task's repositories, and pull
// requests the broker opens on an agent's behalf. Tokens last an hour; the app's private key never leaves the broker.
package github

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// App is one GitHub App.
type App struct {
	ID  string
	key *rsa.PrivateKey
	// API is the REST base (https://api.github.com); Web is where git remotes live (https://github.com).
	API, Web string
	hc       *http.Client

	mu     sync.Mutex
	inst   map[string]int64
	tokens map[string]Token
}

// Token is an installation token for some repositories.
type Token struct {
	Value   string
	Expires time.Time
}

// Load reads the app's private key. It returns nil when no app is configured.
func Load(id, keyFile, api, web string) (*App, error) {
	if id == "" || keyFile == "" {
		return nil, nil
	}
	pem, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, err
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		return nil, fmt.Errorf("github app key: %w", err)
	}
	if api == "" {
		api = "https://api.github.com"
	}
	if web == "" {
		web = "https://github.com"
	}
	return &App{
		ID: id, key: key, API: strings.TrimRight(api, "/"), Web: strings.TrimRight(web, "/"),
		hc: &http.Client{Timeout: 30 * time.Second}, inst: map[string]int64{}, tokens: map[string]Token{},
	}, nil
}

// Host is the git host remotes use (github.com, or host:port for a test forge).
func (a *App) Host() string {
	u, err := url.Parse(a.Web)
	if err != nil {
		return ""
	}
	return u.Host
}

func (a *App) appJWT() (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iat": now.Add(-time.Minute).Unix(), "exp": now.Add(9 * time.Minute).Unix(), "iss": a.ID,
	}).SignedString(a.key)
}

func (a *App) do(ctx context.Context, method, path, auth string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.API+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", auth)
	req.Header.Set("X-Github-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Message == "" {
			e.Message = res.Status
		}
		return &Error{Status: res.StatusCode, Message: e.Message}
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

// Error is a GitHub API refusal.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("GitHub: %s (%d)", e.Message, e.Status) }

// installation finds the app's installation that covers owner/name.
func (a *App) installation(ctx context.Context, repo string) (int64, error) {
	owner, _, _ := strings.Cut(repo, "/")
	a.mu.Lock()
	id, ok := a.inst[owner]
	a.mu.Unlock()
	if ok {
		return id, nil
	}
	j, err := a.appJWT()
	if err != nil {
		return 0, err
	}
	var in struct {
		ID int64 `json:"id"`
	}
	if err := a.do(ctx, http.MethodGet, "/repos/"+repo+"/installation", "Bearer "+j, nil, &in); err != nil {
		var ge *Error
		if errors.As(err, &ge) && ge.Status == http.StatusNotFound {
			return 0, fmt.Errorf("the GitHub App is not installed on %s", repo)
		}
		return 0, err
	}
	a.mu.Lock()
	a.inst[owner] = in.ID
	a.mu.Unlock()
	return in.ID, nil
}

// TokenFor is an installation token limited to repos (all under one owner) with contents and pull request write.
// Tokens are reused until five minutes before they expire.
func (a *App) TokenFor(ctx context.Context, repos []string) (Token, error) {
	if len(repos) == 0 {
		return Token{}, errors.New("no repositories")
	}
	repos = slices.Clone(repos)
	slices.Sort(repos)
	key := strings.Join(repos, ",")
	a.mu.Lock()
	t, ok := a.tokens[key]
	a.mu.Unlock()
	if ok && time.Until(t.Expires) > 5*time.Minute {
		return t, nil
	}
	owner, _, _ := strings.Cut(repos[0], "/")
	names := make([]string, 0, len(repos))
	for _, r := range repos {
		o, n, _ := strings.Cut(r, "/")
		if o != owner {
			return Token{}, errors.New("repositories span owners")
		}
		names = append(names, n)
	}
	id, err := a.installation(ctx, repos[0])
	if err != nil {
		return Token{}, err
	}
	j, err := a.appJWT()
	if err != nil {
		return Token{}, err
	}
	var out struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	body := map[string]any{"repositories": names, "permissions": map[string]string{"contents": "write", "pull_requests": "write"}}
	if err := a.do(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", id), "Bearer "+j, body, &out); err != nil {
		return Token{}, err
	}
	t = Token{Value: out.Token, Expires: out.ExpiresAt}
	a.mu.Lock()
	a.tokens[key] = t
	a.mu.Unlock()
	return t, nil
}

// PullRequest is what the broker opens.
type PullRequest struct {
	Repo, Head, Base, Title, Body string
	Draft                         bool
}

// Opened is an open pull request.
type Opened struct {
	Number int    `json:"number"`
	URL    string `json:"html_url"`
}

// OpenPullRequest opens pr with token (an installation token, or the workspace's own GitHub token as a fallback).
// An empty Base means the repository's default branch.
func OpenPullRequest(ctx context.Context, api, token string, pr PullRequest) (Opened, error) {
	a := &App{API: strings.TrimRight(api, "/"), hc: &http.Client{Timeout: 30 * time.Second}}
	if a.API == "" {
		a.API = "https://api.github.com"
	}
	auth := "token " + token
	if pr.Base == "" {
		var repo struct {
			DefaultBranch string `json:"default_branch"`
		}
		if err := a.do(ctx, http.MethodGet, "/repos/"+pr.Repo, auth, nil, &repo); err != nil {
			return Opened{}, err
		}
		pr.Base = repo.DefaultBranch
	}
	var out Opened
	err := a.do(ctx, http.MethodPost, "/repos/"+pr.Repo+"/pulls", auth,
		map[string]any{"title": pr.Title, "body": pr.Body, "head": pr.Head, "base": pr.Base, "draft": pr.Draft}, &out)
	return out, err
}
