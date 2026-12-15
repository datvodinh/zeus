//go:build integration

package host

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db"
	pb "example.com/app/shared/gen/protocolv1"
)

// firstCopySchema is the first schema a standby's copy was made on (00025_coordinator_standby).
const firstCopySchema = 25

// versions are the migrations' versions, oldest first.
func versions(t testing.TB) []int64 {
	t.Helper()
	shared, err := fs.Glob(db.Migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	records, err := fs.Glob(db.Migrations, "records/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	var out []int64
	for _, n := range append(shared, records...) {
		v, err := strconv.ParseInt(path.Base(n)[:5], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// inSchema is a pool on dsn whose every name resolves in schema.
func inSchema(t testing.TB, dsn, schema string) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// put writes a row with the columns the table has on this schema; the others take their defaults, but for a fixed
// time.
func put(ctx context.Context, tx pgx.Tx, table string, row map[string]any) error {
	rows, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1`, table)
	if err != nil {
		return err
	}
	has, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	var cols, marks []string
	var args []any
	for _, c := range has {
		v, ok := row[c]
		if !ok && (c == "created_at" || c == "updated_at" || c == "ts") {
			// Two copies of one project are compared, so nothing in them is the time they were made.
			v, ok = "2026-12-01T10:00:00Z", true
		}
		if ok {
			args = append(args, v)
			cols = append(cols, c)
			marks = append(marks, fmt.Sprintf("$%d", len(args)))
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO `+table+` (`+strings.Join(cols, ", ")+`) VALUES (`+strings.Join(marks, ", ")+`)`, args...)
	if err != nil {
		return fmt.Errorf("put %s: %w", table, err)
	}
	return nil
}

// project is what a project held when its copy was made.
type project struct {
	id, repos, visibility, env string
	threads                    []string
	runsDone                   int
	chat                       []string
	memory                     []string
	approvals                  []string
	files                      map[string][]byte
}

func (p project) seed(ctx context.Context, tx pgx.Tx) error {
	repos := []string{}
	if p.repos != "" {
		repos = strings.Split(p.repos, ",")
	}
	if err := put(ctx, tx, "machines", map[string]any{"id": "mac_a", "name": "mac-a", "role": "worker", "env": "dev", "public_key": []byte("a")}); err != nil && !strings.Contains(err.Error(), "duplicate") {
		return err
	}
	if err := put(ctx, tx, "projects", map[string]any{
		"id": p.id, "name": "Project " + p.id, "instructions": "", "repos": repos, "env": p.env,
		"session_visibility": p.visibility, "coordinator_machine": "mac_a",
	}); err != nil {
		return err
	}
	for i, th := range p.threads {
		id := p.id + "_t" + strconv.Itoa(i)
		if err := put(ctx, tx, "threads", map[string]any{"id": id, "project_id": p.id, "title": th, "goal": th, "state": "done"}); err != nil {
			return err
		}
		for r := range p.runsDone {
			if err := put(ctx, tx, "runs", map[string]any{
				"id": id + "_r" + strconv.Itoa(r), "thread_id": id, "state": "done", "harness": "claude", "model": "m", "machine_id": "mac_a",
			}); err != nil {
				return err
			}
		}
	}
	stream := "chat:" + p.id
	for i, text := range p.chat {
		body, _ := json.Marshal(map[string]string{"text": text})
		if err := put(ctx, tx, "events", map[string]any{"stream": stream, "seq": int64(i + 1), "id": p.id + "_e" + strconv.Itoa(i), "kind": "chat.message", "body": string(body)}); err != nil {
			return err
		}
	}
	if len(p.chat) > 0 {
		if err := put(ctx, tx, "stream_heads", map[string]any{"stream": stream, "seq": int64(len(p.chat))}); err != nil {
			return err
		}
	}
	for i, m := range p.memory {
		if err := put(ctx, tx, "memory_entries", map[string]any{
			"id": p.id + "_m" + strconv.Itoa(i), "project_id": p.id, "env": p.env, "kind": "fact", "subject": m, "body": m, "actor": "coordinator", "trust": "trusted",
		}); err != nil {
			return err
		}
	}
	for i, pattern := range p.approvals {
		if err := put(ctx, tx, "approvals", map[string]any{
			"id": p.id + "_a" + strconv.Itoa(i), "project_id": p.id, "pattern": pattern, "body": `{}`, "expires_at": "2027-01-01T00:00:00Z",
		}); err != nil {
			return err
		}
	}
	for _, path := range slices.Sorted(maps.Keys(p.files)) {
		if err := put(ctx, tx, "project_files", map[string]any{
			"project_id": p.id, "path": path, "blob": p.id + "-" + path, "sha256": "x", "size": int64(len(p.files[path])), "actor": "coordinator",
		}); err != nil {
			return err
		}
	}
	return nil
}

// copyOf is the records of p's copy as a computer on schema at gives them, made in a schema of its own in the
// database at dsn; with forward, that schema is brought to the newest before the copy is made.
func copyOf(t testing.TB, dsn string, p project, at int64, forward bool) []*pb.HostFrame {
	t.Helper()
	ctx := context.Background()
	name := "made_" + p.id
	admin := inSchema(t, dsn, "public")
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+name); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = admin.Exec(ctx, `DROP SCHEMA `+name+` CASCADE`) }()
	if v, err := db.UpIn(dsn, name, at); err != nil || v != at {
		t.Fatalf("schema %d: %d, %v", at, v, err)
	}
	pool := inSchema(t, dsn, name)
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return p.seed(ctx, tx) }); err != nil {
		t.Fatal(err)
	}
	if forward {
		if _, err := db.UpIn(dsn, name, 0); err != nil {
			t.Fatal(err)
		}
	}
	head, _ := json.Marshal(tunnel.CopyBegin{Project: p.id})
	out := []*pb.HostFrame{{Kind: tunnel.KindCopyHead, Body: head}}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return carry.Export(ctx, tx, p.id, func(table string, rows []byte) error {
			out = append(out, &pb.HostFrame{Kind: tunnel.KindMoveRows, Stream: table, Body: rows})
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	for _, path := range slices.Sorted(maps.Keys(p.files)) {
		if b := p.files[path]; len(b) > 0 {
			out = append(out, &pb.HostFrame{Kind: tunnel.KindMoveBlob, Stream: p.id + "-" + path, Body: b})
		}
		out = append(out, &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd, Stream: p.id + "-" + path})
	}
	return out
}

// kept is a copy store holding the records as a standby keeps them.
func kept(t *testing.T, project string, records []*pb.HostFrame) *blob.Store {
	t.Helper()
	store, err := blob.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put(project, project, bytes.NewReader(packed(t, records...)), 0); err != nil {
		t.Fatal(err)
	}
	return store
}

// rowsIn are the project's rows in tx, by table, each table's sorted.
func rowsIn(ctx context.Context, tx pgx.Tx, project string) (map[string][]string, error) {
	out := map[string][]string{}
	err := carry.Export(ctx, tx, project, func(table string, rows []byte) error {
		var batch []json.RawMessage
		if err := json.Unmarshal(rows, &batch); err != nil {
			return err
		}
		for _, r := range batch {
			out[table] = append(out[table], string(r))
		}
		slices.Sort(out[table])
		return nil
	})
	return out, err
}

// scratches are the schemas an older copy was opened in that are still there.
func scratches(t testing.TB, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT nspname FROM pg_namespace WHERE starts_with(nspname, $1)`, scratchPrefix)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}
