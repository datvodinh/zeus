// Package gitclone keeps a clone of a repository on this computer: made once, then fetched. The token reaches git
// in its environment as an HTTP header, never on its command line or in the clone's config.
package gitclone

import (
	"context"
	"encoding/base64"
	"errors"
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
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=credential.helper", "GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=http.extraheader", "GIT_CONFIG_VALUE_1=Authorization: Basic "+basic,
	)
	git := func(in string, args ...string) error {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Env, cmd.WaitDelay = in, env, 5*time.Second
		out, err := cmd.CombinedOutput()
		if err != nil {
			return errors.New(strings.TrimSpace(string(out)))
		}
		return nil
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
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
