package files

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"strings"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project's history where git does not keep it: kept versions, Recently Deleted and conflict copies, for a project
// with no repository.

func (s *Service) Versions(ctx context.Context, req *pb.FileVersions) (*pb.FileVersionList, error) {
	if err := s.repoHistory(ctx, req.Project, "kept versions"); err != nil {
		return nil, err
	}
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.Path})
	if err != nil {
		return nil, wire.Errf("not_found", "no such file")
	}
	tt := &titles{s: s}
	out := &pb.FileVersionList{Versions: []*pb.FileVersion{{
		Version: cur.Version, Size: cur.Size, AtMs: pgval.Ms(cur.UpdatedAt),
		By: &pb.FileBy{Kind: cur.Actor, ThreadId: cur.ThreadID, ThreadTitle: tt.of(ctx, cur.ThreadID)},
	}}}
	vs, _ := s.q.FileVersionsOf(ctx, store.FileVersionsOfParams{ProjectID: req.Project, Path: req.Path})
	for _, v := range vs {
		out.Versions = append(out.Versions, &pb.FileVersion{
			Version: v.Version, Size: v.Size, AtMs: pgval.Ms(v.UpdatedAt),
			By: &pb.FileBy{Kind: v.Actor, ThreadId: v.ThreadID, ThreadTitle: tt.of(ctx, v.ThreadID)},
		})
	}
	return out, nil
}

// freeName is p, or "stem 2.ext", "stem 3.ext" … when p is taken.
func (s *Service) freeName(ctx context.Context, project, p string) string {
	ext := path.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	for i := 1; i < 1000; i++ {
		cand := p
		if i > 1 {
			cand = fmt.Sprintf("%s %d%s", stem, i, ext)
		}
		if len(s.under(ctx, project, cand)) == 0 {
			return cand
		}
	}
	return stem + " " + ids.New("x") + ext
}

func (s *Service) Restore(ctx context.Context, req *pb.FileRestore) (*pb.FileEntry, error) {
	if err := s.repoHistory(ctx, req.Project, "Recently Deleted"); err != nil {
		return nil, err
	}
	p := strings.TrimSuffix(req.Path, "/")
	if !strings.HasPrefix(p, trashDir) {
		p = trashDir + p
	}
	files := s.under(ctx, req.Project, p)
	if len(files) == 0 {
		return nil, wire.Errf("not_found", "no such file in Recently Deleted")
	}
	orig := s.freeName(ctx, req.Project, strings.TrimPrefix(p, trashDir))
	for _, f := range files {
		to := orig + strings.TrimPrefix(f.Path, p)
		if err := s.renameFile(ctx, req.Project, f.Path, to, "restored"); err != nil {
			return nil, err
		}
		if back, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: to}); err == nil {
			s.toGit(ctx, back)
		}
	}
	return s.entryAt(ctx, req.Project, orig), nil
}

func (s *Service) ConflictResolve(ctx context.Context, req *pb.ConflictResolve) (*pb.FileEntry, error) {
	if err := s.repoHistory(ctx, req.Project, "conflict copies"); err != nil {
		return nil, err
	}
	cp, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: req.Project, Path: req.CopyPath})
	if err != nil || cp.ConflictOf == "" {
		return nil, wire.Errf("not_found", "no such conflict copy")
	}
	switch req.Keep {
	case "original":
	case "copy":
		b, err := s.bytesOf(ctx, cp)
		if err != nil {
			return nil, err
		}
		if _, _, err := s.putFile(ctx, req.Project, cp.ConflictOf, -1, bytes.NewReader(b), "human", "", "you"); err != nil {
			return nil, err
		}
	default:
		return nil, bad("keep is copy or original")
	}
	if err := s.trashFile(ctx, req.Project, cp.Path, -1); err != nil {
		return nil, err
	}
	return s.entryAt(ctx, req.Project, cp.ConflictOf), nil
}
