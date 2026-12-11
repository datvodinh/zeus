//go:build integration

package workspaces

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"

	"example.com/app/project/blob"
	"example.com/app/project/blob/blobtest"
)

// Removal is new (project-host-resilience H10), not a fix; its rule is the one a bug in it would break. Property:
// whatever workspaces a broker has, ids that begin like another's among them, removing one leaves every other
// workspace's rows, blobs and keys as they were, and leaves nothing of the one removed.
func TestRemovingAWorkspaceLeavesEveryOtherWhole(t *testing.T) {
	ctx := context.Background()
	fake, url := blobtest.New(t)
	cfg := config(t)
	cfg.Migrate = false
	cfg.Blobs = blob.S3{Endpoint: url, Bucket: "blobs", AccessKey: "k", SecretKey: "s"}
	pool, q, err := openWorkspaces(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	first, err := firstWorkspace(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	runs := 0
	rapid.Check(t, func(rt *rapid.T) {
		runs++
		cfg.DataDir = filepath.Join(t.TempDir(), strconv.Itoa(runs))
		ids := rapid.SliceOfNDistinct(rapid.StringMatching(`w_[ab]{1,3}`), 1, 5, rapid.ID).Draw(rt, "workspaces")
		gone := rapid.SampledFrom(ids).Draw(rt, "removed")
		// Each case starts from the first workspace alone, whatever the case before left.
		for _, id := range []string{"w_a", "w_b", "w_aa", "w_ab", "w_ba", "w_bb", "w_aaa", "w_aab", "w_aba", "w_abb", "w_baa", "w_bab", "w_bba", "w_bbb"} {
			mustExec(rt, pool, `DROP SCHEMA IF EXISTS ws_`+strings.TrimPrefix(id, "w_")+` CASCADE`)
			c := cfg.Blobs
			c.Prefix = id + "/"
			if _, err := blob.DropS3(ctx, c); err != nil {
				rt.Fatal(err)
			}
		}
		mustExec(rt, pool, `DELETE FROM users WHERE workspace_id <> $1`, first)
		mustExec(rt, pool, `DELETE FROM workspaces WHERE id <> $1`, first)
		mustExec(rt, pool, `DELETE FROM projects`)
		// Each workspace's things hold its id, so another's in their place shows.
		things := map[string][]string{}
		for _, id := range append([]string{first}, ids...) {
			schema, dir := homeSchema, ""
			if id != first {
				schema, dir = "ws_"+strings.TrimPrefix(id, "w_"), filepath.Join("workspaces", id)
				mustExec(rt, pool, `INSERT INTO workspaces (id, schema_name, dir) VALUES ($1, $2, $3)`, id, schema, dir)
				mustExec(rt, pool, `INSERT INTO users (id, name, workspace_id) VALUES ($1, $1, $2)`, "u_"+id, id)
				mustExec(rt, pool, `CREATE SCHEMA `+schema)
				mustExec(rt, pool, `CREATE TABLE `+schema+`.projects (id text, name text)`)
			}
			mustExec(rt, pool, `INSERT INTO `+schema+`.projects (id, name) VALUES ($1, $1)`, id)
			for _, f := range []string{"vault.key", "ca.key", "blobs/blob.key", "blobs/objects/backup-p1"} {
				path := filepath.Join(cfg.DataDir, dir, f)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					rt.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(id), 0o600); err != nil {
					rt.Fatal(err)
				}
			}
			fake.Set("blobs", id+"/backup-p1", []byte(id))
			things[id] = []string{schema, dir}
		}

		if r, err := Remove(ctx, cfg, gone, true, time.Second, slog.New(slog.DiscardHandler)); err != nil {
			rt.Fatalf("Remove(%s): %v (%v)", gone, err, r)
		}

		for id, th := range things {
			schema, dir := th[0], th[1]
			rows, _ := pool.Query(ctx, `SELECT name FROM `+schema+`.projects`)
			names, err := pgx.CollectRows(rows, pgx.RowTo[string])
			keys := fake.Keys("blobs")
			_, statErr := os.Stat(filepath.Join(cfg.DataDir, dir, "vault.key"))
			var users int
			_ = pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE workspace_id = $1`, id).Scan(&users)
			if id == gone {
				if err == nil || slices.Contains(keys, id+"/backup-p1") || !os.IsNotExist(statErr) || users != 0 {
					rt.Fatalf("%s removed but its schema (%v), blob (%v), folder (%v) or people (%d) are left", id, err, keys, statErr, users)
				}
				continue
			}
			if err != nil || !slices.Equal(names, []string{id}) || !slices.Contains(keys, id+"/backup-p1") {
				rt.Fatalf("%s beside %s: projects %v (%v), bucket %v", id, gone, names, err, keys)
			}
			for _, f := range []string{"vault.key", "ca.key", "blobs/blob.key", "blobs/objects/backup-p1"} {
				if b, err := os.ReadFile(filepath.Join(cfg.DataDir, dir, f)); err != nil || !bytes.Equal(b, []byte(id)) {
					rt.Fatalf("%s beside %s: %s is %q, %v", id, gone, f, b, err)
				}
			}
			if id != first && users != 1 {
				rt.Fatalf("%s beside %s has %d people", id, gone, users)
			}
		}
	})
}

func mustExec(rt *rapid.T, pool *pgxpool.Pool, sql string, args ...any) {
	rt.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		rt.Fatalf("%s: %v", sql, err)
	}
}
