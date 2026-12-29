package githubapp

import (
	"encoding/json"
	"net/url"
	"strings"
)

// Paths of the broker's two routes: the link the operator opens, and where GitHub sends the browser back.
const (
	NewPath      = "/v1/github/app/new"
	CallbackPath = "/v1/github/app/callback"
	// signedInPath is where GitHub sends a person back who signs in (the auth package's route).
	signedInPath = "/v1/auth/github/callback"
)

// The broker's settings the App lives in once it is made: its id, and its private key as base64 of the PEM.
const (
	EnvID  = "BROKER_GITHUB_APP_ID"
	EnvKey = "BROKER_GITHUB_APP_KEY_B64"
)

// Permissions are what the broker asks of its App, and no more. Administration is how an App makes a repository
// (POST /orgs/{org}/repos): GitHub's installation tokens have no narrower permission to ask for.
var Permissions = map[string]string{
	"contents":       "write",
	"pull_requests":  "write",
	"administration": "write",
	"checks":         "read",
	"statuses":       "read",
	"metadata":       "read",
}

// manifest is the App GitHub is asked to make: private, with no webhook, sending the browser back to the broker.
func manifest(publicURL, name string) ([]byte, error) {
	base := strings.TrimRight(publicURL, "/")
	return json.Marshal(map[string]any{
		"name":                name,
		"url":                 base,
		"redirect_url":        base + CallbackPath,
		"setup_url":           base + "/",
		"public":              false,
		"hook_attributes":     map[string]any{"url": base, "active": false},
		"default_permissions": Permissions,
		"default_events":      []string{},
	})
}

// signInManifest is the App that only signs people in: private, with no permission and no webhook.
func signInManifest(publicURL, name string) ([]byte, error) {
	base := strings.TrimRight(publicURL, "/")
	return json.Marshal(map[string]any{
		"name":                name,
		"url":                 base,
		"redirect_url":        base + CallbackPath,
		"callback_urls":       []string{base + signedInPath},
		"public":              false,
		"hook_attributes":     map[string]any{"url": base, "active": false},
		"default_permissions": map[string]string{},
		"default_events":      []string{},
	})
}

// action is GitHub's page that makes the App: in an organization, or in the account of whoever is signed in.
func action(webURL, org, state string) string {
	web := strings.TrimRight(webURL, "/")
	if web == "" {
		web = "https://github.com"
	}
	path := "/settings/apps/new"
	if org != "" {
		path = "/organizations/" + url.PathEscape(org) + "/settings/apps/new"
	}
	return web + path + "?" + url.Values{"state": {state}}.Encode()
}

// InstallLink is where the App is installed on repositories.
func InstallLink(webURL, slug string) string {
	web := strings.TrimRight(webURL, "/")
	if web == "" {
		web = "https://github.com"
	}
	return web + "/apps/" + url.PathEscape(slug) + "/installations/new"
}
