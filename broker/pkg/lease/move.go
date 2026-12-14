package lease

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/shared/db"
)

// ValuesDropped is the control migration that drops the sealed columns (control/00003_values_in_openbao.sql).
const ValuesDropped = 3

// MoveStep moves a workspace's sealed values into OpenBao just before ValuesDropped. An empty workspace is the one
// whose schema the database URL names, looked up in the workspaces table, its folder under root; gone runs when
// vault.key was deleted.
func MoveStep(workspace, root string, k Keys, gone func()) db.Step {
	return db.Step{Before: ValuesDropped, Run: func(ctx context.Context, conn *sql.DB) error {
		ws, dir := workspace, root
		if ws == "" {
			var sub string
			err := conn.QueryRowContext(ctx, `SELECT id, dir FROM public.workspaces WHERE schema_name = current_schema()`).Scan(&ws, &sub)
			if errors.Is(err, sql.ErrNoRows) || isUndefinedTable(err) {
				return nil
			}
			if err != nil {
				return err
			}
			dir = filepath.Join(root, sub)
		}
		if k.Addr == "" {
			return nil
		}
		g, err := Move(ctx, conn, ws, dir, k)
		if g && gone != nil {
			gone()
		}
		return err
	}}
}

// isUndefinedTable says the database has no workspaces table yet: one older than workspaces, which holds none.
func isUndefinedTable(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "42P01"
}
