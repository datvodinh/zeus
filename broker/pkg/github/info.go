package github

import (
	"context"
	"net/http"
	"net/url"
)

// Info is what the owner needs to finish setting the App up: where it is installed from, and where it is installed.
type Info struct {
	// InstallURL is GitHub's page that installs the App on an account's repositories.
	InstallURL string
	// Installations is how many accounts the App is installed on.
	Installations int
}

// Info asks GitHub for the App's own page and the accounts it is installed on.
func (a *App) Info(ctx context.Context) (Info, error) {
	j, err := a.appJWT()
	if err != nil {
		return Info{}, err
	}
	var app struct {
		Slug string `json:"slug"`
	}
	if err := a.do(ctx, http.MethodGet, "/app", "Bearer "+j, nil, &app); err != nil {
		return Info{}, err
	}
	all, err := a.installations(ctx)
	if err != nil {
		return Info{}, err
	}
	return Info{InstallURL: a.Web + "/apps/" + url.PathEscape(app.Slug) + "/installations/new", Installations: len(all)}, nil
}
