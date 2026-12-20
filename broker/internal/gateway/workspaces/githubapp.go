package workspaces

import (
	"encoding/base64"
	"errors"
	"net/http"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/githubapp"
)

// loadApp is the broker's GitHub App from its settings: the key file, or the key kept in OpenBao as base64. Nil when
// it has none.
func loadApp(cfg *server.Config) (*github.App, error) {
	if cfg.GitHubAppKeyFile == "" && cfg.GitHubAppKeyB64 != "" && cfg.GitHubAppID != "" {
		pem, err := base64.StdEncoding.DecodeString(cfg.GitHubAppKeyB64)
		if err != nil {
			return nil, errors.New("BROKER_GITHUB_APP_KEY_B64 is not base64")
		}
		return github.FromPEM(cfg.GitHubAppID, pem, cfg.GitHubAPIURL, cfg.GitHubWebURL)
	}
	return github.Load(cfg.GitHubAppID, cfg.GitHubAppKeyFile, cfg.GitHubAPIURL, cfg.GitHubWebURL)
}

// githubApp is the GitHub App setup: the operator's command and link, and the owner's calls from the app, who may
// make the App only if they own the broker (the first workspace) and confirmed with their passkey a moment ago.
func (h *Host) githubApp() *githubapp.Service {
	cfg := githubapp.Config{
		DataDir: h.cfg.DataDir, PublicURL: h.cfg.PublicURL, WebURL: h.cfg.GitHubWebURL, APIURL: h.cfg.GitHubAPIURL,
		Configured: h.gh != nil,
		Who: func(r *http.Request) (owner, stepped bool) {
			id, ok := auth.FromContext(r.Context())
			if !ok || id.UserID == "" || id.UserID != h.owner(r.Context(), h.home) {
				return false, false
			}
			return true, h.auth.SteppedUp(r.Context(), id)
		},
	}
	if h.gh != nil {
		cfg.Info = h.gh.Info
	}
	if k := h.cfg.VaultKeys; k.Addr != "" {
		settings := k.Settings()
		cfg.CanKeep = settings.CanPatch
		cfg.Keep = settings.Patch
		cfg.Restart = func(env []string) {
			if h.Restart != nil {
				h.Restart(env)
			}
		}
	}
	return githubapp.New(cfg)
}
