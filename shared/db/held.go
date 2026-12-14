package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// HeldError says the broker's own records still hold projects, so it does not drop its project tables.
type HeldError struct {
	// Projects are "id (name)", oldest first.
	Projects []string
}

func (e *HeldError) Error() string {
	return fmt.Sprintf("the broker still holds %d projects: %s; start the release before this one with a computer that can run their coordinator until it carries them, then start this one again",
		len(e.Projects), strings.Join(e.Projects, ", "))
}

// RefuseHeld is the broker's start check (UpBroker): it refuses while the broker's own records hold a project, and
// lets a database whose project tables are empty or gone go on.
func RefuseHeld(ctx context.Context, conn *sql.DB) error {
	var has bool
	if err := conn.QueryRowContext(ctx, `SELECT to_regclass('projects') IS NOT NULL`).Scan(&has); err != nil || !has {
		return err
	}
	rows, err := conn.QueryContext(ctx, `SELECT id, name FROM projects ORDER BY created_at, id`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var held []string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		held = append(held, id+" ("+name+")")
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(held) > 0 {
		return &HeldError{Projects: held}
	}
	return nil
}
