package carry

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Mark is a short word for the state a project is in: it changes when the project's row or the head of one of its
// streams does, which every message, step, file and schedule moves. A standby's copy is as old as its mark.
func Mark(ctx context.Context, db interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, project string,
) (string, error) {
	var mark string
	err := db.QueryRow(ctx, `SELECT md5((SELECT to_jsonb(p)::text FROM projects p WHERE p.id = $1) || '|' ||
		coalesce((SELECT string_agg(t.stream || ':' || t.seq, ',' ORDER BY t.stream) FROM stream_heads t WHERE `+ItsStreams+`), ''))`, project).Scan(&mark)
	return mark, err
}
