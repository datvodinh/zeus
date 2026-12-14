package vault

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"example.com/app/shared/db/gen/store"
)

// move reseals, once, every value still sealed under the key file when the key is in OpenBao, and every value still
// sealed under its row's name from when credentials had an environment. A value it cannot open stops the start:
// going on would leave a credential nobody can read.
func (v *Vault) move(ctx context.Context) error {
	rows, err := v.q.ListCredentialsSealed(ctx)
	if err != nil {
		return err
	}
	for _, c := range rows {
		sealed, err := v.pass(ctx, c.Kind+"/"+c.Name, former(c.Kind, c.Name, c.SealedAs), c.ValueSealed)
		if err != nil {
			return err
		}
		if sealed == nil {
			continue
		}
		if err := v.q.SetCredentialSealed(ctx, store.SetCredentialSealedParams{Kind: c.Kind, Name: c.Name, ValueSealed: sealed}); err != nil {
			return err
		}
	}
	return v.moveValues(ctx)
}

// pass reseals one value under its row's name: from its former name when it has one, else from the key file when the
// key is in OpenBao. Nil when the value needs neither.
func (v *Vault) pass(ctx context.Context, name, was string, sealed []byte) ([]byte, error) {
	switch {
	case was != "":
		return v.rename(ctx, was, name, sealed)
	case v.old != nil || v.transit():
		return v.reseal(ctx, name, sealed)
	}
	return nil, nil
}

func (v *Vault) transit() bool {
	_, ok := v.key.(*Transit)
	return ok
}

// rename opens a value sealed under its row's former name and seals it under the name it has now.
func (v *Vault) rename(ctx context.Context, was, name string, sealed []byte) ([]byte, error) {
	if v.transit() && !isTransit(sealed) && v.old == nil {
		return nil, errors.New("credentials are sealed under vault.key and the data folder has none: put the file back to move them to OpenBao")
	}
	plain, err := v.unseal(ctx, was, sealed)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", was, err)
	}
	out, err := v.key.seal(ctx, name, plain)
	if err != nil {
		return nil, fmt.Errorf("seal %s: %w", name, err)
	}
	return out, nil
}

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

// reseal opens a value sealed under the key file and seals it under the OpenBao key; nil when it already is.
func (v *Vault) reseal(ctx context.Context, name string, sealed []byte) ([]byte, error) {
	if isTransit(sealed) {
		return nil, nil
	}
	if v.old == nil {
		return nil, errors.New("credentials are sealed under vault.key and the data folder has none: put the file back to move them to OpenBao")
	}
	plain, err := v.old.open(ctx, name, sealed)
	if err != nil {
		return nil, fmt.Errorf("open %s with vault.key: %w", name, err)
	}
	out, err := v.key.seal(ctx, name, plain)
	if err != nil {
		return nil, fmt.Errorf("seal %s: %w", name, err)
	}
	return out, nil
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
