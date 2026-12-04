package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"example.com/app/services/internal/seam"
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

// CanPush is whether the token may push to the repository.
func (r *Repo) CanPush(ctx context.Context) (bool, error) {
	var repo struct {
		Permissions struct {
			Push bool `json:"push"`
		} `json:"permissions"`
	}
	if err := r.get(ctx, &repo, ""); err != nil {
		return false, err
	}
	return repo.Permissions.Push, nil
}

// Open opens a pull request.
func (r *Repo) Open(ctx context.Context, p seam.NewPull) (seam.Opened, error) {
	if p.Base == "" {
		var repo struct {
			DefaultBranch string `json:"default_branch"`
		}
		if err := r.get(ctx, &repo, ""); err != nil {
			return seam.Opened{}, err
		}
		p.Base = repo.DefaultBranch
	}
	var out seam.Opened
	err := r.app.do(ctx, http.MethodPost, "/repos/"+r.name+"/pulls", r.auth,
		map[string]any{"title": p.Title, "body": p.Body, "head": p.Head, "base": p.Base, "draft": p.Draft}, &out)
	return out, err
}
