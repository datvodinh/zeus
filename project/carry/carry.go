// Package carry takes one project's records out of a database and puts them into another: the rows that
// belong to the project, in an order their foreign keys allow, as JSON the other end reads back into the same
// columns. Both ends must be on the same schema version.
package carry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/blob"
	"example.com/app/shared/common/artifact"
)

// Piece is about the most row text one batch holds; a single row that is larger goes alone.
const Piece = 256 << 10

// table is one table with rows of a project: where picks them (t is the table, $1 the project's id), order is
// the order they must be written in when it matters, and serial a column the end that writes them numbers itself.
type table struct {
	name, where, order, serial string
}

const (
	byProject = `t.project_id = $1`
	byThread  = `t.thread_id IN (SELECT id FROM threads WHERE project_id = $1)`
	byAgent   = `t.agent IN (SELECT agent FROM agent_journals WHERE project_id = $1)`
	// ItsStreams picks the rows of a project's own streams in a table that has a stream column (t is the table,
	// $1 the project's id).
	ItsStreams = `(t.stream IN ('chat:' || $1::text, 'files:' || $1::text, 'schedules:' || $1::text)
		OR t.stream IN (SELECT 'thread:' || id FROM threads WHERE project_id = $1))`
)

// tables are the tables that hold a project, a table after the ones its rows point to. Leases, your computers,
// the settings and the usage meters are the control side's and stay where they are.
var tables = []table{
	{"projects", `t.id = $1`, "", ""},
	{"threads", byProject, "t.created_at, t.id", ""},
	{"coordinator_state", byProject, "", ""},
	{"wakes", byProject, "", ""},
	{"schedules", byProject, "", ""},
	{"schedule_runs", `t.schedule_id IN (SELECT id FROM schedules WHERE project_id = $1)`, "", ""},
	{"conversations", byProject, "", ""},
	{"peer_messages", byProject, "", ""},
	{"project_outbox", byProject, "t.n", ""},
	{"policy_files", byProject, "", ""},
	{"memory_entries", byProject, "", ""},
	{"memory_versions", `t.entry_id IN (SELECT id FROM memory_entries WHERE project_id = $1)`, "", ""},
	{"project_files", byProject, "", ""},
	{"project_file_versions", byProject, "", ""},
	{"file_uploads", byProject, "", ""},
	{"file_proposals", byProject, "", ""},
	{"artifacts", byProject, "", ""},
	{"artifact_versions", byProject, "", ""},
	{"artifact_comments", byProject, "", ""},
	{"artifact_proposals", byProject, "", ""},
	{"artifact_rows", byProject, "", ""},
	{"state_files", byProject, "", ""},
	{"state_heads", byProject, "", ""},
	{"state_holds", byProject, "", ""},
	// What waits for the writer's commit goes with the records it was written from; its ids are each database's own.
	{"state_changes", byProject, "t.id", "id"},
	{"pull_requests", byProject, "", ""},
	{"pull_request_streams", byProject, "", ""},
	{"approvals", byProject, "", ""},
	{"questions", byProject, "", ""},
	{"runs", byThread, "", ""},
	{"agent_journals", byProject, "", ""},
	{"agent_lines", byAgent, "", ""},
	{"agent_mail", byAgent, "", ""},
	{"agent_calls", byAgent, "", ""},
	{"coordinator_agents", byProject, "", ""},
	{"project_takes", byProject, "t.taken_at, t.from_machine", ""},
	{"checkpoints", byThread, "", ""},
	{"capability_calls", byThread, "", ""},
	{"events", ItsStreams, "t.stream, t.seq", ""},
	{"stream_heads", ItsStreams, "", ""},
}

// Names are the tables that hold a project, in the order they are carried.
func Names() []string {
	out := make([]string, len(tables))
	for i, t := range tables {
		out[i] = t.name
	}
	return out
}

// ErrBusy says the project has work in flight: a run that is queued or going, a coordinator turn, or a schedule's
// run. It is carried once that is over.
var ErrBusy = errors.New("the project has work in flight")

// Busy says whether the project has work in flight.
func Busy(ctx context.Context, db interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, project string,
) (bool, error) {
	var busy bool
	err := db.QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM runs r JOIN threads t ON t.id = r.thread_id WHERE t.project_id = $1 AND r.state IN ('queued', 'starting', 'running', 'handing_off'))
		OR EXISTS (SELECT 1 FROM wakes WHERE project_id = $1 AND state = 'running')
		OR EXISTS (SELECT 1 FROM schedule_runs sr JOIN schedules s ON s.id = sr.schedule_id WHERE s.project_id = $1 AND sr.state IN ('queued', 'running'))`, project).Scan(&busy)
	return busy, err
}

// Lock holds the project's rows still until tx ends: nothing changes them, and nothing new can point at them. It
// gives up after a few seconds when something else holds one, and is ErrBusy when work is in flight. It asks for that
// first: a project that waits for its agents is tried every second, for hours, and holding it writes to every row.
func Lock(ctx context.Context, tx pgx.Tx, project string) error {
	if err := quiet(ctx, tx, project); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '5s'`); err != nil {
		return err
	}
	have, err := present(ctx, tx)
	if err != nil {
		return err
	}
	for _, t := range have {
		if t.name == "events" || t.name == "agent_lines" {
			// None is ever changed, and a new one moves its stream's head or its journal, which is held.
			continue
		}
		// The table name and the condition are from the list above.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM `+t.name+` t WHERE `+t.where+` FOR UPDATE`, project); err != nil {
			return fmt.Errorf("hold %s: %w", t.name, err)
		}
	}
	return quiet(ctx, tx, project)
}

func quiet(ctx context.Context, tx pgx.Tx, project string) error {
	busy, err := Busy(ctx, tx, project)
	if err == nil && busy {
		return ErrBusy
	}
	return err
}

// Export reads every row of the project and gives them to send table by table, each batch a JSON array of rows.
func Export(ctx context.Context, tx pgx.Tx, project string, send func(table string, rows []byte) error) error {
	have, err := present(ctx, tx)
	if err != nil {
		return err
	}
	for _, t := range have {
		q := `SELECT to_jsonb(t)::text FROM ` + t.name + ` t WHERE ` + t.where
		if t.order != "" {
			q += ` ORDER BY ` + t.order
		}
		rows, err := tx.Query(ctx, q, project)
		if err != nil {
			return fmt.Errorf("read %s: %w", t.name, err)
		}
		all, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("read %s: %w", t.name, err)
		}
		for _, batch := range pieces(all, Piece) {
			body, err := json.Marshal(batch)
			if err != nil {
				return err
			}
			if err := send(t.name, body); err != nil {
				return err
			}
		}
	}
	return nil
}

// present are the tables of the list the schema tx sees has. A schema a later migration has not reached lacks the
// tables it adds, and a copy made there has none of their rows: the end that opens it forward makes them empty.
func present(ctx context.Context, tx pgx.Tx) ([]table, error) {
	names := make([]string, len(tables))
	for i, t := range tables {
		names[i] = t.name
	}
	rows, err := tx.Query(ctx, `SELECT n FROM unnest($1::text[]) n WHERE to_regclass(n) IS NOT NULL`, names)
	if err != nil {
		return nil, err
	}
	there, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var out []table
	for _, t := range tables {
		if slices.Contains(there, t.name) {
			out = append(out, t)
		}
	}
	return out, nil
}

// pieces splits rows, in order, into batches of at most limit bytes of row text; a row larger than limit goes alone.
func pieces(rows []string, limit int) [][]json.RawMessage {
	var out [][]json.RawMessage
	var batch []json.RawMessage
	size := 0
	for _, row := range rows {
		if size > 0 && size+len(row) > limit {
			out = append(out, batch)
			batch, size = nil, 0
		}
		batch = append(batch, json.RawMessage(row))
		size += len(row)
	}
	if len(batch) > 0 {
		out = append(out, batch)
	}
	return out
}

// Import writes a batch of rows Export made into table. A row that is there already is left as it is.
func Import(ctx context.Context, tx pgx.Tx, name string, rows []byte) error {
	for _, t := range tables {
		if t.name != name {
			continue
		}
		cols := "r.*"
		into := name
		if t.serial != "" {
			var err error
			if cols, err = columnsBut(ctx, tx, name, t.serial); err != nil {
				return fmt.Errorf("write %s: %w", name, err)
			}
			into = name + " (" + cols + ")"
		}
		// The table name and its columns are the list's above, as this schema has them.
		_, err := tx.Exec(ctx, `INSERT INTO `+into+` SELECT `+cols+` FROM jsonb_array_elements($1::jsonb) e, jsonb_populate_record(null::`+name+`, e) r ON CONFLICT DO NOTHING`, string(rows))
		if err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
		return nil
	}
	return fmt.Errorf("%q holds no project", name)
}

// columnsBut are the columns of table in the schema tx sees, but, quoted and in order.
func columnsBut(ctx context.Context, tx pgx.Tx, table, but string) (string, error) {
	var cols string
	err := tx.QueryRow(ctx, `SELECT string_agg(quote_ident(attname), ', ' ORDER BY attnum) FROM pg_attribute
		WHERE attrelid = to_regclass($1) AND attnum > 0 AND NOT attisdropped AND attname <> $2`, table, but).Scan(&cols)
	return cols, err
}

// Delete removes every row of the project.
func Delete(ctx context.Context, tx pgx.Tx, project string) error {
	have, err := present(ctx, tx)
	if err != nil {
		return err
	}
	for _, t := range slices.Backward(have) {
		// The table name and the condition are from the list above.
		if _, err := tx.Exec(ctx, `DELETE FROM `+t.name+` t WHERE `+t.where, project); err != nil {
			return fmt.Errorf("delete %s: %w", t.name, err)
		}
	}
	return nil
}

// Blobs are the names of the project's blobs in store: its files, their versions and the files threads proposed,
// its checkpoints, each thread's cover and step pictures, and every file of its artifacts' versions and proposals.
func Blobs(ctx context.Context, tx pgx.Tx, project string, store *blob.Store) ([]string, error) {
	q := `SELECT blob FROM project_files WHERE project_id = $1
		UNION SELECT blob FROM project_file_versions WHERE project_id = $1
		UNION SELECT c.id FROM checkpoints c JOIN threads t ON t.id = c.thread_id WHERE t.project_id = $1`
	var proposals bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('file_proposals') IS NOT NULL`).Scan(&proposals); err != nil {
		return nil, err
	}
	// A schema before threads proposed files has none.
	if proposals {
		q += ` UNION SELECT blob FROM file_proposals WHERE project_id = $1 AND status = 'proposed'`
	}
	rows, err := tx.Query(ctx, q, project)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := names[:0]
	for _, n := range names {
		if n != "" && store.Has(n) {
			out = append(out, n)
		}
	}
	rows, err = tx.Query(ctx, `SELECT id FROM threads WHERE project_id = $1`, project)
	if err != nil {
		return nil, err
	}
	threads, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, th := range threads {
		if store.Has("cover-" + th) {
			out = append(out, "cover-"+th)
		}
		steps, err := store.Names("step-" + th + "-")
		if err != nil {
			return nil, err
		}
		out = append(out, steps...)
	}
	arts, err := artifactBlobs(ctx, tx, project, store)
	return append(out, arts...), err
}

// artifactBlobs are the blobs of every file of the project's artifacts' versions; a schema before artifacts has none.
func artifactBlobs(ctx context.Context, tx pgx.Tx, project string, store *blob.Store) ([]string, error) {
	var have bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('artifact_versions') IS NOT NULL`).Scan(&have); err != nil || !have {
		return nil, err
	}
	q := `SELECT f->>'sha256' FROM artifact_versions v, jsonb_array_elements(v.files) f WHERE v.project_id = $1`
	var proposals bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('artifact_proposals') IS NOT NULL`).Scan(&proposals); err != nil {
		return nil, err
	}
	if proposals {
		q += ` UNION SELECT f->>'sha256' FROM artifact_proposals p, jsonb_array_elements(p.files) f WHERE p.project_id = $1`
	}
	rows, err := tx.Query(ctx, q, project)
	if err != nil {
		return nil, err
	}
	shas, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var out []string
	for _, sha := range shas {
		if n := artifact.BlobName(project, sha); store.Has(n) {
			out = append(out, n)
		}
	}
	return out, nil
}
