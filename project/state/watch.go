package state

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

// Import takes a change a person kept into its feature's records: body is the file as the branch has it, found false
// when the change removed it, by the person who kept it.
type Import func(ctx context.Context, project, path string, body []byte, found bool, by string) error

// Importer has kept changes to files under prefix taken in by f; the longest prefix that fits a path wins. A file no
// importer takes is kept as it is.
func (s *Service) Importer(prefix string, f Import) { s.imports[prefix] = f }

func (s *Service) importer(p string) Import {
	best := ""
	for prefix := range s.imports {
		if strings.HasPrefix(p, prefix) && len(prefix) > len(best) {
			best = prefix
		}
	}
	return s.imports[best]
}

// adopted says whether the writer took the project's branch as it was, for the repository it has now.
func (s *Service) adopted(ctx context.Context, pr store.Project) bool {
	h, err := s.q.GetStateHead(ctx, pr.ID)
	return err == nil && h.Repository == pr.Repository
}

// adopt takes .zeus/ at the head of the branch as the writer's own, once a repository: a project from before the
// writer kept what it made, or one that changed its repository, starts from what the branch has.
func (s *Service) adopt(ctx context.Context, pr store.Project, r seam.Repo) error {
	if s.adopted(ctx, pr) {
		return nil
	}
	head, err := r.ListFiles(ctx, stategit.IntegrationBranch, stategit.Folder+"/")
	if err != nil {
		return err
	}
	if err := s.q.ForgetKnownStateFiles(ctx, pr.ID); err != nil {
		return err
	}
	if err := s.q.DropStateHolds(ctx, pr.ID); err != nil {
		return err
	}
	for p, sha := range head {
		if err := s.q.SetKnownStateFile(ctx, store.SetKnownStateFileParams{ProjectID: pr.ID, Path: p, Sha: sha}); err != nil {
			return err
		}
	}
	s.log.Info("the writer took the branch as it is", "project", pr.ID, "repository", pr.Repository, "files", len(head))
	return s.q.SetStateHead(ctx, store.SetStateHeadParams{ProjectID: pr.ID, Repository: pr.Repository})
}

// view is what the writer made at each path and the paths held for a person.
func (s *Service) view(ctx context.Context, project string) (map[string]string, map[string]bool, error) {
	rows, err := s.q.KnownStateFiles(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	known := make(map[string]string, len(rows))
	for _, r := range rows {
		known[r.Path] = r.Sha
	}
	holds, err := s.q.OpenStateHolds(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	held := make(map[string]bool, len(holds))
	for _, h := range holds {
		held[h.Path] = true
	}
	return known, held, nil
}

// Watch compares the project's .zeus/ at the head of its integration branch with what the writer made there, and
// holds every difference it did not make.
func (s *Service) Watch(ctx context.Context, project string) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return err
	}
	if pr.Repository == "" {
		return ErrNoRepository
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	r, err := s.host.Repo(ctx, pr.Repository)
	if err != nil {
		return err
	}
	return s.watch(ctx, pr, r)
}

func (s *Service) watch(ctx context.Context, pr store.Project, r seam.Repo) error {
	if err := s.adopt(ctx, pr, r); err != nil {
		return err
	}
	head, err := r.ListFiles(ctx, stategit.IntegrationBranch, stategit.Folder+"/")
	if err != nil {
		return err
	}
	known, held, err := s.view(ctx, pr.ID)
	if err != nil {
		return err
	}
	rows, err := s.q.PendingStateChanges(ctx, pr.ID)
	if err != nil {
		return err
	}
	waiting := map[string]store.StateChange{}
	for _, c := range rows {
		waiting[c.Path] = c
	}
	paths := make([]string, 0, len(head)+len(known))
	for p := range head {
		paths = append(paths, p)
	}
	for p := range known {
		if _, there := head[p]; !there {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	s.expire(ctx, pr.ID)
	var fresh []store.StateHold
	for _, p := range paths {
		now, was := head[p], known[p]
		if now == was || held[p] {
			continue
		}
		if c, ok := waiting[p]; ok && ours(c, now) {
			// The writer's own commit, whose answer it never got.
			s.made(ctx, pr.ID, p, now)
			if shaOf(c) == orNoFile(now) {
				_ = s.q.DoneStateChange(ctx, store.DoneStateChangeParams{ID: c.ID, Version: c.Version})
			}
			continue
		}
		h, err := s.q.InsertStateHold(ctx, store.InsertStateHoldParams{ID: ids.New("hold"), ProjectID: pr.ID, Path: p, HeadSha: now, KnownSha: was})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		fresh = append(fresh, h)
	}
	return s.ask(ctx, pr.ID, fresh)
}

// ours says whether the branch's version of a file is one the writer sent for c.
func ours(c store.StateChange, now string) bool {
	now = orNoFile(now)
	return now == shaOf(c) || (c.Pushing != "" && now == c.Pushing)
}

func orNoFile(sha string) string {
	if sha == "" {
		return seam.NoFile
	}
	return sha
}

// ask hands the new holds, and any earlier one nobody was asked about, to their folder's reviewer, and puts the rest
// in front of a person as one card.
func (s *Service) ask(ctx context.Context, project string, fresh []store.StateHold) error {
	if open, err := s.q.OpenStateHolds(ctx, project); err == nil {
		for _, h := range open {
			if h.Status == "open" && h.ApprovalID == "" && !slices.ContainsFunc(fresh, func(f store.StateHold) bool { return f.ID == h.ID }) {
				fresh = append(fresh, h)
			}
		}
	}
	fresh, err := s.toCoordinator(ctx, project, fresh)
	if err != nil || len(fresh) == 0 {
		return err
	}
	id, err := s.host.Hold(ctx, project, fresh)
	if err != nil {
		return err
	}
	s.log.Info("changes the writer did not make are held", "project", project, "files", len(fresh), "approval", id)
	return s.q.SetStateHoldsApproval(ctx, store.SetStateHoldsApprovalParams{ApprovalID: id, Ids: idsOf(fresh)})
}

// Decide is a person's answer to a card of held changes: keep takes them into the records, otherwise the writer
// puts back what it had. by is who decided.
func (s *Service) Decide(ctx context.Context, approval string, keep bool, by string) {
	holds, err := s.q.HoldsOfApproval(ctx, approval)
	if err != nil {
		return
	}
	status := "put"
	if keep {
		status = "keep"
	}
	for _, h := range holds {
		_, _ = s.q.DecideStateHold(ctx, store.DecideStateHoldParams{ID: h.ID, Status: status, DecidedBy: by})
	}
	s.Kick()
}

// applyDecisions does what people decided about a project's held changes. A git host that cannot be reached leaves
// a decision for the next pass.
func (s *Service) applyDecisions(ctx context.Context, project string) error {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return err
	}
	holds, err := s.q.OpenStateHolds(ctx, project)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	var r seam.Repo
	for _, h := range holds {
		if h.Status != "keep" && h.Status != "put" {
			continue
		}
		if r == nil {
			if r, err = s.host.Repo(ctx, pr.Repository); err != nil {
				return err
			}
		}
		if err := s.apply(ctx, pr, r, h); err != nil {
			return err
		}
	}
	s.host.Changed(ctx, project)
	return nil
}

func (s *Service) apply(ctx context.Context, pr store.Project, r seam.Repo, h store.StateHold) error {
	keep := h.Status == "keep"
	if keep {
		var body []byte
		if h.HeadSha != "" {
			var err error
			if body, err = r.Blob(ctx, h.HeadSha); err != nil {
				return err
			}
		}
		if imp := s.importer(h.Path); imp != nil {
			if err := imp(ctx, pr.ID, h.Path, body, h.HeadSha != "", h.DecidedBy); err != nil {
				// The person kept it: the branch has it, though the records could not take it in.
				s.log.Warn("a kept change not taken into the records", "project", pr.ID, "path", h.Path, "err", err)
			}
		}
		// What waited for the file was made before the change the person kept.
		_ = s.q.DropStateChange(ctx, store.DropStateChangeParams{ProjectID: pr.ID, Path: h.Path})
	} else if _, err := s.q.PendingStateChange(ctx, store.PendingStateChangeParams{ProjectID: pr.ID, Path: h.Path}); errors.Is(err, pgx.ErrNoRows) {
		// Nothing newer waits for the file: the writer restores the version it had.
		c := store.PutStateChangeParams{ProjectID: pr.ID, Path: h.Path, Deleted: h.KnownSha == "", Body: []byte{}, Message: "Put back " + h.Path + ": a change not made here was not kept"}
		if h.KnownSha != "" {
			if c.Body, err = r.Blob(ctx, h.KnownSha); err != nil {
				return err
			}
		}
		if err := s.q.PutStateChange(ctx, c); err != nil {
			return err
		}
	}
	s.made(ctx, pr.ID, h.Path, h.HeadSha)
	final := "put_back"
	if keep {
		final = "kept"
	}
	if err := s.q.FinishStateHold(ctx, store.FinishStateHoldParams{ID: h.ID, Status: final}); err != nil {
		return err
	}
	s.log.Info("a held change is done", "project", pr.ID, "path", h.Path, "as", final)
	s.Kick()
	return nil
}
