package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Repo reads and changes one repository with a token: an installation token, or the workspace's own GitHub token.
type Repo struct {
	app  *App
	name string
	auth string
}

// On is the repository (owner/name) on a GitHub API; an empty api is github.com's.
func On(api, repo, token string) *Repo {
	api = strings.TrimRight(api, "/")
	if api == "" {
		api = "https://api.github.com"
	}
	// A page of a pull request's files carries their patches.
	return &Repo{app: &App{API: api, hc: &http.Client{Timeout: 30 * time.Second}, maxBody: 32 << 20}, name: repo, auth: "token " + token}
}

func (r *Repo) get(ctx context.Context, out any, format string, args ...any) error {
	return r.app.do(ctx, http.MethodGet, "/repos/"+r.name+fmt.Sprintf(format, args...), r.auth, nil, out)
}

// NewPull is a pull request to open. An empty Base means the repository's default branch.
type NewPull struct {
	Head, Base, Title, Body string
	Draft                   bool
}

// Opened is an open pull request.
type Opened struct {
	Number int    `json:"number"`
	URL    string `json:"html_url"`
}

// Open opens a pull request.
func (r *Repo) Open(ctx context.Context, p NewPull) (Opened, error) {
	if p.Base == "" {
		var repo struct {
			DefaultBranch string `json:"default_branch"`
		}
		if err := r.get(ctx, &repo, ""); err != nil {
			return Opened{}, err
		}
		p.Base = repo.DefaultBranch
	}
	var out Opened
	err := r.app.do(ctx, http.MethodPost, "/repos/"+r.name+"/pulls", r.auth,
		map[string]any{"title": p.Title, "body": p.Body, "head": p.Head, "base": p.Base, "draft": p.Draft}, &out)
	return out, err
}
