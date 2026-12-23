package runenv

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// WriteFile writes a run's values as a file a shell sources (`set -a; . path; set +a`), one `KEY='value'` a line,
// readable by the run's user only and writable by nobody. It replaces the file whole, so a command that sources it
// while it changes reads the old values or the new, never half.
func WriteFile(path string, values map[string]string) error {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(values)) {
		if !validName(k) {
			return fmt.Errorf("%q is not a variable name", k)
		}
		b.WriteString(k + "='" + strings.ReplaceAll(values[k], "'", `'\''`) + "'\n")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.WriteString(b.String()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o400); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		// There a file that nobody may write to is not replaced, and neither is one that somebody reads.
		_ = os.Chmod(path, 0o600)
	}
	err = os.Rename(tmp.Name(), path)
	for n := 0; err != nil && runtime.GOOS == "windows" && n < 50; n++ {
		time.Sleep(10 * time.Millisecond)
		err = os.Rename(tmp.Name(), path)
	}
	return err
}

// ReadFile reads the values WriteFile wrote. A file that is gone has none.
func ReadFile(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	rest := string(b)
	for rest != "" {
		k, after, ok := strings.Cut(rest, "='")
		if !ok || !validName(k) {
			return nil, errors.New("not a run's file")
		}
		var v strings.Builder
		for {
			part, tail, found := strings.Cut(after, "'")
			if !found {
				return nil, errors.New("not a run's file")
			}
			v.WriteString(part)
			if quoted, ok := strings.CutPrefix(tail, `\''`); ok {
				v.WriteString("'")
				after = quoted
				continue
			}
			rest = strings.TrimPrefix(tail, "\n")
			break
		}
		out[k] = v.String()
	}
	return out, nil
}

func validName(k string) bool {
	if k == "" || (k[0] >= '0' && k[0] <= '9') {
		return false
	}
	for _, c := range k {
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}
