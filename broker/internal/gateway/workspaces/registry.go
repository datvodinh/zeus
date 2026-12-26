package workspaces

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/lease"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/patient"
)

// homeSchema is the schema of the first workspace, which is also where the broker keeps who signs in and which
// workspace is theirs.
const homeSchema = "public"

// schemaName is what a workspace's schema may be called: it goes into statements as it is.
var schemaName = regexp.MustCompile(`^ws_[a-z0-9]{1,40}$`)

// openWorkspaces opens the broker's own schema: the list of workspaces and the sign-in rows.
//
//nolint:gocritic // hugeParam: called once at start
func openWorkspaces(ctx context.Context, cfg server.Config) (*pgxpool.Pool, *store.Queries, error) {
	if cfg.Migrate {
		gone := func() { slog.Info("deleted vault.key: every credential value is in OpenBao now") }
		if err := server.Migrate(cfg.DatabaseURL, lease.MoveStep("", cfg.DataDir, cfg.VaultKeys, gone)); err != nil {
			return nil, nil, fmt.Errorf("migrate: %w", err)
		}
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	return pool, store.New(patient.New(pool)), nil
}

// firstWorkspace is the workspace a broker had before it served several, made on the first start that knows of
// workspaces: it keeps the schema and the data folder the broker had, and everyone who signed in is its.
func firstWorkspace(ctx context.Context, q *store.Queries) (string, error) {
	all, err := q.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	for _, ws := range all {
		if ws.SchemaName == homeSchema {
			return ws.ID, nil
		}
	}
	id := ids.New("w")
	if err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{ID: id, SchemaName: homeSchema, Dir: ""}); err != nil {
		return "", err
	}
	return id, q.AdoptUsers(ctx, id)
}

// workspaceConfig is the broker's configuration as one workspace's Server takes it: its own schema in the
// database, made if it is not there, and its own data folder.
func workspaceConfig(ctx context.Context, h *Host, ws store.Workspace) (server.Config, error) {
	cfg := h.cfg
	cfg.DataDir = filepath.Join(h.cfg.DataDir, ws.Dir)
	if ws.SchemaName == homeSchema {
		return cfg, nil
	}
	if !schemaName.MatchString(ws.SchemaName) {
		return cfg, fmt.Errorf("workspace %s has a schema name that cannot be used", ws.ID)
	}
	if _, err := h.pool.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS `+ws.SchemaName); err != nil {
		return cfg, err
	}
	u, err := url.Parse(h.cfg.DatabaseURL)
	if err != nil {
		return cfg, err
	}
	v := u.Query()
	v.Set("search_path", ws.SchemaName)
	u.RawQuery = v.Encode()
	cfg.DatabaseURL = u.String()
	return cfg, nil
}

// Add makes a workspace nobody signs in to yet and returns the one-time link that claims it. The
// broker's operator runs it (`broker workspace add`); the link is all that is kept of it outside the database.
//
//nolint:gocritic // hugeParam: a command, called once
func Add(ctx context.Context, cfg server.Config, name string) (link string, err error) {
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	if _, err := firstWorkspace(ctx, q); err != nil {
		return "", err
	}
	id, token := ids.New("w"), ids.Token(12)
	if err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: id, Name: strings.TrimSpace(name), SchemaName: "ws_" + strings.TrimPrefix(id, "w_"), Dir: filepath.Join("workspaces", id), SetupHash: setupHash(token),
	}); err != nil {
		return "", err
	}
	return setupLink(cfg.PublicURL, token), nil
}

// List is the broker's workspaces for its operator, one a line: id, name, whether someone signs in to it, when it
// was made. `broker workspace list`, so `workspace remove` has an id to take.
//
//nolint:gocritic // hugeParam: a command, called once
func List(ctx context.Context, cfg server.Config) (string, error) {
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer pool.Close()
	first, err := firstWorkspace(ctx, q)
	if err != nil {
		return "", err
	}
	all, err := q.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, ws := range all {
		state := "claimed"
		switch _, err := q.WorkspaceOwner(ctx, ws.ID); {
		case ws.ID == first:
			state = "the first"
		case err == nil:
		case ws.SetupHash != nil:
			state = "not claimed yet"
		default:
			state = "removal not finished"
		}
		fmt.Fprintf(&b, "%s\t%q\t%s\t%s\n", ws.ID, ws.Name, state, ws.CreatedAt.Time.UTC().Format(time.RFC3339))
	}
	return b.String(), nil
}
