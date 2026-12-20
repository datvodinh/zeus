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

	"example.com/app/shared/seam"
)

// App is one GitHub App.
type App struct {
	ID  string
	key *rsa.PrivateKey
	// API is the REST base (https://api.github.com); Web is where git remotes live (https://github.com).
	API, Web string
	hc       *http.Client
	// maxBody is the largest answer read; 0 is maxAnswer.
	maxBody int64

	mu     sync.Mutex
	inst   map[string]int64
	tokens map[string]Token
}

// maxAnswer is the largest answer read from GitHub, unless a call needs more.
const maxAnswer = 1 << 20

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
	return FromPEM(id, pem, api, web)
}

// FromPEM is the app for a private key already in memory (the broker's settings hold it as base64).
func FromPEM(id string, pem []byte, api, web string) (*App, error) {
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
	limit := a.maxBody
	if limit == 0 {
		limit = maxAnswer
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, limit))
	if res.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Message == "" {
			e.Message = res.Status
		}
		return &seam.GitHubError{Status: res.StatusCode, Message: e.Message}
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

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
		var ge *seam.GitHubError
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
	return a.token(ctx, repos, "write", map[string]string{"contents": "write", "pull_requests": "write"})
}

// ReadTokenFor is an installation token that only reads repos: what a computer gets, whose pushes go through the
// broker's gate (broker/pushgate).
func (a *App) ReadTokenFor(ctx context.Context, repos []string) (Token, error) {
	return a.token(ctx, repos, "read", map[string]string{"contents": "read"})
}

// ChecksTokenFor is an installation token that only reads repos' checks and commit statuses. GitHub refuses it
// (seam.GitHubError 422) while the app has no permission to read checks.
func (a *App) ChecksTokenFor(ctx context.Context, repos []string) (Token, error) {
	return a.token(ctx, repos, "checks", map[string]string{"checks": "read", "statuses": "read"})
}

func (a *App) token(ctx context.Context, repos []string, kind string, permissions map[string]string) (Token, error) {
	if len(repos) == 0 {
		return Token{}, errors.New("no repositories")
	}
	repos = slices.Clone(repos)
	slices.Sort(repos)
	key := kind + " " + strings.Join(repos, ",")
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
	body := map[string]any{"repositories": names, "permissions": permissions}
	if err := a.do(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", id), "Bearer "+j, body, &out); err != nil {
		return Token{}, err
	}
	t = Token{Value: out.Token, Expires: out.ExpiresAt}
	a.mu.Lock()
	a.tokens[key] = t
	a.mu.Unlock()
	return t, nil
}
