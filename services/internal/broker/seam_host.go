package broker

import (
	"context"
	"time"

	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/seam"
)

// forgeGitHub is the forge's way to GitHub: the GitHub App when one is set up, and the API pull requests open on.
type forgeGitHub struct {
	app *github.App
	api string
}

func (g forgeGitHub) App() (web, host string, ok bool) {
	if g.app == nil {
		return "", "", false
	}
	return g.app.Web, g.app.Host(), true
}

func (g forgeGitHub) AppToken(ctx context.Context, repos []string) (string, time.Time, error) {
	t, err := g.app.TokenFor(ctx, repos)
	return t.Value, t.Expires, err
}

func (g forgeGitHub) OpenPullRequest(ctx context.Context, token string, pr seam.PullRequest) (seam.Opened, error) {
	return github.OpenPullRequest(ctx, g.api, token, pr)
}
