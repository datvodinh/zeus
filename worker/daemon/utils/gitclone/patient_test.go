package gitclone

import (
	"errors"
	"testing"
	"testing/synctest"
)

// Threads that start together, and their agents, are in each other's way for moments. Git says so in words of its own,
// others on Windows, where one of them is denied the file that another puts in place. What stays as it is is told at once.
func TestAGitRunsAgainWhileAnotherOneIsInItsWay(t *testing.T) {
	t.Parallel()
	for said, again := range map[string]bool{
		"error: could not lock config file .git/config: File exists":                                           true,
		"error: cannot lock ref 'refs/remotes/origin/main': is at 4c4f but expected 03fa":                      true,
		"fatal: Unable to create '/w/checkout/.git/index.lock': File exists.":                                  true,
		"fatal: could not read '.git/worktrees/other/commondir'":                                               true,
		"error: unable to write file C:/w/.git/objects/be/b2: Permission denied\nfatal: unpack-objects failed": true,
		"warning: unable to access '.git/config': Permission denied\nfatal: unknown error occurred":            true,
		"error: couldn't set 'refs/remotes/origin/main'":                                                       true,
		"fatal: couldn't find remote ref main":                                                                 false,
		"git@example.com: Permission denied (publickey).\nfatal: Could not read from remote repository.":       false,
		"error: open(\"data/db\"): Permission denied\nfatal: adding files failed":                              false,
	} {
		t.Run(said, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tries := 0
				err := patient(func() error {
					if tries++; tries == 3 {
						return nil
					}
					return errors.New(said)
				})
				if (err == nil) != again {
					t.Errorf("after %d tries: %v", tries, err)
				}
			})
		})
	}
}
