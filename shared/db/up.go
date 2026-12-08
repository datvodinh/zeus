package db

import (
	"context"
	"io/fs"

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
	sub, err := fs.Sub(Migrations, "migrations")
	if err != nil {
		return 0, err
	}
	p, err := goose.NewProvider(goose.DialectPostgres, conn, sub)
	if err != nil {
		return 0, err
	}
	if _, err := p.Up(context.Background()); err != nil {
		return 0, err
	}
	return p.GetDBVersion(context.Background())
}
