package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// A run never writes the project's files: what it changes in its synced folder, or offers with file_propose, is a
// proposal naming the version it was made from and that version's content. Accepted (files_review), it lands only while
// the file still has that content, so nothing goes over a version its run never saw, a file deleted and made again too.

var errStale = errors.New("the file changed since the proposal was made from it")

// proposalsMax is how many open proposals a project holds; past it a run's offers are refused until some are decided.
const proposalsMax = 200

// propose keeps what a run offers at p, or its removal, as its thread's proposal. A thread has one open proposal a
// path: a later offer replaces it (offer). An offer of what the project already has withdraws it. It answers as a
// write did, with version 0: a proposal has none.
func (s *Service) propose(ctx context.Context, run store.Run, t store.Thread, p string, base int32, body io.Reader, deleted bool) (map[string]any, error) {
	p, err := cleanFilePath(p, true)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(p, trashDir) {
		return nil, bad("%s holds deleted files; write somewhere else", trashDir)
	}
	var raw []byte
	if !deleted {
		if raw, err = io.ReadAll(io.LimitReader(body, fileMax+1)); err != nil {
			return nil, err
		}
		if len(raw) > fileMax {
			return nil, wire.Errf("too_big", "a file is at most %s", sizeWord(fileMax))
		}
	}
	sum := ""
	if !deleted {
		sum = shaHex(raw)
	}
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: t.ProjectID, Path: p})
	has := err == nil
	open, err := s.q.OpenFileProposal(ctx, store.OpenFileProposalParams{ProjectID: t.ProjectID, ThreadID: t.ID, Path: p})
	hasOpen := err == nil
	if (deleted && !has) || (!deleted && has && cur.Sha256 == sum) {
		if hasOpen {
			s.closeProposal(ctx, open, "withdrawn", "")
		}
		return map[string]any{"path": p, "version": cur.Version, "sha256": cur.Sha256, "conflict": false}, nil
	}
	if hasOpen {
		if open.Deleted == deleted && open.Sha256 == sum {
			return proposedAnswer(open), nil
		}
	} else if n, err := s.q.FileProposals(ctx, t.ProjectID); err == nil && len(n) >= proposalsMax {
		return nil, wire.Errf("too_big", "the project has %d proposals waiting for the coordinator; try again once it has decided some", len(n))
	}
	blobID := ""
	if !deleted {
		blobID = ids.New("fpb")
		if _, err := s.blobs.Put(t.ProjectID, blobID, bytes.NewReader(raw), fileMax); err != nil {
			return nil, err
		}
	}
	from := ""
	if has && cur.Version == base {
		from = cur.Sha256
	}
	var replaces *store.FileProposal
	if hasOpen {
		replaces = &open
	}
	fp, err := s.offer(ctx, replaces, store.InsertFileProposalParams{
		ProjectID: t.ProjectID, ThreadID: t.ID, RunID: run.ID, MachineID: pgval.Text(run.MachineID),
		Path: p, Deleted: deleted, BaseVersion: base, BaseSha256: from, Blob: blobID, Sha256: sum, Size: int64(len(raw)),
	})
	if err != nil {
		s.dropBytes(blobID)
		return nil, err
	}
	return proposedAnswer(fp), nil
}

// offer keeps next under an id of its own, so the coordinator never accepts what it was not shown. The thread's open
// proposal at the path ends as replaced, and next keeps its base, as the thread's copy has shown it since; one
// decided meanwhile stays decided, and next keeps its own base.
func (s *Service) offer(ctx context.Context, open *store.FileProposal, next store.InsertFileProposalParams) (store.FileProposal, error) {
	next.ID = ids.New("fp")
	if open != nil {
		if _, err := s.q.DecideFileProposal(ctx, store.DecideFileProposalParams{ID: open.ID, Status: "replaced", Note: "replaced by " + next.ID}); err == nil {
			next.BaseVersion, next.BaseSha256 = open.BaseVersion, open.BaseSha256
			if open.Blob != next.Blob {
				s.dropProposed(ctx, open.Blob)
			}
		}
	}
	return s.q.InsertFileProposal(ctx, next)
}

// onItsBase says the file is still what the proposal was made from, or already what it proposes.
func onItsBase(fp store.FileProposal, cur store.ProjectFile, has bool) bool {
	switch {
	case !has:
		return !fp.Deleted && fp.BaseVersion == 0 && fp.BaseSha256 == ""
	case !fp.Deleted && cur.Sha256 == fp.Sha256:
		return true
	}
	return fp.BaseSha256 != "" && cur.Sha256 == fp.BaseSha256
}

func proposedAnswer(fp store.FileProposal) map[string]any {
	return map[string]any{"path": fp.Path, "version": 0, "sha256": fp.Sha256, "conflict": false, "proposed": true, "id": fp.ID}
}

// closeProposal ends an open proposal and drops its bytes; a decision already made stays as it is.
func (s *Service) closeProposal(ctx context.Context, fp store.FileProposal, status, note string) {
	if _, err := s.q.DecideFileProposal(ctx, store.DecideFileProposalParams{ID: fp.ID, Status: status, Note: note}); err == nil {
		s.dropProposed(ctx, fp.Blob)
	}
}

// threadProposals are the thread's open proposals by path: its own copy shows them over the project's files.
func (s *Service) threadProposals(ctx context.Context, project, thread string) map[string]store.FileProposal {
	fps, err := s.q.FileProposals(ctx, project)
	if err != nil {
		return nil
	}
	out := map[string]store.FileProposal{}
	for _, fp := range fps {
		if fp.ThreadID == thread {
			out[fp.Path] = fp
		}
	}
	return out
}

// proposedRef is a proposal as its thread's listing shows it: at the version it was made from.
func proposedRef(fp store.FileProposal) fileRef {
	return fileRef{Path: fp.Path, Sha256: fp.Sha256, Size: fp.Size, Version: fp.BaseVersion, By: "thread", Updated: fp.CreatedAt.Time.UTC().Format(time.RFC3339)}
}

// RunProposals are the ids of the open proposals a run made, for the wake its turn's end sends the coordinator.
func (s *Service) RunProposals(ctx context.Context, project, run string) []string {
	fps, err := s.q.FileProposals(ctx, project)
	if err != nil {
		return nil
	}
	var out []string
	for _, fp := range fps {
		if fp.RunID == run {
			out = append(out, fp.ID)
		}
	}
	return out
}

// ProposalsBrief lists the proposals waiting for the coordinator, for its context.
func (s *Service) ProposalsBrief(ctx context.Context, project string) string {
	fps, err := s.q.FileProposals(ctx, project)
	if err != nil || len(fps) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("## Files proposed by threads, waiting for your review (files_review)\n")
	titles := map[string]string{}
	for i, fp := range fps {
		if i == 30 {
			fmt.Fprintf(&sb, "- and %d more\n", len(fps)-i)
			break
		}
		if _, ok := titles[fp.ThreadID]; !ok {
			th, _ := s.q.GetThread(ctx, fp.ThreadID)
			titles[fp.ThreadID] = text.OneLine(th.Title, 60)
		}
		fmt.Fprintf(&sb, "- %s from %q: %s\n", fp.ID, titles[fp.ThreadID], s.proposalLine(ctx, fp))
	}
	return sb.String()
}

// proposalLine says what a proposal changes, and whether the file moved on since it was made.
func (s *Service) proposalLine(ctx context.Context, fp store.FileProposal) string {
	cur, err := s.q.GetFile(ctx, store.GetFileParams{ProjectID: fp.ProjectID, Path: fp.Path})
	var line string
	switch {
	case fp.Deleted:
		line = fmt.Sprintf("delete %s (version %d)", fp.Path, fp.BaseVersion)
	case fp.BaseVersion == 0:
		line = fmt.Sprintf("new %s (%s)", fp.Path, sizeWord(fp.Size))
	default:
		line = fmt.Sprintf("edit %s (%s, from version %d)", fp.Path, sizeWord(fp.Size), fp.BaseVersion)
	}
	switch {
	case onItsBase(fp, cur, err == nil):
	case err == nil:
		line += fmt.Sprintf(", stale: the file is at version %d now", cur.Version)
	default:
		line += ", stale: the file is gone"
	}
	return line
}
