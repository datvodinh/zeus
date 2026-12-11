package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Up brings the database at dsn to the newest schema and returns its version. The broker runs it on its own
// database, and a computer that holds projects' records on its.
func Up(dsn string) (version int64, err error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return 0, err
	}
	conn := stdlib.OpenDB(*cfg)
	defer func() { _ = conn.Close() }()
	return up(conn, 0)
}

// UpIn brings the schema named schema of the database at dsn to version, or to the newest when version is 0, and
// returns the version it is on. It keeps its own version table in that schema and touches no other: a computer
// opens a project's copy made on an older schema forward this way.
func UpIn(dsn, schema string, version int64) (int64, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return 0, err
	}
	cfg.RuntimeParams["search_path"] = schema
	conn := stdlib.OpenDB(*cfg)
	defer func() { _ = conn.Close() }()
	// With no such schema goose would find the version table of another one on the search path.
	var has bool
	if err := conn.QueryRowContext(context.Background(), `SELECT current_schema() IS NOT NULL AND current_schema() = $1`, schema).Scan(&has); err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("no schema %q in this database", schema)
	}
	return up(conn, version)
}

// upTo, when set at link time (-X example.com/app/shared/db.upTo=48), is the newest version Up goes to. Only an
// end-to-end test sets it, to run a daemon as it was before the migrations after that version.
var upTo string

func up(conn *sql.DB, version int64) (int64, error) {
	sub, err := fs.Sub(Migrations, "migrations")
	if err != nil {
		return 0, err
	}
	if version == 0 && upTo != "" {
		if version, err = strconv.ParseInt(upTo, 10, 64); err != nil {
			return 0, err
		}
	}
	p, err := goose.NewProvider(goose.DialectPostgres, conn, sub)
	if err != nil {
		return 0, err
	}
	if version == 0 {
		_, err = p.Up(context.Background())
	} else {
		_, err = p.UpTo(context.Background(), version)
	}
	if err != nil {
		return 0, err
	}
	return p.GetDBVersion(context.Background())
}
