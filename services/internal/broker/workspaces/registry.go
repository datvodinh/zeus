package workspaces

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"example.com/app/services/internal/broker"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/db/gen/store"
)

// homeSchema is the schema of the first workspace, which is also where the broker keeps who signs in and which
// workspace is theirs.
const homeSchema = "public"

// schemaName is what a workspace's schema may be called: it goes into statements as it is.
var schemaName = regexp.MustCompile(`^ws_[a-z0-9]{1,40}$`)

// openWorkspaces opens the broker's own schema: the list of workspaces and the sign-in rows.
//
//nolint:gocritic // hugeParam: called once at start
func openWorkspaces(ctx context.Context, cfg broker.Config) (*pgxpool.Pool, *store.Queries, error) {
	if cfg.Migrate {
		if err := broker.Migrate(cfg.DatabaseURL); err != nil {
			return nil, nil, fmt.Errorf("migrate: %w", err)
		}
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	return pool, store.New(pool), nil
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
func workspaceConfig(ctx context.Context, h *Host, ws store.Workspace) (broker.Config, error) {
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
func Add(ctx context.Context, cfg broker.Config, name string) (link string, err error) {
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
