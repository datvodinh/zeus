package gitclone

import (
	"math/rand/v2"
	"regexp"
	"time"
)

// Plain has git say what went wrong in English, whatever the computer's language.
const Plain = "LANGUAGE=en"

// taken is what git says when another git changes the same file of a repository, or makes or removes a worktree of it.
var taken = regexp.MustCompile(`(could not|cannot) lock |\.lock': File exists|worktrees/`)

// Patient does what a git does, and again for a while when another one was in its way: git itself gives up at once, and
// threads that start together share a checkout, as do their agents. The error of do holds what git said.
func Patient(do func() error) (err error) {
	for try := range 10 {
		if err = do(); err == nil || !taken.MatchString(err.Error()) {
			return err
		}
		time.Sleep(rand.N(time.Duration(try+1) * 40 * time.Millisecond)) //nolint:gosec // G404: spreads the tries, not a secret
	}
	return err
}
