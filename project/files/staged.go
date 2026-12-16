package files

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/project/assets"
	"example.com/app/shared/common/bucketpath"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// A run's file for the project's assets waits in its computer's staging folder in the bucket, the only place that
// computer's keys write. Its proposal names it ("staged:<key>"); accepting it has the broker copy it into the
// project's folder, checked against the hash the run proposed, and nothing else ever writes there for a run.

const stagedBlob = "staged:"

func stagedKey(blobID string) (string, bool) { return strings.CutPrefix(blobID, stagedBlob) }

func inStaging(blobID string) bool { return strings.HasPrefix(blobID, stagedBlob) }

// dropProposed removes what a closed proposal kept: a sealed blob, or a file waiting in a staging folder.
func (s *Service) dropProposed(ctx context.Context, blobID string) {
	if key, ok := stagedKey(blobID); ok {
		if s.assets != nil {
			_ = s.assets.Unstage(ctx, key)
		}
		return
	}
	s.dropBytes(blobID)
}

// RunStaged: POST /v1/files/{run}/staged?path=&key=&sha256=&size=[&base_sha256=], a file the run left in its staging
// folder, which its computer put in its staging folder in the bucket at turn end. It is a proposal for the
// project's assets, made from the content the project has at path when it arrives unless base_sha256 names one.
func (s *Service) RunStaged(w http.ResponseWriter, r *http.Request) {
	run, t, ok := s.fileRun(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	p, err := cleanFilePath(q.Get("path"), true)
	if err != nil {
		httpErr(w, err)
		return
	}
	size, err := strconv.ParseInt(q.Get("size"), 10, 64)
	sum := q.Get("sha256")
	st, staged := bucketpath.ParseStaged(q.Get("key"))
	if err != nil || size < 0 || !staged || st.SHA256 != sum || st.Machine != pgval.Text(run.MachineID) || st.Project != t.ProjectID ||
		st.Thread != t.ID || st.Path != p {
		http.Error(w, "key is where this run's computer staged path for its thread, with the file's sha256 and size", http.StatusBadRequest)
		return
	}
	if s.assets == nil || !s.hasRepository(r.Context(), t.ProjectID) {
		http.Error(w, "this project keeps no bucket folder: it needs a repository and the broker a bucket", http.StatusServiceUnavailable)
		return
	}
	base, from := int32(0), ""
	if cur, err := s.q.GetFile(r.Context(), store.GetFileParams{ProjectID: t.ProjectID, Path: p}); err == nil {
		base, from = cur.Version, cur.Sha256
	}
	if want, ok := q["base_sha256"]; ok && want[0] != from && (want[0] != "none" || from != "") {
		http.Error(w, p+" changed in the project since the run read it", http.StatusConflict)
		return
	}
	out, err := s.proposeStaged(r.Context(), run, t, p, q.Get("key"), sum, size, base, from)
	if err != nil {
		httpErr(w, err)
		return
	}
	s.host.Audit(r.Context(), pgval.Text(run.MachineID), "file.propose", map[string]any{"thread": t.ID, "path": p, "id": out["id"], "staged": true})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// proposeStaged keeps a staged file as its thread's proposal for p, made from the version base (content from). A
// later one replaces it; bytes the project already has withdraw it.
func (s *Service) proposeStaged(ctx context.Context, run store.Run, t store.Thread, p, key, sum string, size int64, base int32, from string) (map[string]any, error) {
	blobID := stagedBlob + key
	open, err := s.q.OpenFileProposal(ctx, store.OpenFileProposalParams{ProjectID: t.ProjectID, ThreadID: t.ID, Path: p})
	hasOpen := err == nil
	if from == sum {
		if hasOpen {
			s.closeProposal(ctx, open, "withdrawn", "")
		}
		_ = s.assets.Unstage(ctx, key)
		return map[string]any{"path": p, "version": base, "sha256": sum, "conflict": false}, nil
	}
	var fp store.FileProposal
	switch {
	case hasOpen && open.Blob == blobID && open.Sha256 == sum:
		return proposedAnswer(open), nil
	case hasOpen:
		fp, err = s.q.ReplaceFileProposal(ctx, store.ReplaceFileProposalParams{
			ID: open.ID, RunID: run.ID, MachineID: pgval.Text(run.MachineID), Blob: blobID, Sha256: sum, Size: size,
		})
		if err == nil && open.Blob != blobID {
			s.dropProposed(ctx, open.Blob)
		}
	default:
		if n, err := s.q.FileProposals(ctx, t.ProjectID); err == nil && len(n) >= proposalsMax {
			return nil, wire.Errf("too_big", "the project has %d proposals waiting for the coordinator; try again once it has decided some", len(n))
		}
		fp, err = s.q.InsertFileProposal(ctx, store.InsertFileProposalParams{
			ID: ids.New("fp"), ProjectID: t.ProjectID, ThreadID: t.ID, RunID: run.ID, MachineID: pgval.Text(run.MachineID),
			Path: p, BaseVersion: base, BaseSha256: from, Blob: blobID, Sha256: sum, Size: size,
		})
	}
	if err != nil {
		return nil, err
	}
	return proposedAnswer(fp), nil
}

// acceptStaged has the broker copy the staged file into the project's folder, when the file is still what the
// proposal was made from, and points the row and its reference file at it. A file that moved on, or staged bytes
// that changed, write nothing.
func (s *Service) acceptStaged(ctx context.Context, fp store.FileProposal, key string) (map[string]any, error) {
	out := map[string]any{"id": fp.ID, "path": fp.Path}
	if s.assets == nil {
		return nil, wire.Errf("unavailable", "this broker has no bucket for %s", fp.Path)
	}
	cur, cerr := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path})
	err := errStale
	var f store.ProjectFile
	if onItsBase(fp, cur, cerr == nil) {
		f, err = s.landStaged(ctx, fp, key, cur, cerr == nil)
	}
	switch {
	case errors.Is(err, errStale), errors.Is(err, assets.ErrStale):
		s.closeProposal(ctx, fp, "stale", "")
		out["status"] = "stale"
		why := fp.Path + " is not the version this was made from any more"
		if errors.Is(err, assets.ErrStale) {
			why = "the staged file is gone or changed since it was proposed"
		}
		out["note"] = "Nothing was written: " + why + ". Tell the thread if it is still wanted."
		return out, nil
	case err != nil:
		return nil, err
	}
	s.closeProposal(ctx, fp, "accepted", "")
	out["status"], out["version"] = "accepted", f.Version
	return out, nil
}

// landStaged copies the staged file in through the broker and writes the row over cur (has) as writeFile does for
// an asset, then the reference file.
func (s *Service) landStaged(ctx context.Context, fp store.FileProposal, key string, cur store.ProjectFile, has bool) (store.ProjectFile, error) {
	if used, err := s.q.ProjectFilesSize(ctx, fp.ProjectID); err == nil && used >= projectFileMax {
		return store.ProjectFile{}, wire.Errf("too_big", "the project's files are over %s", sizeWord(projectFileMax))
	}
	n, err := s.assets.Promote(ctx, fp.ProjectID, key, fp.Path, fp.Sha256)
	if err != nil {
		return store.ProjectFile{}, err
	}
	id, verb, change := assetBlob+fp.Sha256, "Add", "created"
	var f store.ProjectFile
	if has {
		verb, change = "Update", "updated"
		f, err = s.q.UpdateFile(ctx, store.UpdateFileParams{ProjectID: fp.ProjectID, Path: fp.Path, Version: cur.Version, Blob: id, Sha256: fp.Sha256, Size: n, Actor: "thread", ThreadID: fp.ThreadID})
	} else {
		f, err = s.q.InsertFile(ctx, store.InsertFileParams{ProjectID: fp.ProjectID, Path: fp.Path, Blob: id, Sha256: fp.Sha256, Size: n, Actor: "thread", ThreadID: fp.ThreadID})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		// Written meanwhile: the copy just made counts only if the row came to name the same bytes.
		if now, gerr := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path}); gerr == nil && now.Sha256 == fp.Sha256 {
			return now, nil
		}
		return f, errStale
	}
	if err != nil {
		return f, err
	}
	if has && inGit(cur.Blob) {
		_ = s.git.Delete(ctx, fp.ProjectID, GitFolder+fp.Path, "Move "+fp.Path+" to the bucket")
	} else if has && !inAssets(cur.Blob) {
		s.dropBytes(cur.Blob)
	}
	if err := s.writeRef(ctx, fp.ProjectID, fp.Path, fp.Sha256, n, verb); err != nil {
		s.host.Audit(ctx, "thread", "file.git_failed", map[string]any{"path": fp.Path, "error": err.Error()})
	}
	s.fileChanged(ctx, f, change, "")
	return f, nil
}
