package host

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"example.com/app/shared/common/wire"
)

// deleteProject is the broker's word that a project was deleted: the rows and blobs this computer's records hold of
// it go, its work stops, and so do the copies it keeps of it. A project that is not here only loses its copies.
func (s *Service) deleteProject(ctx context.Context, project string) error {
	if project == "" {
		return wire.Errf("bad_request", "name the project to delete")
	}
	if sd, err := s.running(); err == nil {
		var we *wire.Error
		if err := sd.RemoveProject(ctx, project); err != nil && (!errors.As(err, &we) || we.Code != "not_found") {
			return err
		}
	}
	return s.Forget(project)
}

// Forget removes the copy this computer keeps of a deleted project as its standby, one on its way here, and the
// rows it set aside when its standby took the project over.
func (s *Service) Forget(project string) error {
	if _, err := os.Stat(filepath.Join(s.dir, "copies")); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	c := &s.copies
	c.mu.Lock()
	defer c.mu.Unlock()
	store, err := s.copyStore()
	if err != nil {
		return err
	}
	if c.keeping != nil && c.keeping.begin.Project == project {
		s.keepDrop()
	}
	if m := s.marks(); m != nil {
		if _, has := m[project]; has {
			delete(m, project)
			if err := s.saveMarks(m); err != nil {
				return err
			}
		}
	}
	for _, name := range []string{project, project + ".aside"} {
		if store.Has(name) {
			if err := store.Delete(name); err != nil {
				return err
			}
		}
	}
	return nil
}
