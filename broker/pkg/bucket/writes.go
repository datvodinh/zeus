package bucket

import (
	"context"
	"errors"

	"example.com/app/project/assets"
	"example.com/app/shared/common/bucketpath"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

// Writer gives the service the broker's own hand on the assets: st writes with the broker's keys, holds says
// whether a computer holds a project, and audit notes each write and refusal. Set once, before any call.
func (s *Service) Writer(st *assets.Store, holds func(ctx context.Context, host, project string) bool, audit func(ctx context.Context, actor, action string, detail any)) {
	s.store, s.holds, s.audit = st, holds, audit
}

// Promote copies a file a computer staged into p of project, for the computer that holds the project, when its
// bytes still hash to sum: seam.ErrStale when they do not, or it is gone.
func (s *Service) Promote(ctx context.Context, host, project, key, p, sum string) (int64, error) {
	if err := s.may(ctx, host, project, "promote", p); err != nil {
		return 0, err
	}
	n, err := s.store.Promote(ctx, project, key, p, sum)
	switch {
	case errors.Is(err, assets.ErrStale):
		return 0, seam.ErrStale
	case errors.Is(err, assets.ErrNotStaged):
		return 0, wire.Errf("bad_request", "%v", err)
	case err != nil:
		return 0, err
	}
	s.note(ctx, host, "asset.promote", map[string]any{"project": project, "path": p, "from": key, "size": n})
	return n, nil
}

// Remove deletes p of project for the computer that holds the project.
func (s *Service) Remove(ctx context.Context, host, project, p string) error {
	if err := s.may(ctx, host, project, "remove", p); err != nil {
		return err
	}
	if assets.Clean(p) != p {
		return wire.Errf("bad_request", "%q is not a path in a project's folder", p)
	}
	if err := s.store.Delete(ctx, project, p); err != nil {
		return err
	}
	s.note(ctx, host, "asset.remove", map[string]any{"project": project, "path": p})
	return nil
}

// Unstage deletes a file staged for a project, for the computer that holds the project.
func (s *Service) Unstage(ctx context.Context, host, key string) error {
	st, ok := bucketpath.ParseStaged(key)
	if !ok {
		return wire.Errf("bad_request", "%q is not a staged file", key)
	}
	if err := s.may(ctx, host, st.Project, "unstage", st.Path); err != nil {
		return err
	}
	if err := s.store.Unstage(ctx, key); errors.Is(err, assets.ErrNotStaged) {
		return wire.Errf("bad_request", "%v", err)
	} else if err != nil {
		return err
	}
	return nil
}

// may refuses a write for a computer that does not hold the project.
func (s *Service) may(ctx context.Context, host, project, what, p string) error {
	if s.store == nil {
		return wire.Errf("unavailable", "this broker keeps no bucket")
	}
	if host == "" || s.holds == nil || !s.holds(ctx, host, project) {
		s.note(ctx, host, "asset.refused", map[string]any{"project": project, "path": p, "what": what})
		return wire.Errf("forbidden", "only the computer that holds the project writes its assets")
	}
	return nil
}

func (s *Service) note(ctx context.Context, host, action string, detail map[string]any) {
	if s.audit != nil {
		s.audit(ctx, "machine:"+host, action, detail)
	}
}
