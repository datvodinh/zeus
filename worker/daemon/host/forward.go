package host

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/project/blob"
	"example.com/app/project/carry"
	"example.com/app/shared/db"
)

// scratchPrefix names the schemas an older copy is opened in. One that a daemon stopped inside is dropped by the
// next copy opened forward.
const scratchPrefix = "copy_forward_"

// openCopy writes the copy of project kept in store into tx, its blobs into blobs. A copy made on an older schema
// than the records at url is opened forward: into a scratch schema of the same database at the copy's version,
// brought to the newest there by the migrations, and its rows written into tx from there.
func openCopy(ctx context.Context, url string, tx pgx.Tx, store, blobs *blob.Store, project string, copySchema, schema int64) error {
	if copySchema == schema {
		return readCopy(ctx, tx, store, blobs, project)
	}
	if copySchema > schema {
		return fmt.Errorf("the copy is on schema %d, newer than these records' %d", copySchema, schema)
	}
	var own string
	if err := tx.QueryRow(ctx, `SELECT current_schema()`).Scan(&own); err != nil {
		return err
	}
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		return err
	}
	bg := context.WithoutCancel(ctx)
	defer func() { _ = admin.Close(bg) }()
	mine := scratchesOf(own)
	dropScratches(ctx, admin, mine)
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	name := mine + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+name); err != nil {
		return err
	}
	defer func() { _, _ = admin.Exec(bg, `DROP SCHEMA IF EXISTS `+name+` CASCADE`) }()
	if v, err := db.UpIn(url, name, copySchema); err != nil || v != copySchema {
		return fmt.Errorf("the copy's schema %d cannot be made here (made %d): %w", copySchema, v, err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return err
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	cfg.MaxConns = 1
	scratch, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer scratch.Close()
	err = pgx.BeginFunc(ctx, scratch, func(stx pgx.Tx) error {
		if err := lendMachines(ctx, stx, own); err != nil {
			return err
		}
		return readCopy(ctx, stx, store, blobs, project)
	})
	if err != nil {
		return err
	}
	if v, err := db.UpIn(url, name, 0); err != nil || v != schema {
		return fmt.Errorf("the copy brought forward is on schema %d, not %d: %w", v, schema, err)
	}
	return pgx.BeginFunc(ctx, scratch, func(stx pgx.Tx) error {
		return carry.Export(ctx, stx, project, func(table string, rows []byte) error {
			return carry.Import(ctx, tx, table, rows)
		})
	})
}

// readCopy writes the copy of project kept in store into tx, as it was made.
func readCopy(ctx context.Context, tx pgx.Tx, store, blobs *blob.Store, project string) error {
	r := &restore{ctx: ctx, tx: tx, blobs: blobs, project: project}
	err := store.Get(project, project, r)
	r.drop()
	if err != nil {
		return fmt.Errorf("open the copy: %w", err)
	}
	if len(r.buf) != 0 {
		return errors.New("the copy ends in the middle of a record")
	}
	return nil
}

// lendMachines gives the scratch schema in tx the computers of the records' own schema: a project's runs point at
// them. A column the scratch has that own dropped, with no default, gets an empty value.
func lendMachines(ctx context.Context, tx pgx.Tx, own string) error {
	var cols, vals string
	err := tx.QueryRow(ctx, `SELECT string_agg(quote_ident(c.column_name), ', ' ORDER BY c.ordinal_position),
		string_agg(CASE WHEN r.column_name IS NULL THEN '''''' ELSE 'm.' || quote_ident(c.column_name) END
			|| '::' || quote_ident(c.udt_schema) || '.' || quote_ident(c.udt_name), ', ' ORDER BY c.ordinal_position)
		FROM information_schema.columns c
		LEFT JOIN information_schema.columns r ON r.table_schema = $1 AND r.table_name = 'machines' AND r.column_name = c.column_name
		WHERE c.table_schema = current_schema() AND c.table_name = 'machines'
			AND (r.column_name IS NOT NULL OR (c.is_nullable = 'NO' AND c.column_default IS NULL))`, own).Scan(&cols, &vals)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO machines (`+cols+`) SELECT `+vals+` FROM `+pgx.Identifier{own, "machines"}.Sanitize()+` m`)
	return err
}

// scratchesOf is how the scratch schemas of the records in schema own are named. Several daemons' records may
// share one database, each in a schema of its own, and each drops only its own.
func scratchesOf(own string) string {
	sum := sha256.Sum256([]byte(own))
	return scratchPrefix + hex.EncodeToString(sum[:4]) + "_"
}

// dropScratches drops the scratch schemas named from prefix that a daemon left when it stopped opening a copy.
func dropScratches(ctx context.Context, admin *pgx.Conn, prefix string) {
	rows, err := admin.Query(ctx, `SELECT nspname FROM pg_namespace WHERE starts_with(nspname, $1)`, prefix)
	if err != nil {
		return
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	for _, n := range names {
		_, _ = admin.Exec(ctx, `DROP SCHEMA IF EXISTS `+pgx.Identifier{n}.Sanitize()+` CASCADE`)
	}
}
