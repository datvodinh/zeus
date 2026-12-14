package vault

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Sealed is where a broker before kept values sealed in Postgres, and the keys that open them: vault.key in the
// workspace's data folder, or its Transit key in OpenBao.
type Sealed struct {
	Dir     string
	Transit *Transit
}

// Move moves every value still sealed in Postgres into the workspace's key-value store, emptying its column so the
// next migration may drop it, then deletes vault.key; with the columns gone it does nothing. A value it cannot open
// stops the start: going on would leave a secret nobody can read.
func Move(ctx context.Context, db *sql.DB, from Sealed, kv *KV) (keyFileGone bool, err error) {
	var cols int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = 'credentials' AND column_name = 'value_sealed'`).Scan(&cols); err != nil || cols == 0 {
		return false, err
	}
	old, err := loadFileKey(from.Dir, false)
	if err != nil {
		return false, err
	}
	o := opener{old: old, transit: from.Transit}
	if err := moveRows(ctx, db, o, kv); err != nil {
		return false, err
	}
	if err := moveValues(ctx, db, o, kv); err != nil {
		return false, err
	}
	if old == nil {
		return false, nil
	}
	return true, os.Remove(filepath.Join(from.Dir, "vault.key"))
}

// opener opens a sealed value with the key that sealed it.
type opener struct {
	old     *fileKey
	transit *Transit
}

func (o opener) open(ctx context.Context, name string, sealed []byte) (string, error) {
	var plain []byte
	var err error
	switch {
	case isTransit(sealed) && o.transit != nil:
		plain, err = o.transit.open(ctx, name, sealed)
	case isTransit(sealed):
		err = errors.New("it is sealed by OpenBao's Transit and the broker was given no Transit key")
	case o.old == nil:
		err = errors.New("it is sealed under vault.key and the data folder has none: put the file back")
	default:
		plain, err = o.old.open(ctx, name, sealed)
	}
	if err != nil {
		return "", fmt.Errorf("open %s: %w", name, err)
	}
	return string(plain), nil
}

type sealedRow struct {
	kind, name, as string
	sealed         []byte
}

func sealedRows(ctx context.Context, db *sql.DB) ([]sealedRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT kind, name, sealed_as, value_sealed FROM credentials WHERE length(value_sealed) > 0`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []sealedRow
	for rows.Next() {
		var r sealedRow
		if err := rows.Scan(&r.kind, &r.name, &r.as, &r.sealed); err != nil {
			return nil, err
		}
		all = append(all, r)
	}
	return all, rows.Err()
}

type sealedConn struct{ kind, name string }

// sealedValues are each connection's sealed values by key, each with what sealed it, connections in order.
func sealedValues(ctx context.Context, db *sql.DB) (map[sealedConn]map[string][2]string, []sealedConn, error) {
	rows, err := db.QueryContext(ctx, `SELECT kind, name, key, sealed_as, value_sealed FROM credential_values
		WHERE length(value_sealed) > 0 ORDER BY kind, name, key`)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	sealed := map[sealedConn]map[string][2]string{}
	var order []sealedConn
	for rows.Next() {
		var c sealedConn
		var key, as string
		var b []byte
		if err := rows.Scan(&c.kind, &c.name, &key, &as, &b); err != nil {
			return nil, nil, err
		}
		if sealed[c] == nil {
			sealed[c] = map[string][2]string{}
			order = append(order, c)
		}
		sealed[c][key] = [2]string{as, string(b)}
	}
	return sealed, order, rows.Err()
}

// moveRows moves what a credentials row holds itself: the GitHub token. A connection's row holds an empty
// placeholder; its values are rows of credential_values.
func moveRows(ctx context.Context, db *sql.DB, o opener, kv *KV) error {
	all, err := sealedRows(ctx, db)
	if err != nil {
		return err
	}
	for _, r := range all {
		if r.kind != "connection" {
			name := r.kind + "/" + r.name
			if was := former(r.kind, r.name, r.as); was != "" {
				name = was
			}
			v, err := o.open(ctx, name, r.sealed)
			if err != nil {
				return err
			}
			p, err := pathOf(r.kind, r.name)
			if err != nil {
				return err
			}
			if err := kv.Put(ctx, p, map[string]string{"token": v}); err != nil {
				return err
			}
		}
		if _, err := db.ExecContext(ctx, `UPDATE credentials SET value_sealed = '', sealed_as = '' WHERE kind = $1 AND name = $2`, r.kind, r.name); err != nil {
			return err
		}
	}
	return nil
}

// moveValues moves each connection's values into its secret, kept values first so a move cut short and run again
// loses nothing.
func moveValues(ctx context.Context, db *sql.DB, o opener, kv *KV) error {
	sealed, order, err := sealedValues(ctx, db)
	if err != nil {
		return err
	}
	for _, c := range order {
		p, err := pathOf(c.kind, c.name)
		if err != nil {
			return err
		}
		values, err := kv.Get(ctx, p)
		if err != nil {
			return err
		}
		if values == nil {
			values = map[string]string{}
		}
		for key, s := range sealed[c] {
			name := valueName(c.kind, c.name, key)
			if was := formerValue(c.kind, c.name, key, s[0]); was != "" {
				name = was
			}
			if values[key], err = o.open(ctx, name, []byte(s[1])); err != nil {
				return err
			}
		}
		if err := kv.Put(ctx, p, values); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, `UPDATE credential_values SET value_sealed = '', sealed_as = '' WHERE kind = $1 AND name = $2`, c.kind, c.name); err != nil {
			return err
		}
	}
	return nil
}

// valueName is what one value of a connection was sealed under: its row's name and its key.
func valueName(kind, name, key string) string { return kind + "/" + name + "/" + key }

// former is the name a credential row was sealed under when credentials had an environment, from sealed_as: only
// kind/name/env, or kind/base/env for a copy renamed base_ENV, so writing sealed_as cannot move a value between rows.
func former(kind, name, sealedAs string) string {
	if kind == "connection" {
		if _, ok := moved(name, sealedAs); ok {
			return sealedAs
		}
	}
	for _, env := range []string{"", "dev", "staging", "prod"} {
		base := strings.TrimSuffix(name, "_"+strings.ToUpper(env))
		if sealedAs == kind+"/"+name+"/"+env || (base != name && sealedAs == kind+"/"+base+"/"+env) {
			return sealedAs
		}
	}
	return ""
}

// formerValue is former for one value of a credential, sealed as its row's former name and its key.
func formerValue(kind, name, key, sealedAs string) string {
	if spelled, ok := moved(name, sealedAs); ok && kind == "connection" {
		if key != spelled {
			return ""
		}
		return sealedAs
	}
	was, ok := strings.CutSuffix(sealedAs, "/"+key)
	if !ok || former(kind, name, was) == "" {
		return ""
	}
	return sealedAs
}

// oldKinds are the kinds one kind moved into connections (migration control/00002_one_kind.sql).
var oldKinds = []string{"env_var", "secret", "ssh_key", "login"}

// moved reports whether a connection was moved from an old kind sealed as sealedAs (kind/name), and the variable
// its old name spells: its one value is under that key. Its name is the old one, or the old one with the kind as a
// suffix when the name was taken.
func moved(name, sealedAs string) (key string, ok bool) {
	kind, was, found := strings.Cut(sealedAs, "/")
	if !found || !slices.Contains(oldKinds, kind) || (name != was && name != was+"_"+strings.ToUpper(kind)) {
		return "", false
	}
	return spell(was), true
}

// spell is the variable a name spells, as the migration wrote it: capitals, digits and _, a leading digit after _,
// at most 64 characters.
func spell(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s != "" && s[0] >= '0' && s[0] <= '9' {
		s = "_" + s
	}
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}
