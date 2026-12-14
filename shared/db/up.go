package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// source is where the sets are read from: Migrations, or a test's own.
var source fs.FS = Migrations

// set is one folder of migrations and the table that keeps its version.
type set struct{ dir, table string }

var (
	frozen     = set{"migrations", "goose_db_version"}
	controlSet = set{"control", "goose_control_version"}
	records    = set{"records", "goose_records_version"}
	// broker is the broker's own set, which no computer runs: it dropped the project tables.
	broker = set{"broker", "goose_broker_version"}
)

// Up brings a computer's records database at dsn to the newest schema, every set, and returns the records' version:
// the version a copy or a move of a project compares.
func Up(dsn string) (version int64, err error) {
	conn, err := openDB(dsn, "")
	if err != nil {
		return 0, err
	}
	defer func() { _ = conn.Close() }()
	return upRecords(conn, 0)
}

// Step is Go work a control migration needs done first, such as moving values out of a column it drops. It runs
// just before control migration Before, on a database still below it; Run must do nothing once there is no work.
type Step struct {
	Before int64
	Run    func(ctx context.Context, db *sql.DB) error
}

// UpBroker brings the broker's database at dsn to the newest schema: the frozen set, then check, then the control set
// with its steps, and the broker's own. A check that fails stops it there, with the database as the release before
// left it.
func UpBroker(dsn string, check func(ctx context.Context, db *sql.DB) error, steps ...Step) error {
	conn, err := openDB(dsn, "")
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := up(conn, frozen, 0); err != nil {
		return err
	}
	if check != nil {
		if err := check(context.Background(), conn); err != nil {
			return err
		}
	}
	for _, st := range steps {
		if _, err := up(conn, controlSet, st.Before-1); err != nil {
			return err
		}
		if err := st.Run(context.Background(), conn); err != nil {
			return err
		}
	}
	if _, err := up(conn, controlSet, 0); err != nil {
		return err
	}
	_, err = up(conn, broker, 0)
	return err
}

// UpBrokerTo brings the broker's database at dsn to the control set's version control, as a release before a
// control migration left it: a test then writes what that release kept and lets the broker migrate the rest.
func UpBrokerTo(dsn string, control int64) error {
	conn, err := openDB(dsn, "")
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := up(conn, frozen, 0); err != nil {
		return err
	}
	_, err = up(conn, controlSet, control)
	return err
}

// UpIn brings the schema named schema of the database at dsn to the records' version, or to the newest when version
// is 0, and returns the records' version it is on. It keeps its version tables in that schema and touches no other:
// a computer opens a project's copy made on an older schema forward this way.
func UpIn(dsn, schema string, version int64) (int64, error) {
	conn, err := openDB(dsn, schema)
	if err != nil {
		return 0, err
	}
	defer func() { _ = conn.Close() }()
	// With no such schema goose would find the version table of another one on the search path.
	var has bool
	if err := conn.QueryRowContext(context.Background(), `SELECT current_schema() IS NOT NULL AND current_schema() = $1`, schema).Scan(&has); err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("no schema %q in this database", schema)
	}
	return upRecords(conn, version)
}

func openDB(dsn, schema string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	if schema != "" {
		cfg.RuntimeParams["search_path"] = schema
	}
	return stdlib.OpenDB(*cfg), nil
}

// upTo, when set at link time (-X example.com/app/shared/db.upTo=48), is the newest records' version Up goes to.
// Only an end-to-end test sets it, to run a daemon as it was before the migrations after that version.
var upTo string

// upRecords runs the frozen set, the control set and the records set, the frozen and records sets only up to version
// when it is not 0, and returns the records' version.
func upRecords(conn *sql.DB, version int64) (int64, error) {
	if version == 0 && upTo != "" {
		v, err := strconv.ParseInt(upTo, 10, 64)
		if err != nil {
			return 0, err
		}
		version = v
	}
	v, err := up(conn, frozen, min(version, Frozen))
	if err != nil || (version != 0 && version <= Frozen) {
		return v, err
	}
	if _, err := up(conn, controlSet, 0); err != nil {
		return 0, err
	}
	r, err := up(conn, records, version)
	if err != nil {
		return 0, err
	}
	return max(v, r), nil
}

// up runs one set to version, or to its newest when version is 0, and returns the set's version. A set with no
// migration yet is at 0.
func up(conn *sql.DB, s set, version int64) (int64, error) {
	if _, err := fs.Stat(source, s.dir); errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	sub, err := fs.Sub(source, s.dir)
	if err != nil {
		return 0, err
	}
	p, err := goose.NewProvider(goose.DialectPostgres, conn, sub, goose.WithTableName(s.table))
	if errors.Is(err, goose.ErrNoMigrations) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	ctx := context.Background()
	if version == 0 {
		_, err = p.Up(ctx)
	} else {
		_, err = p.UpTo(ctx, version)
	}
	if err != nil {
		return 0, err
	}
	return p.GetDBVersion(ctx)
}
