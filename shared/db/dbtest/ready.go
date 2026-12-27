package dbtest

import (
	"context"
	"fmt"
	"hash/fnv"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// run names this run of the tests: the groups of a suite share one (tools/verify/suites.mjs), any other process is
// a run of its own.
var run = func() string {
	id := os.Getenv("E2E_BIN_DIR")
	if id == "" {
		id = fmt.Sprint(os.Getpid(), time.Now().UnixNano())
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return strconv.FormatUint(h.Sum64(), 16)
}()

// Ready returns the name of the database that a test's own is a copy of (CREATE DATABASE ... TEMPLATE), which costs a
// tenth of every migration again. The first test of a run that asks for this kind has fill set it up. Nothing drops it
// at the end: the next run of a suite does (tools/verify/database.sh).
func Ready(ctx context.Context, admin *pgx.Conn, adminURL, kind string, fill func(dsn string) error) (string, error) {
	name := "t_ready_" + kind + "_" + run
	u, err := url.Parse(adminURL)
	if err != nil {
		return "", err
	}
	if _, err := admin.Exec(ctx, `SELECT pg_advisory_lock(hashtext($1))`, name); err != nil {
		return "", err
	}
	defer func() { _, _ = admin.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext($1))`, name) }()
	var made bool
	if err := admin.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)`, name).Scan(&made); err != nil || made {
		return name, err
	}
	// Under another name until it is whole: a run that is killed here leaves no half of one behind.
	making := name + "_making"
	for _, q := range []string{"DROP DATABASE IF EXISTS " + making + " WITH (FORCE)", "CREATE DATABASE " + making} {
		if _, err := admin.Exec(ctx, q); err != nil {
			return "", err
		}
	}
	u.Path = "/" + making
	if err := fill(u.String()); err != nil {
		return "", err
	}
	_, err = admin.Exec(ctx, "ALTER DATABASE "+making+" RENAME TO "+name)
	return name, err
}
