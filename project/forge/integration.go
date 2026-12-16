package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// startIntegration makes the project's integration branch in repo from its default branch, unless it is there.
func (s *Service) startIntegration(ctx context.Context, repo string) error {
	r, err := s.repo(ctx, repo)
	if err != nil {
		return err
	}
	return r.Branch(ctx, stategit.IntegrationBranch)
}

// BaseBranch is the branch a thread working in repo starts from: the integration branch when repo is the project's
// own repository, else nothing (the checkout's HEAD).
func (s *Service) BaseBranch(ctx context.Context, project, repo string) string {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil || pr.Repository == "" || repoName(repo) != pr.Repository {
		return ""
	}
	return stategit.IntegrationBranch
}

// withRepository is the project, refused when it has no repository yet.
func (s *Service) withRepository(ctx context.Context, project string) (store.Project, error) {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return pr, wire.Errf("not_found", "no such project")
	}
	if pr.Repository == "" {
		return pr, wire.Errf("no_repository", "%s has no repository yet: choose one first", pr.Name)
	}
	return pr, nil
}

// Integration is where the project's integration branch stands against its default branch.
func (s *Service) Integration(ctx context.Context, project string) (*pb.Integration, error) {
	pr, err := s.withRepository(ctx, project)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(ctx, pr.Repository)
	if err != nil {
		return nil, unavailable(err)
	}
	base, err := r.DefaultBranch(ctx)
	if err != nil {
		return nil, unavailable(err)
	}
	out := &pb.Integration{Project: pr.ID, Repository: pr.Repository, Branch: stategit.IntegrationBranch, Base: base}
	ahead, err := r.Ahead(ctx, base, stategit.IntegrationBranch)
	if err != nil {
		return nil, unavailable(err)
	}
	out.Ahead = int32(ahead)
	n, err := r.OpenPull(ctx, stategit.IntegrationBranch, base)
	if err != nil {
		return nil, unavailable(err)
	}
	if n > 0 {
		if out.PullRequest, err = s.now(ctx, key{pr.ID, pr.Repository, n}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ProposeIntegration opens the pull request from the integration branch into the default branch, for the person to
// merge with pr.merge. One that is open already is answered as it is.
func (s *Service) ProposeIntegration(ctx context.Context, id who.Identity, project string) (*pb.Integration, error) {
	now, err := s.Integration(ctx, project)
	if err != nil || now.PullRequest != nil {
		return now, err
	}
	if now.Ahead == 0 {
		return nil, wire.Errf("nothing_to_merge", "%s has nothing that %s does not", now.Branch, now.Base)
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(ctx, now.Repository)
	if err != nil {
		return nil, unavailable(err)
	}
	op, err := r.Open(ctx, seam.NewPull{
		Head: now.Branch, Base: now.Base, Title: "Integration into " + now.Base,
		Body: fmt.Sprintf("The %d commits the coordinator merged into %s.", now.Ahead, now.Branch),
	})
	if err != nil {
		return nil, unavailable(err)
	}
	s.host.Audit(ctx, id.UserID, "integration.propose", map[string]any{"project": project, "repo": now.Repository, "number": op.Number})
	if now.PullRequest, err = s.now(ctx, key{project, now.Repository, op.Number}); err != nil {
		return nil, err
	}
	return now, nil
}

// CoordinatorMerge is the coordinator's merge_pull_request tool: it merges a pull request of the project into the
// integration branch without asking anyone. A pull request into any other branch is refused: only a person merges
// into the default branch (pr.merge). A conflict is reported for the thread that owns the branch to resolve.
func (s *Service) CoordinatorMerge(ctx context.Context, project string, argsJSON string) string {
	var a struct {
		Repo   string `json:"repo"`
		Number int    `json:"number"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	answer := func(m map[string]any) string {
		b, _ := json.Marshal(m)
		return string(b)
	}
	no := func(format string, args ...any) string {
		return answer(map[string]any{"ok": false, "error": fmt.Sprintf(format, args...)})
	}
	pr, err := s.withRepository(ctx, project)
	if err != nil {
		return no("%v", err)
	}
	repo := repoName(a.Repo)
	if repo == "" {
		repo = pr.Repository
	}
	k := key{project, repo, a.Number}
	if a.Number <= 0 || !s.ours(ctx, k) {
		return no("no such pull request in this project")
	}
	now, err := s.now(ctx, k)
	if err != nil {
		return no("%v", err)
	}
	switch {
	case repo != pr.Repository || now.Base != stategit.IntegrationBranch:
		s.host.Audit(ctx, "coordinator:"+project, "pr.merge_refused", map[string]any{"repo": repo, "number": a.Number, "base": now.Base})
		return no("#%d merges into %s: you merge only into %s of %s; only the person merges into the default branch", a.Number, now.Base, stategit.IntegrationBranch, pr.Repository)
	case now.State != "open":
		return no("#%d is %s", a.Number, now.State)
	case now.Checks == "failed":
		return no("a check on #%d failed", a.Number)
	}
	mctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(mctx, repo)
	if err != nil {
		return no("%v", err)
	}
	state, err := stateFilesIn(mctx, r, a.Number)
	if err != nil {
		return no("%v", err)
	}
	if len(state) > 0 {
		s.host.Audit(ctx, "coordinator:"+project, "pr.merge_refused", map[string]any{"repo": repo, "number": a.Number, "state_files": state})
		return answer(map[string]any{"ok": false, "state_files": state, "error": fmt.Sprintf(
			"#%d changes %s, the project's memory and files, which change only through proposals: ask the thread that "+
				"opened it (message_thread) to take those changes out of its branch and propose them with memory_propose or "+
				"file_propose, push, then merge it again", a.Number, strings.Join(state, ", "))})
	}
	if err := r.Merge(mctx, a.Number, now.HeadSha); err != nil {
		// GitHub answers 405 for a pull request it cannot merge, a conflict among them.
		if ge, ok := errors.AsType[*seam.GitHubError](err); ok && ge.Status == http.StatusMethodNotAllowed {
			return answer(map[string]any{"ok": false, "conflict": true, "error": fmt.Sprintf(
				"#%d conflicts with %s: ask the thread that opened it (message_thread) to merge %s into its branch, resolve, and push; then merge it again",
				a.Number, stategit.IntegrationBranch, stategit.IntegrationBranch)})
		}
		return no("%v", err)
	}
	s.host.Audit(ctx, "coordinator:"+project, "pr.merge", map[string]any{"repo": repo, "number": a.Number, "head": now.HeadSha, "base": now.Base})
	merged, _ := s.refresh(ctx, k)
	out := map[string]any{"ok": true, "link": link(repo, a.Number)}
	if merged != nil {
		out["state"] = merged.State
	}
	return answer(out)
}
