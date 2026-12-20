package workspaces

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/broker/internal/server"
	"example.com/app/broker/pkg/lease"
	"example.com/app/project/blob"
	"example.com/app/shared/db/gen/store"
)

// A broker holds this lock on each workspace it serves, and removal takes it before it drops anything, so nothing a
// running broker still uses is dropped under it.
const (
	tryLockSQL = `SELECT pg_try_advisory_lock(hashtext('workspace'), hashtext($1))`
	unlockSQL  = `SELECT pg_advisory_unlock(hashtext('workspace'), hashtext($1))`
)

var (
	errNeedYes  = errors.New("removing a workspace deletes everything in it for good: add -yes to remove it")
	workspaceID = regexp.MustCompile(`^w_[a-z0-9]{1,40}$`)
)

// Removal is what removing a workspace did, and what it left for the operator.
type Removal struct {
	ID   string
	Name string
	Done []string
	Left []string
}

func (r *Removal) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "workspace %s %q:\n", r.ID, r.Name)
	for _, d := range r.Done {
		fmt.Fprintf(&b, "  done: %s\n", d)
	}
	for _, l := range r.Left {
		fmt.Fprintf(&b, "  left: %s\n", l)
	}
	return b.String()
}

// removable is the workspace id names, if it may be removed: not the first, and with the schema and data folder
// Add gives a workspace, so nothing outside it is dropped.
func removable(id string, all []store.Workspace, first string) (store.Workspace, error) {
	if id == "" {
		return store.Workspace{}, errors.New("name the workspace: broker workspace remove <id> -yes")
	}
	for _, ws := range all {
		if ws.ID != id {
			continue
		}
		if ws.ID == first || ws.SchemaName == homeSchema {
			return ws, fmt.Errorf("workspace %s is the broker's first: it cannot be removed", id)
		}
		if !workspaceID.MatchString(ws.ID) || ws.SchemaName != "ws_"+strings.TrimPrefix(ws.ID, "w_") || !schemaName.MatchString(ws.SchemaName) || ws.Dir != filepath.Join("workspaces", ws.ID) {
			return ws, fmt.Errorf("workspace %s has a schema (%q) or folder (%q) that is not its own: nothing removed", id, ws.SchemaName, ws.Dir)
		}
		return ws, nil
	}
	return store.Workspace{}, fmt.Errorf("no workspace %s", id)
}

// Remove removes a workspace beside the first for good (`broker workspace remove <id> -yes`), in steps that can
// be run again: its row goes last, so a removal that stopped part way is finished by the same command.
//
//nolint:gocritic // hugeParam: a command, called once
func Remove(ctx context.Context, cfg server.Config, id string, yes bool, wait time.Duration, logger *slog.Logger) (*Removal, error) {
	r := &Removal{ID: id}
	if !yes {
		return r, errNeedYes
	}
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		return r, err
	}
	defer pool.Close()
	first, err := firstWorkspace(ctx, q)
	if err != nil {
		return r, err
	}
	all, err := q.ListWorkspaces(ctx)
	if err != nil {
		return r, err
	}
	ws, err := removable(id, all, first)
	if err != nil {
		return r, err
	}
	r.Name = ws.Name
	step := func(what string, f func() error) error {
		if err := f(); err != nil {
			return fmt.Errorf("removing workspace %s stopped at %q: %w; what was done stays done, run the command again to finish", id, what, err)
		}
		r.Done = append(r.Done, what)
		logger.Info("workspace removal", "workspace", id, "done", what)
		return nil
	}
	if err := step("its people can no longer sign in", func() error { return stopSignIns(ctx, pool, id) }); err != nil {
		return r, err
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return r, err
	}
	defer conn.Release()
	if err := step("the broker closed it and its computers' connections", func() error { return waitClosed(ctx, conn, id, wait) }); err != nil {
		return r, err
	}
	defer func() { _, _ = conn.Exec(context.WithoutCancel(ctx), unlockSQL, id) }()
	if cfg.VaultKeys.Addr != "" {
		if err := step("its connection values and GitHub token in OpenBao are deleted", func() error {
			return dropValues(ctx, pool, &cfg, ws)
		}); err != nil {
			return r, err
		}
	}
	if err := step("its schema "+ws.SchemaName+" is dropped", func() error {
		_, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS `+ws.SchemaName+` CASCADE`)
		return err
	}); err != nil {
		return r, err
	}
	if cfg.Blobs.Use() {
		c := cfg.Blobs
		c.Prefix = id + "/"
		if err := step("its blobs and backups in the bucket are deleted", func() error {
			_, err := blob.DropS3(ctx, c)
			return err
		}); err != nil {
			return r, err
		}
	}
	if err := step("its data folder is deleted (blobs, backups, CA, keys)", func() error {
		return os.RemoveAll(filepath.Join(cfg.DataDir, ws.Dir))
	}); err != nil {
		return r, err
	}
	if err := step("its row is deleted", func() error {
		_, err := pool.Exec(ctx, `DELETE FROM workspaces WHERE id = $1`, id)
		return err
	}); err != nil {
		return r, err
	}
	r.Left = left(&cfg, id)
	return r, nil
}

// dropValues deletes from OpenBao the values of every credential the workspace's schema names. The schema is dropped
// after it, so a removal that stopped here finds the names again; with the schema gone there is nothing to find.
func dropValues(ctx context.Context, pool *pgxpool.Pool, cfg *server.Config, ws store.Workspace) error {
	var there bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, ws.SchemaName+".credentials").Scan(&there); err != nil {
		return err
	}
	var creds []lease.Stored
	if there {
		rows, err := pool.Query(ctx, `SELECT kind, name FROM `+ws.SchemaName+`.credentials`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var c lease.Stored
			if err := rows.Scan(&c.Kind, &c.Name); err != nil {
				rows.Close()
				return err
			}
			creds = append(creds, c)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return cfg.VaultKeys.Drop(ctx, ws.ID, creds)
}

// stopSignIns deletes the workspace's people (their sessions, passkeys and devices go with them) and its setup link.
// A workspace with neither is one being removed: no broker opens it again.
func stopSignIns(ctx context.Context, pool *pgxpool.Pool, id string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE workspace_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE workspaces SET setup_hash = NULL WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// waitClosed takes the workspace's lock on conn, which a running broker lets go once it closed the workspace.
func waitClosed(ctx context.Context, conn *pgxpool.Conn, id string, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		var ok bool
		if err := conn.QueryRow(ctx, tryLockSQL, id).Scan(&ok); err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("a running broker still serves it after %s", wait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// left is what removal cannot delete: the broker's OpenBao token may seal and sign but never delete a Transit key.
// A value it kept under a name no credential holds any more stays too, since the token may not list them.
func left(cfg *server.Config, id string) []string {
	if cfg.VaultKeys.Addr == "" {
		return nil
	}
	return []string{
		fmt.Sprintf("OpenBao keys broker-%s and ca-%s in %s/: they seal nothing that is left; delete them with a token that may (bao write %s/keys/<key>/config deletion_allowed=true, then bao delete %s/keys/<key>)", id, id, cfg.VaultKeys.Mount, cfg.VaultKeys.Mount, cfg.VaultKeys.Mount),
	}
}
