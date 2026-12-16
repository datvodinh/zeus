package workspaces

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"example.com/app/broker/internal/gateway/homes"
)

// repositoryTaken is the project of a workspace other than workspace whose repository repo is, "" when none has
// it: a repository belongs to one project across the broker. A workspace whose schema is not made yet has none.
func (h *Host) repositoryTaken(ctx context.Context, workspace, repo string) (string, error) {
	all, err := h.q.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	for _, ws := range all {
		if ws.ID == workspace || ws.SchemaName != homeSchema && !schemaName.MatchString(ws.SchemaName) {
			continue
		}
		named, err := homes.Naming(ctx, h.pool, ws.SchemaName, repo)
		if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "42P01" {
			continue
		}
		if err != nil {
			return "", err
		}
		for id := range named {
			return id, nil
		}
	}
	return "", nil
}
