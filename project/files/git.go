package files

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // git names a blob by its SHA-1; this is that name, not a security check
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"sync"
	"unicode/utf8"

	"example.com/app/project/assets"
	"example.com/app/shared/common/secrets"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

// Text in git (.zeus/files/<path>, through the state writer) has history and review; a binary, a big file or text
// holding a secret is a sealed blob, the last resort (storage.md). A row is the file's index either way, and its
// blob column says where the bytes are: "git:<blob sha>" for git.

const (
	gitMax      = 5 << 20
	gitBlob     = "git:"
	gitCacheMax = 64 << 20
)

// GitFolder is where the project's text files are in its repository.
var GitFolder = stategit.Folder + "/files/"

// Git is the project's integration branch through the state writer.
type Git interface {
	Write(ctx context.Context, project, p string, body []byte, message string) error
	Delete(ctx context.Context, project, p, message string) error
	// Read is the write waiting for its commit, else the branch's head.
	Read(ctx context.Context, project, p string) (body []byte, found bool, err error)
	// Files are the files under prefix at the head, path to blob SHA, and the paths with a write still waiting.
	Files(ctx context.Context, project, prefix string) (files map[string]string, waiting map[string]bool, err error)
}

// ForGit says whether these bytes belong in git: text, under gitMax, and no secret in them.
func ForGit(b []byte) bool {
	return len(b) < gitMax && utf8.Valid(b) && !bytes.ContainsRune(b, 0) && !secrets.Match(b)
}

func inGit(blobID string) bool { return strings.HasPrefix(blobID, gitBlob) }

func gitID(b []byte) string {
	h := sha1.New() //nolint:gosec // see the import
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(b))
	_, _ = h.Write(b)
	return gitBlob + hex.EncodeToString(h.Sum(nil))
}

// hasRepository says whether the project keeps its text files in git.
func (s *Service) hasRepository(ctx context.Context, project string) bool {
	if s.git == nil {
		return false
	}
	pr, err := s.q.GetProject(ctx, project)
	return err == nil && pr.Repository != ""
}

// gitCache keeps file bytes by their git blob name, which never changes for the same bytes: reads and search do not
// go to the git host for a file they have seen.
type gitCache struct {
	mu    sync.Mutex
	m     map[string][]byte
	order []string
	size  int
}

func (c *gitCache) get(id string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.m[id]
	return b, ok
}

func (c *gitCache) put(id string, b []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string][]byte{}
	}
	if _, ok := c.m[id]; ok || len(b) > gitCacheMax/4 {
		return
	}
	c.m[id], c.order, c.size = b, append(c.order, id), c.size+len(b)
	for c.size > gitCacheMax && len(c.order) > 0 {
		old := c.order[0]
		c.order = c.order[1:]
		c.size -= len(c.m[old])
		delete(c.m, old)
	}
}

// bytesOf are the bytes of a stored file, from git or the bucket.
func (s *Service) bytesOf(ctx context.Context, f store.ProjectFile) ([]byte, error) {
	if inAssets(f.Blob) {
		return s.assetBytes(ctx, f)
	}
	if !inGit(f.Blob) {
		var buf bytes.Buffer
		err := s.blobs.Get(f.ProjectID, f.Blob, &buf)
		return buf.Bytes(), err
	}
	if b, ok := s.cache.get(f.Blob); ok {
		return b, nil
	}
	b, found, err := s.git.Read(ctx, f.ProjectID, GitFolder+f.Path)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, wire.Errf("not_found", "%s is not on the project's integration branch", f.Path)
	}
	if gitID(b) == f.Blob {
		s.cache.put(f.Blob, b)
	}
	return b, nil
}

// dropBytes removes a sealed file's bytes from the bucket; git keeps its history, so a git file has nothing to drop
// here, and an asset goes with dropAsset.
func (s *Service) dropBytes(id string) {
	if sealed(id) {
		_ = s.blobs.Delete(id)
	}
}

// Sync makes each project's files follow .zeus/files/ at its integration branch's head, so what a thread's pull
// request merged is what the apps and the next runs see, then moves text files still in the bucket into git.
func (s *Service) Sync(ctx context.Context) {
	ps, err := s.q.ListProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range ps {
		if p.Repository == "" || s.git == nil {
			continue
		}
		s.readBack(ctx, p.ID)
		if s.assets != nil {
			s.assetsBack(ctx, p.ID)
		}
		s.moveToGit(ctx, p.ID, moveBatch)
	}
}

// moveBatch is how many files one pass moves into git a project, so the first pass after an update stays small.
const moveBatch = 50

// readBack makes the rows follow .zeus/files/ at the integration branch's head.
func (s *Service) readBack(ctx context.Context, project string) {
	head, waiting, err := s.git.Files(ctx, project, GitFolder)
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
	for full, sha := range head {
		p := strings.TrimPrefix(full, GitFolder)
		if a := assets.AssetPath(p); a != "" {
			s.refBack(ctx, project, a, full, rows, waiting[full])
			continue
		}
		id := gitBlob + sha
		cur, ok := rows[p]
		if waiting[full] || (ok && (cur.Blob == id || !inGit(cur.Blob))) || cleanOK(p) != nil {
			continue
		}
		b, found, err := s.git.Read(ctx, project, full)
		if err != nil || !found || gitID(b) != id {
			continue
		}
		s.cache.put(id, b)
		var f store.ProjectFile
		if ok {
			f, err = s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: project, Path: p, Version: cur.Version, Blob: id, Sha256: shaHex(b), Size: int64(len(b)), Actor: "thread"})
		} else {
			f, err = s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: p, Blob: id, Sha256: shaHex(b), Size: int64(len(b)), Actor: "thread"})
		}
		if err == nil {
			s.fileChanged(ctx, f, map[bool]string{true: "updated", false: "created"}[ok], "")
		}
	}
	for p, f := range rows {
		if inAssets(f.Blob) {
			if _, there := head[refFile(p)]; !there && !waiting[refFile(p)] && s.assets != nil {
				// The reference is gone from the branch: so is the asset.
				_ = s.q.DeleteFileRow(ctx, store.DeleteFileRowParams{ProjectID: project, Path: p})
				_ = s.assets.Delete(ctx, project, p)
				s.fileChanged(ctx, f, "deleted", p)
			}
			continue
		}
		if _, there := head[GitFolder+p]; there || !inGit(f.Blob) || waiting[GitFolder+p] {
			continue
		}
		// The file is gone from the branch; git keeps its history.
		_ = s.q.DeleteFileRow(ctx, store.DeleteFileRowParams{ProjectID: project, Path: p})
		s.fileChanged(ctx, f, "deleted", p)
	}
}

// refBack makes the row of the asset at p follow its reference file at the head: a reference a pull request brought
// names an object that is already in the bucket, written through a mount.
func (s *Service) refBack(ctx context.Context, project, p, full string, rows map[string]store.ProjectFile, waiting bool) {
	cur, ok := rows[p]
	if waiting || cleanOK(p) != nil || (ok && !inAssets(cur.Blob)) {
		return
	}
	b, found, err := s.git.Read(ctx, project, full)
	if err != nil || !found {
		return
	}
	ref, err := assets.ParseRef(b)
	if err != nil || ref.Object != p || (ok && cur.Blob == assetBlob+ref.SHA256) {
		return
	}
	var f store.ProjectFile
	if ok {
		f, err = s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: project, Path: p, Version: cur.Version, Blob: assetBlob + ref.SHA256, Sha256: ref.SHA256, Size: ref.Size, Actor: "thread"})
	} else {
		f, err = s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: project, Path: p, Blob: assetBlob + ref.SHA256, Sha256: ref.SHA256, Size: ref.Size, Actor: "thread"})
	}
	if err == nil {
		s.fileChanged(ctx, f, map[bool]string{true: "updated", false: "created"}[ok], "")
	}
}

func cleanOK(p string) error {
	c, err := cleanFilePath(p, true)
	if err == nil && (c != p || strings.HasPrefix(p, trashDir)) {
		return bad("not a project file path")
	}
	return err
}

// moveToGit moves up to n sealed files of the project into git or its bucket folder. Same path, version and content: only
// where the bytes are changes, so no run sees a new version. Recently Deleted and conflict copies stay.
func (s *Service) moveToGit(ctx context.Context, project string, n int) int {
	stored, err := s.q.ListFiles(ctx, project)
	if err != nil {
		return 0
	}
	moved := 0
	for _, f := range stored {
		if moved == n {
			break
		}
		if s.toGit(ctx, f) {
			moved++
		}
	}
	return moved
}

// toGit moves one sealed file's bytes into git when the rule says they belong there, else into the project's bucket
// folder. Kept versions, Recently Deleted and conflict copies are not carried: they stay until upkeep drops them.
func (s *Service) toGit(ctx context.Context, f store.ProjectFile) bool {
	if !sealed(f.Blob) || strings.HasPrefix(f.Path, trashDir) || f.ConflictOf != "" || !s.hasRepository(ctx, f.ProjectID) {
		return false
	}
	if s.assets == nil && f.Size >= gitMax {
		return false
	}
	var buf bytes.Buffer
	if s.blobs.Get(f.ProjectID, f.Blob, &buf) != nil {
		return false
	}
	b := buf.Bytes()
	if !ForGit(b) {
		return s.toAssetsFolder(ctx, f, b)
	}
	id := gitID(b)
	if s.git.Write(ctx, f.ProjectID, GitFolder+f.Path, b, "Move "+path.Base(f.Path)+" from the bucket to git") != nil {
		return false
	}
	if s.q.MoveFileBytes(ctx, store.MoveFileBytesParams{ProjectID: f.ProjectID, Path: f.Path, Blob: f.Blob, ToBlob: id}) != nil {
		return false
	}
	s.cache.put(id, b)
	s.dropBytes(f.Blob)
	return true
}

func (s *Service) toAssetsFolder(ctx context.Context, f store.ProjectFile, b []byte) bool {
	if s.assets == nil {
		return false
	}
	id, err := s.putAsset(ctx, f.ProjectID, f.Path, b, "Move to the bucket folder:")
	if err != nil || s.q.MoveFileBytes(ctx, store.MoveFileBytesParams{ProjectID: f.ProjectID, Path: f.Path, Blob: f.Blob, ToBlob: id}) != nil {
		return false
	}
	s.dropBytes(f.Blob)
	return true
}
