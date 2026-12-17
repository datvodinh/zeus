package artifacts

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/text"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
)

const (
	// pendingMax is the proposals one artifact keeps waiting for the coordinator.
	pendingMax = 5
	// diffMax is the entry's diff a review shows, in bytes.
	diffMax = 8 << 10
)

// Propose keeps a version that another thread than the artifact's own published, its files sealed, and tells the
// coordinator, whose artifact_review accepts it as the next version or rejects it. The coordinator decides and
// never writes (D5): the version is the thread's.
func (s *Service) Propose(ctx context.Context, p Publish) (store.ArtifactProposal, error) {
	var none store.ArtifactProposal
	entryPath, err := check(&p)
	if err != nil {
		return none, err
	}
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: p.Project, Name: p.Name})
	if err != nil {
		return none, notFound(err, "the project has no artifact "+p.Name)
	}
	if p.Base != a.Version {
		return none, s.stale(ctx, a, p.Base)
	}
	if n, err := s.q.PendingArtifactProposals(ctx, store.PendingArtifactProposalsParams{ProjectID: p.Project, Name: p.Name}); err == nil && n >= pendingMax {
		return none, wire.Errf("too_many", "%s has %d proposals waiting for the coordinator: wait for its answer", a.Name, n)
	}
	if err := s.room(ctx, p); err != nil {
		return none, err
	}
	if p.Title == "" {
		p.Title = a.Title
	}
	files, err := s.seal(p.Project, p.Files)
	if err != nil {
		return none, err
	}
	raw, _ := json.Marshal(files)
	pr, err := s.q.InsertArtifactProposal(ctx, store.InsertArtifactProposalParams{
		ID: ids.New("apr"), ProjectID: p.Project, Name: a.Name, Base: p.Base, Kind: p.Kind, Title: p.Title, Note: p.Note,
		Entry: entryPath, Files: raw, Size: artifact.Size(p.Files), Excerpt: excerptOf(p.Kind, entryPath, p.Files),
		ThreadID: p.Thread, RunID: p.Run, Actor: p.Actor,
	})
	if err != nil {
		return none, err
	}
	note := pr.Note
	if note == "" {
		note = "no note"
	}
	msg := fmt.Sprintf("Thread %q proposes v%d of %q (%s), which %s made: %s. Look at it with artifact_review proposal=%s action=show, then accept or reject it.",
		p.ThreadTitle, a.Version+1, a.Title, a.Name, s.threadName(ctx, a.ThreadID), note, pr.ID)
	s.host.Wake(ctx, p.Project, "artifact.proposal", s.host.Envelope("artifact.proposal", pr.ID, "thread", "peer", p.ThreadTitle, msg))
	s.host.Audit(ctx, p.Actor, "artifact.propose", map[string]any{"project": p.Project, "name": a.Name, "proposal": pr.ID, "thread": p.Thread})
	return pr, nil
}

func (s *Service) threadName(ctx context.Context, id string) string {
	if t, err := s.q.GetThread(ctx, id); err == nil {
		return fmt.Sprintf("thread %q", t.Title)
	}
	return "another thread"
}

// Review answers the coordinator's artifact_review: show what a proposal changes, accept it as the next version
// while its base is live, or reject it with a note. The thread that proposed it is told either way.
func (s *Service) Review(ctx context.Context, project string, args map[string]any) (map[string]any, error) {
	str := func(k string) string { v, _ := args[k].(string); return strings.TrimSpace(v) }
	pr, err := s.q.GetArtifactProposal(ctx, str("proposal"))
	if err != nil || pr.ProjectID != project {
		return nil, wire.Errf("not_found", "no proposal %q in this project", str("proposal"))
	}
	action := str("action")
	if action != "show" && pr.State != "pending" {
		return nil, bad("%s was already %s", pr.ID, pr.State)
	}
	switch action {
	case "show":
		return s.show(ctx, pr)
	case "accept":
		return s.accept(ctx, pr)
	case "reject":
		note := text.OneLine(str("note"), artifact.MaxNote)
		if note == "" {
			return nil, bad("reject: note says why, for the thread that proposed it")
		}
		if _, err := s.q.DecideArtifactProposal(ctx, store.DecideArtifactProposalParams{ID: pr.ID, State: "rejected", Reason: note}); err != nil {
			return nil, bad("%s was decided meanwhile", pr.ID)
		}
		s.host.Deliver(ctx, pr.ThreadID, fmt.Sprintf("The coordinator rejected your proposal %s for the artifact %s: %s", pr.ID, pr.Name, note), "system", false)
		return map[string]any{"proposal": pr.ID, "status": "rejected"}, nil
	}
	return nil, bad("action is show, accept or reject")
}

// show is what a proposal changes against the live version: the files added, changed and removed, and the
// entry's diff when it is text.
func (s *Service) show(ctx context.Context, pr store.ArtifactProposal) (map[string]any, error) {
	live, err := s.Version(ctx, pr.ProjectID, pr.Name, 0)
	if err != nil {
		return nil, err
	}
	was := map[string]entry{}
	for _, e := range entries(live.Files) {
		was[e.Path] = e
	}
	var added, changed, removed []string
	for _, e := range entries(pr.Files) {
		old, ok := was[e.Path]
		switch {
		case !ok:
			added = append(added, e.Path)
		case old.Sha256 != e.Sha256:
			changed = append(changed, e.Path)
		}
		delete(was, e.Path)
	}
	for p := range was {
		removed = append(removed, p)
	}
	out := map[string]any{
		"proposal": pr.ID, "artifact": pr.Name, "title": pr.Title, "kind": pr.Kind, "state": pr.State, "note": pr.Note,
		"by": s.threadName(ctx, pr.ThreadID), "live": live.Version, "base": pr.Base, "stale": pr.Base != live.Version,
		"added": added, "changed": changed, "removed": removed,
	}
	if d := s.entryDiff(pr, live); d != "" {
		out["entry_diff"] = d
	}
	return out, nil
}

func (s *Service) entryDiff(pr store.ArtifactProposal, live store.ArtifactVersion) string {
	var after entry
	for _, e := range entries(pr.Files) {
		if e.Path == pr.Entry {
			after = e
		}
	}
	before, err := entryOf(live, pr.Entry)
	if err != nil {
		before = entry{}
	}
	if after.Sha256 == before.Sha256 {
		return ""
	}
	a, _ := s.bytesOf(pr.ProjectID, after)
	b := []byte{}
	if before.Sha256 != "" {
		b, _ = s.bytesOf(pr.ProjectID, before)
	}
	if !utf8.Valid(a) || !utf8.Valid(b) {
		return ""
	}
	d, ok := text.LineDiff(string(b), string(a))
	if !ok {
		return "(too long to compare here)"
	}
	if len(d) > diffMax {
		d = strings.ToValidUTF8(d[:diffMax], "") + "\n(cut)"
	}
	return d
}

// accept makes a proposal the next version, as the thread that proposed it made it; one whose base is no longer
// live is rejected as stale, and its thread asked to make the change again on the live version.
func (s *Service) accept(ctx context.Context, pr store.ArtifactProposal) (map[string]any, error) {
	a, err := s.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: pr.ProjectID, Name: pr.Name})
	if err != nil {
		return nil, notFound(err, "the project has no artifact "+pr.Name)
	}
	if pr.Base != a.Version {
		why := fmt.Sprintf("stale: it was made on v%d and v%d is live", pr.Base, a.Version)
		if _, err := s.q.DecideArtifactProposal(ctx, store.DecideArtifactProposalParams{ID: pr.ID, State: "rejected", Reason: why}); err == nil {
			s.host.Deliver(ctx, pr.ThreadID, fmt.Sprintf("Your proposal %s for the artifact %s is %s: artifact_get it, make your change on v%d and publish again.", pr.ID, pr.Name, why, a.Version), "system", false)
		}
		return map[string]any{"proposal": pr.ID, "status": "stale", "live": a.Version, "base": pr.Base}, nil
	}
	v := store.ArtifactVersion{ProjectID: pr.ProjectID, Name: pr.Name, Files: pr.Files}
	files, err := s.Files(pr.ProjectID, v)
	if err != nil {
		return nil, err
	}
	t, _ := s.q.GetThread(ctx, pr.ThreadID)
	p := Publish{
		Project: pr.ProjectID, Thread: pr.ThreadID, ThreadTitle: t.Title, Run: pr.RunID, Actor: pr.Actor, Name: pr.Name,
		Kind: pr.Kind, Title: pr.Title, Note: pr.Note, Base: pr.Base, Files: files,
	}
	row, nv, err := s.keep(ctx, p, pr.Entry, entries(pr.Files), pr.Excerpt)
	if err != nil {
		return nil, err
	}
	if _, err := s.q.DecideArtifactProposal(ctx, store.DecideArtifactProposalParams{ID: pr.ID, State: "accepted", Version: nv.Version}); err != nil {
		return nil, err
	}
	prev, _ := s.q.GetArtifactVersion(ctx, store.GetArtifactVersionParams{ProjectID: pr.ProjectID, Name: pr.Name, Version: pr.Base})
	out := PB(liveRow(row, nv), s.threadTitle(ctx, row.ThreadID))
	s.mirror(ctx, out, files, entries(prev.Files))
	s.announce(ctx, out, true)
	s.host.Deliver(ctx, pr.ThreadID, fmt.Sprintf("The coordinator accepted your proposal %s: it is v%d of %s.", pr.ID, nv.Version, pr.Name), "system", false)
	s.host.Audit(ctx, "coordinator", "artifact.accept", map[string]any{"project": pr.ProjectID, "name": pr.Name, "proposal": pr.ID, "version": nv.Version})
	return map[string]any{"proposal": pr.ID, "status": "accepted", "version": nv.Version}, nil
}
