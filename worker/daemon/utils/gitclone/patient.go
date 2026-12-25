package gitclone

import (
	"bytes"
	"cmp"
	"errors"
	"math/rand/v2"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// taken is what git says when another git changes the same file of a repository, or makes or removes a worktree of it.
// On Windows a file that one of them puts in place is denied to the others in that moment.
var taken = regexp.MustCompile(`(could not|cannot) lock |couldn't set |\.lock': File exists|worktrees/|\.git/.*: Permission denied`)

// Run gives what a git prints, or what it said when it failed, in English. One that another git was in the way of runs
// again: git itself gives up at once, and threads that start together share a checkout, as do their agents.
func Run(command func() *exec.Cmd) (string, error) {
	var out, said bytes.Buffer
	err := patient(func() error {
		out.Reset()
		said.Reset()
		cmd := command()
		cmd.Env = append(cmd.Environ(), "LANGUAGE=en")
		cmd.Stdout, cmd.Stderr = &out, &said
		if err := cmd.Run(); err != nil {
			return errors.New(cmp.Or(strings.TrimSpace(said.String()+" "+out.String()), err.Error()))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func patient(do func() error) (err error) {
	for try := range 10 {
		if err = do(); err == nil || !taken.MatchString(err.Error()) {
			return err
		}
		time.Sleep(rand.N(time.Duration(try+1) * 40 * time.Millisecond)) //nolint:gosec // G404: spreads the tries, not a secret
	}
	return err
}
