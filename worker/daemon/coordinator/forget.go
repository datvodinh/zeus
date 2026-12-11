package coordinator

import (
	"os"
	"path/filepath"
	"strings"
)

// ForgetClone removes the clone this computer kept of a deleted project's repository. The repository itself is
// not touched.
func (s *Service) ForgetClone(project string) {
	if project == "" || project == "." || project == ".." || strings.ContainsAny(project, `/\`) {
		return
	}
	_ = os.RemoveAll(filepath.Join(s.cfg.Clones, project))
}
