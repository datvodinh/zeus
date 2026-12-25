// Package gitclone keeps a clone of a repository on this computer: made once, then fetched. The token reaches git
// in its environment as an HTTP header, never on its command line or in the clone's config.
package gitclone

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Keep clones remote into dir, or fetches into the clone dir holds after pointing its origin at remote. user and
// password are the HTTP basic credential; extra are more arguments for a new clone. A clone cut short leaves no
// folder that looks whole.
func Keep(ctx context.Context, dir, remote, user, password string, extra ...string) error {
	basic := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
	env := append(os.Environ(),
		Plain, "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=credential.helper", "GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=http.extraheader", "GIT_CONFIG_VALUE_1=Authorization: Basic "+basic,
	)
	git := func(in string, args ...string) error {
		return Patient(func() error {
			cmd := exec.CommandContext(ctx, "git", args...)
			cmd.Dir, cmd.Env, cmd.WaitDelay = in, env, 5*time.Second
			out, err := cmd.CombinedOutput()
			if err != nil {
				return errors.New(strings.TrimSpace(string(out)))
			}
			return nil
		})
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		Unlock(filepath.Join(dir, ".git"))
		if err := git(dir, "remote", "set-url", "origin", remote); err != nil {
			return err
		}
		return git(dir, "fetch", "-q", "--prune", "origin")
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(dir)+"-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := git(parent, append(append([]string{"clone", "-q"}, extra...), remote, tmp)...); err != nil {
		return err
	}
	_ = os.RemoveAll(dir)
	return os.Rename(tmp, dir)
}

// Unlock clears away what a git that was stopped for good left in a repository's folder, as nobody else does: its locks,
// with which every git that writes the same file fails, and the worktree it was making, with which every fetch does. Git
// needs moments for either, so what is a minute old is nobody's. A person's commit locks the index for longer: that stays.
func Unlock(common string) {
	left := func(p string) bool {
		st, err := os.Lstat(p)
		return err == nil && time.Since(st.ModTime()) > time.Minute
	}
	for _, name := range []string{"config.lock", "packed-refs.lock", "shallow.lock"} {
		if p := filepath.Join(common, name); left(p) {
			_ = os.Remove(p)
		}
	}
	_ = filepath.WalkDir(filepath.Join(common, "refs"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".lock") && left(p) {
			_ = os.Remove(p)
		}
		return nil
	})
	worktrees, _ := filepath.Glob(filepath.Join(common, "worktrees", "*"))
	for _, w := range worktrees {
		if !left(w) {
			continue
		}
		// Until a new one has its branch, its HEAD holds zeros. A power cut can empty what was written just before it.
		if head, _ := os.ReadFile(filepath.Join(w, "HEAD")); len(head) > 0 && len(bytes.Trim(head, "0\n")) == 0 {
			_ = os.RemoveAll(w)
		} else if to := filepath.Join(w, "commondir"); empty(to) {
			_ = os.WriteFile(to, []byte("../..\n"), 0o600)
		}
	}
}

func empty(file string) bool {
	st, err := os.Stat(file)
	return err == nil && st.Size() == 0
}
