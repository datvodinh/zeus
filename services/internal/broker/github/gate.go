package github

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Gate is the broker's GitHub App as one workspace may use it. The App is the broker's and may be installed on
// repositories of anyone, so a workspace gets its tokens only for a repository the workspace's own GitHub
// connection can push to: the App then gives nothing the workspace's owner could not do themselves. The broker's
// first workspace is its operator's, who set the App up, and uses it as it is.
type Gate struct {
	app *App
	api string
	// open is set for the first workspace.
	open bool
	// own is the workspace's own GitHub token (Connect GitHub), "" when there is none.
	own func(ctx context.Context) string

	mu sync.Mutex
	// proved is until when a repository needs no new proof.
	proved map[string]time.Time
}

// proofFor is how long a repository stays proved: losing access on GitHub takes that long to be seen here.
const proofFor = 10 * time.Minute

// NewGate is the App for one workspace; app is nil when the broker has none.
func NewGate(app *App, api string, open bool, own func(ctx context.Context) string) *Gate {
	return &Gate{app: app, api: api, open: open, own: own, proved: map[string]time.Time{}}
}

// App is the broker's App, nil when there is none.
func (g *Gate) App() *App { return g.app }

// TokenFor is App.TokenFor for repositories this workspace may use the App on.
func (g *Gate) TokenFor(ctx context.Context, repos []string) (Token, error) {
	if err := g.may(ctx, repos); err != nil {
		return Token{}, err
	}
	return g.app.TokenFor(ctx, repos)
}

// ChecksTokenFor is App.ChecksTokenFor for repositories this workspace may use the App on.
func (g *Gate) ChecksTokenFor(ctx context.Context, repos []string) (Token, error) {
	if err := g.may(ctx, repos); err != nil {
		return Token{}, err
	}
	return g.app.ChecksTokenFor(ctx, repos)
}

func (g *Gate) may(ctx context.Context, repos []string) error {
	if g.app == nil {
		return errors.New("no GitHub App")
	}
	if g.open {
		return nil
	}
	for _, repo := range repos {
		g.mu.Lock()
		until := g.proved[repo]
		g.mu.Unlock()
		if time.Now().Before(until) {
			continue
		}
		token := g.own(ctx)
		if token == "" {
			return fmt.Errorf("connect GitHub in Settings with an account that can push to %s", repo)
		}
		if ok, err := On(g.api, repo, token).CanPush(ctx); err != nil || !ok {
			return fmt.Errorf("your GitHub connection cannot push to %s", repo)
		}
		g.mu.Lock()
		g.proved[repo] = time.Now().Add(proofFor)
		g.mu.Unlock()
	}
	return nil
}
