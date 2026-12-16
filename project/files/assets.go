package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"

	"example.com/app/project/assets"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project with a repository keeps what git should not hold in its bucket folder, and git a reference file beside
// the path (storage.md). The row's blob is "asset:<sha256>", the object at the row's path in the project's folder.
// Only the broker writes there: on a computer, Put and Delete ask it to.

const assetBlob = "asset:"

// Assets is the projects' folders in the bucket.
type Assets interface {
	Put(ctx context.Context, project, p string, r io.Reader, size int64, typ string) error
	Get(ctx context.Context, project, p string) (io.ReadCloser, assets.Object, error)
	Delete(ctx context.Context, project, p string) error
	List(ctx context.Context, project, prefix string) ([]assets.Object, error)
	// Promote copies a file a run's computer staged to p of project, when it still hashes to sum (assets.ErrStale
	// when not), and Unstage drops one (staged.go).
	Promote(ctx context.Context, project, key, p, sum string) (int64, error)
	Unstage(ctx context.Context, key string) error
}

// UseAssets keeps a project's binaries in its bucket folder; without it they stay sealed blobs.
func (s *Service) UseAssets(a Assets) { s.assets = a }

func inAssets(blobID string) bool { return strings.HasPrefix(blobID, assetBlob) }

// sealed says the bytes are a sealed blob in the broker's store, the place of a project with no repository.
func sealed(blobID string) bool {
	return blobID != "" && !inGit(blobID) && !inAssets(blobID) && !inStaging(blobID)
}

func refFile(p string) string { return GitFolder + assets.RefPath(p) }

// putAsset writes raw at p of the project's folder, then its reference file, and is the row's blob.
func (s *Service) putAsset(ctx context.Context, project, p string, raw []byte, verb string) (string, error) {
	sum := shaHex(raw)
	if err := s.assets.Put(ctx, project, p, bytes.NewReader(raw), int64(len(raw)), Mime(p)); err != nil {
		return "", err
	}
	return assetBlob + sum, s.writeRef(ctx, project, p, sum, int64(len(raw)), verb)
}

func (s *Service) writeRef(ctx context.Context, project, p, sum string, size int64, verb string) error {
	ref := assets.Ref{Object: p, SHA256: sum, Size: size, Type: Mime(p)}
	return s.git.Write(ctx, project, refFile(p), ref.Render(), verb+" "+p)
}

// dropAsset removes an asset and its reference file; git keeps the reference's history.
func (s *Service) dropAsset(ctx context.Context, project, p, message string) {
	_ = s.git.Delete(ctx, project, refFile(p), message)
	_ = s.assets.Delete(ctx, project, p)
}

func (s *Service) assetBytes(ctx context.Context, f store.ProjectFile) ([]byte, error) {
	if s.assets == nil {
		return nil, wire.Errf("unavailable", "this broker has no bucket for %s", f.Path)
	}
	rc, _, err := s.assets.Get(ctx, f.ProjectID, f.Path)
	if err == assets.ErrNotFound { //nolint:errorlint // the store returns the value itself
		return nil, wire.Errf("not_found", "%s is not in the project's bucket folder", f.Path)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(io.LimitReader(rc, fileMax+1))
	if err == nil && len(b) > fileMax {
		return nil, wire.Errf("too_big", "%s is over %s: open it in the bucket folder", f.Path, sizeWord(fileMax))
	}
	return b, err
}

// assetsBack makes the rows follow the project's bucket folder when it changed without them (the bucket's owner
// put a file there by hand, say): an object no row names gets a row and a reference file, one rewritten gets a new
// version, and a row whose object is gone goes.
func (s *Service) assetsBack(ctx context.Context, project string) {
	objs, err := s.assets.List(ctx, project, "")
	if err != nil {
		return
	}
	stored, err := s.q.ListFiles(ctx, project)
	if err != nil {
		return
	}
	rows := map[string]store.ProjectFile{}
	for _, f := range stored {
		rows[f.Path] = f
	}
	seen := map[string]bool{}
	for _, o := range objs {
		seen[o.Path] = true
		cur, ok := rows[o.Path]
		if !cleanOK(o.Path) || strings.HasSuffix(o.Path, assets.RefSuffix) || (ok && !inAssets(cur.Blob)) {
			continue
		}
		if ok && cur.Size == o.Size && !o.Modified.After(cur.UpdatedAt.Time) {
			continue
		}
		sum, n, err := s.assetSum(ctx, project, o.Path)
		if err != nil || (ok && cur.Blob == assetBlob+sum) {
			continue
		}
		var f store.ProjectFile
		if ok {
			f, err = s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: project, Path: o.Path, Version: cur.Version, Blob: assetBlob + sum, Sha256: sum, Size: n, Actor: "thread"})
		} else {
			f, err = s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: o.Path, Blob: assetBlob + sum, Sha256: sum, Size: n, Actor: "thread"})
		}
		if err != nil {
			continue
		}
		if err := s.writeRef(ctx, project, o.Path, sum, n, map[bool]string{true: "Update", false: "Add"}[ok]); err != nil {
			s.host.Audit(ctx, "thread", "file.git_failed", map[string]any{"path": o.Path, "error": err.Error()})
		}
		s.fileChanged(ctx, f, map[bool]string{true: "updated", false: "created"}[ok], "")
	}
	for p, f := range rows {
		if !inAssets(f.Blob) || seen[p] {
			continue
		}
		_ = s.q.DeleteFileRow(ctx, store.DeleteFileRowParams{ProjectID: project, Path: p})
		_ = s.git.Delete(ctx, project, refFile(p), "Delete "+p)
		s.fileChanged(ctx, f, "deleted", p)
	}
}

func (s *Service) assetSum(ctx context.Context, project, p string) (string, int64, error) {
	rc, _, err := s.assets.Get(ctx, project, p)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = rc.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, rc)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

// AssetList lists the objects of a project's bucket folder under prefix.
func (s *Service) AssetList(ctx context.Context, req *pb.AssetList) (*pb.Assets, error) {
	if s.assets == nil || !s.hasRepository(ctx, req.Project) {
		return nil, wire.Errf("unavailable", "this project keeps no bucket folder: it needs a repository and the broker a bucket")
	}
	objs, err := s.assets.List(ctx, req.Project, strings.TrimPrefix(req.Prefix, "/"))
	if err != nil {
		return nil, err
	}
	out := &pb.Assets{}
	for _, o := range objs {
		out.Assets = append(out.Assets, &pb.Asset{Path: o.Path, Size: o.Size, Type: o.Type, ModifiedMs: o.Modified.UnixMilli()})
	}
	return out, nil
}

// repoHistory refuses what a project with a repository leaves to git: kept versions, Recently Deleted and conflict
// copies.
func (s *Service) repoHistory(ctx context.Context, project, what string) error {
	if s.hasRepository(ctx, project) {
		return bad("this project keeps its history in git, so it has no %s: see the file's history on the repository", what)
	}
	return nil
}
