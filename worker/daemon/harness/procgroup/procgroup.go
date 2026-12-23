// Package procgroup starts a harness in its own process group and kills the whole group, so a harness's
// children (shells, language servers, browsers) never outlive its run. Unix uses a process group; Windows uses
// a new process group and taskkill /T for the tree.
package procgroup

import (
	"os"
	"os/exec"
)

// OwnIn is Own for a command that starts in a control group (Linux), unless group is nil: what it starts stays in
// there, in whatever process group and session.
func OwnIn(cmd *exec.Cmd, group *os.File) {
	Own(cmd)
	if group != nil {
		into(cmd.SysProcAttr, group)
	}
}
