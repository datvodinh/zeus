package db

import (
	"bytes"
	"io/fs"
	"regexp"
	"strconv"
	"testing"
)

func TestEveryMigrationHasItsOwnNumberAndBothDirections(t *testing.T) {
	t.Parallel()
	names, err := fs.Glob(Migrations, "migrations/*")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no migrations are embedded")
	}
	shape := regexp.MustCompile(`^migrations/(\d{5})_[a-z0-9_]+\.sql$`)
	seen := map[int]string{}
	last := 0
	for _, name := range names {
		m := shape.FindStringSubmatch(name)
		if m == nil {
			t.Errorf("%s is not named NNNNN_words.sql", name)
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if other, dup := seen[n]; dup {
			t.Errorf("%s and %s share number %d", other, name, n)
		}
		seen[n] = name
		if n <= last {
			t.Errorf("%s does not come after number %d", name, last)
		}
		last = n
		body, err := fs.ReadFile(Migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		up, down := bytes.Index(body, []byte("-- +goose Up")), bytes.Index(body, []byte("-- +goose Down"))
		if up < 0 || down < 0 || down < up {
			t.Errorf("%s needs a goose Up section and a Down section after it", name)
		}
	}
}

func TestUpRefusesADSNItCannotRead(t *testing.T) {
	t.Parallel()
	for _, dsn := range []string{"postgres://user:pass@host:notaport/db", "://", "host=localhost port=abc"} {
		if v, err := Up(dsn); err == nil {
			t.Errorf("Up(%q) = %d with no error", dsn, v)
		}
	}
}
