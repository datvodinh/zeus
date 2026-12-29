package workspaces

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/githubapp"
	"example.com/app/shared/db/gen/store"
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

// GitHubSignIn turns on Continue with GitHub: it makes the App that signs people in and links the GitHub account
// that made it to the first workspace's owner, when that owner has none. With login only that account may make it.
//
//nolint:gocritic // hugeParam: a command, called once
func GitHubSignIn(ctx context.Context, cfg server.Config, login, name string, out, msg io.Writer) error {
	cfg.Migrate = false
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	home, err := homeWorkspace(ctx, q)
	if err != nil {
		return err
	}
	id, err := q.WorkspaceOwner(ctx, home)
	if err != nil || id == "" {
		return errors.New("this broker has no owner yet: claim it with the setup link (mise run setup-link)")
	}
	made, err := githubapp.RunSignIn(ctx, githubapp.Config{
		DataDir: cfg.DataDir, PublicURL: cfg.PublicURL, WebURL: cfg.GitHubWebURL, APIURL: cfg.GitHubAPIURL,
		Configured: cfg.GitHubClientID != "",
	}, login, name, out, msg)
	if err != nil {
		return err
	}
	owner, err := q.GetUser(ctx, id)
	if err != nil {
		return err
	}
	if owner.GithubID.Valid {
		_, _ = fmt.Fprintf(msg, "The owner signs in with the GitHub account %s, as before.\n", owner.GithubLogin)
		return nil
	}
	if err := q.LinkGitHub(ctx, store.LinkGitHubParams{
		ID: id, GithubID: pgtype.Text{String: strconv.FormatInt(made.ID, 10), Valid: true}, GithubLogin: made.Login,
	}); err != nil {
		return fmt.Errorf("the App is made, but the GitHub account %s could not be linked to the owner: %w", made.Login, err)
	}
	_, _ = fmt.Fprintf(msg, "✓ The owner now signs in with the GitHub account %s\n", made.Login)
	return nil
}
