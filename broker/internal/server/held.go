package server

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Held is a project the broker's own records still hold: its computer, and that computer's status ("" when the
// project names none or the computer is not one of yours).
type Held struct {
	ID, Name, Machine, Status string
}

// heldProjects are the projects the broker's own records hold, the oldest first.
func heldProjects(ctx context.Context, pool *pgxpool.Pool) ([]Held, error) {
	rows, err := pool.Query(ctx, `SELECT p.id, p.name, p.coordinator_machine, coalesce(m.status, '')
		FROM projects p LEFT JOIN machines m ON m.id = p.coordinator_machine AND p.coordinator_machine <> ''
		ORDER BY p.created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Held])
}
