//go:build integration

package db_test

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"example.com/app/shared/db"
	"example.com/app/shared/db/dbtest"
)

// withSets is the frozen and control sets as they are, with a control migration and two records migrations of a
// test's own.
func withSets(t *testing.T) func() {
	t.Helper()
	sets := fstest.MapFS{
		"control/00099_control_one.sql": {Data: []byte("-- +goose Up\nCREATE TABLE control_one (id text PRIMARY KEY);\n")},
		"records/00053_records_one.sql": {Data: []byte("-- +goose Up\nCREATE TABLE records_one (id text PRIMARY KEY);\n")},
		"records/00054_records_two.sql": {Data: []byte("-- +goose Up\nCREATE TABLE records_two (id text PRIMARY KEY);\n")},
		"records/.keep":                 {},
	}
	names, err := fs.Glob(db.Migrations, "*/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "records/") || strings.HasPrefix(n, "broker/") })
	for _, n := range names {
		b, err := fs.ReadFile(db.Migrations, n)
		if err != nil {
			t.Fatal(err)
		}
		sets[n] = &fstest.MapFile{Data: b}
	}
	return db.UseSource(sets)
}

func has(t *testing.T, dsn, table string) bool {
	t.Helper()
	var ok bool
	if err := open(t, dsn).QueryRow(context.Background(), `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	return ok
}

func versionOf(t *testing.T, dsn, table string) int64 {
	t.Helper()
	var v int64
	if err := open(t, dsn).QueryRow(context.Background(), `SELECT coalesce(max(version_id), 0) FROM `+table).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// T8.5 and spike S3: each migration set comes up in its own version table, from an empty database and from the frozen
// version; a computer's records run every set and the broker only the frozen and control sets.
func TestTwoSetsComeUp(t *testing.T) {
	if _, count := newest(t); count == 0 {
		t.Fatal("no frozen migrations")
	}
	if want, _ := newest(t); want != db.Frozen {
		t.Fatalf("the frozen set ends at %d, want db.Frozen %d: a new migration goes into control/ or records/", want, db.Frozen)
	}
	atFrozen := dbtest.New(t)
	empty, broker := dbtest.Empty(t), dbtest.Empty(t)
	restore := withSets(t)
	defer restore()

	for name, dsn := range map[string]string{"empty": empty, "frozen": atFrozen} {
		v, err := db.Up(dsn)
		if err != nil || v != 54 {
			t.Fatalf("%s: records Up = %d, %v; want 54", name, v, err)
		}
		if !has(t, dsn, "control_one") || !has(t, dsn, "records_two") || !has(t, dsn, "projects") {
			t.Fatalf("%s: a computer's records lack a set's table", name)
		}
		for table, want := range map[string]int64{"goose_db_version": db.Frozen, "goose_control_version": 99, "goose_records_version": 54} {
			if got := versionOf(t, dsn, table); got != want {
				t.Fatalf("%s: %s at %d, want %d", name, table, got, want)
			}
		}
	}

	checked := false
	if err := db.UpBroker(broker, func(context.Context, *sql.DB) error { checked = true; return nil }); err != nil || !checked {
		t.Fatalf("UpBroker: %v, checked %v", err, checked)
	}
	if !has(t, broker, "control_one") || has(t, broker, "records_one") || has(t, broker, "goose_records_version") {
		t.Fatal("the broker runs the control set and never the records set")
	}

	if _, err := open(t, empty).Exec(context.Background(), "CREATE SCHEMA second"); err != nil {
		t.Fatal(err)
	}
	if v, err := db.UpIn(empty, "second", 53); err != nil || v != 53 || !has(t, empty, "second.records_one") || has(t, empty, "second.records_two") {
		t.Fatalf("UpIn to 53 = %d, %v", v, err)
	}
	if v, err := db.UpIn(empty, "second", 0); err != nil || v != 54 {
		t.Fatalf("UpIn to the newest = %d, %v", v, err)
	}
}

// A check that refuses stops the broker's migration after the frozen set: the control set is not run, so the
// release before starts on the same database.
func TestARefusingCheckLeavesTheControlSetUnrun(t *testing.T) {
	broker := dbtest.Empty(t)
	restore := withSets(t)
	defer restore()
	no := errors.New("projects held")
	if err := db.UpBroker(broker, func(context.Context, *sql.DB) error { return no }); !errors.Is(err, no) {
		t.Fatalf("UpBroker = %v, want the check's error", err)
	}
	if has(t, broker, "control_one") || has(t, broker, "goose_control_version") || versionOf(t, broker, "goose_db_version") != db.Frozen {
		t.Fatal("a refused start went past the frozen set")
	}
}

// T8.8: the version a computer's records report, which a copy and a move compare, is the records set's: a control
// migration a broker and every computer run for the mirror leaves it as it was.
func TestTheRecordsVersionDecides(t *testing.T) {
	dsn := dbtest.Empty(t)
	restore := withSets(t)
	if v, err := db.Up(dsn); err != nil || v != 54 {
		restore()
		t.Fatalf("Up = %d, %v", v, err)
	}
	restore()
	sets := fstest.MapFS{
		"control/00099_control_one.sql": {Data: []byte("-- +goose Up\nCREATE TABLE control_one (id text PRIMARY KEY);\n")},
		"control/00100_control_two.sql": {Data: []byte("-- +goose Up\nCREATE TABLE control_two (id text PRIMARY KEY);\n")},
		"records/00053_records_one.sql": {Data: []byte("-- +goose Up\nCREATE TABLE records_one (id text PRIMARY KEY);\n")},
		"records/00054_records_two.sql": {Data: []byte("-- +goose Up\nCREATE TABLE records_two (id text PRIMARY KEY);\n")},
	}
	names, _ := fs.Glob(db.Migrations, "*/*.sql")
	names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "records/") || strings.HasPrefix(n, "broker/") })
	for _, n := range names {
		b, _ := fs.ReadFile(db.Migrations, n)
		sets[n] = &fstest.MapFile{Data: b}
	}
	back := db.UseSource(sets)
	defer back()
	if v, err := db.Up(dsn); err != nil || v != 54 || !has(t, dsn, "control_two") {
		t.Fatalf("after a control migration Up = %d, %v; want the records' 54", v, err)
	}
}
