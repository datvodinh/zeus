package forge

import (
	"context"
	"errors"
	"net/http"
	"strings"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/common/wire"
)

// asked is the pull request an app's request names, when it is one of the project's.
func (s *Service) asked(ctx context.Context, project, repo string, number int32) (key, error) {
	k := key{project, repoName(repo), int(number)}
	if k.repo == "" || k.number <= 0 || !s.ours(ctx, k) {
		return k, wire.Errf("not_found", "no such pull request in this project")
	}
	return k, nil
}

// Get asks GitHub for one pull request now.
func (s *Service) Get(ctx context.Context, p *pb.PrGet) (*pb.PullRequest, error) {
	k, err := s.asked(ctx, p.Project, p.Repo, p.Number)
	if err != nil {
		return nil, err
	}
	return s.now(ctx, k)
}

// now is the pull request as GitHub has it, followed from here on.
func (s *Service) now(ctx context.Context, k key) (*pb.PullRequest, error) {
	if err := s.q.AddPullRequest(ctx, store.AddPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)}); err != nil {
		return nil, err
	}
	return s.refresh(ctx, k)
}

// maxPatch is the longest patch of one file sent to an app.
const maxPatch = 400 << 10

// Files is a page of a pull request's files with their patches, read from GitHub and stored nowhere.
func (s *Service) Files(ctx context.Context, p *pb.PrFiles) (*pb.ChangedFiles, error) {
	k, err := s.asked(ctx, p.Project, p.Repo, p.Number)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(ctx, k.repo)
	if err != nil {
		return nil, unavailable(err)
	}
	page := max(int(p.Page), 1)
	fs, err := r.Files(ctx, k.number, page)
	if err != nil {
		return nil, unavailable(err)
	}
	out := &pb.ChangedFiles{Repo: k.repo}
	for i := range fs {
		f := &fs[i]
		cf := &pb.ChangedFile{Path: f.Path, OldPath: f.OldPath, Status: fileStatus(f.Status), Additions: f.Additions, Deletions: f.Deletions}
		cf.Patch, cf.Truncated = clip(f.Patch)
		if f.Patch == "" {
			// GitHub sends no patch for a binary file (no lines changed) and for one that is too large.
			cf.Truncated = f.Changes > 0
			cf.Binary = f.Changes == 0 && f.Status != "renamed"
		}
		out.Files = append(out.Files, cf)
	}
	if len(fs) == github.FilesPage {
		out.NextPage = int32(page + 1)
	}
	return out, nil
}

func fileStatus(s string) string {
	switch s {
	case "added", "copied":
		return "added"
	case "removed", "renamed":
		return s
	default:
		return "modified"
	}
}

// clip cuts a patch over the limit at a line end.
func clip(patch string) (string, bool) {
	if len(patch) <= maxPatch {
		return patch, false
	}
	cut := patch[:maxPatch]
	if i := strings.LastIndexByte(cut, '\n'); i > 0 {
		cut = cut[:i]
	}
	return cut, true
}

// Checks lists the checks on a pull request's head, the failed ones first.
func (s *Service) Checks(ctx context.Context, p *pb.PrChecks) (*pb.CheckRuns, error) {
	k, err := s.asked(ctx, p.Project, p.Repo, p.Number)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(ctx, k.repo)
	if err != nil {
		return nil, unavailable(err)
	}
	gp, err := r.Pull(ctx, k.number)
	if err != nil {
		return nil, unavailable(err)
	}
	cs, err := s.checks(ctx, k.repo, gp.Head.SHA)
	if errors.Is(err, errDenied) {
		return &pb.CheckRuns{Denied: true}, nil
	}
	if err != nil {
		return nil, unavailable(err)
	}
	sortChecks(cs)
	out := &pb.CheckRuns{}
	for _, c := range cs {
		out.Checks = append(out.Checks, &pb.CheckRun{Name: c.Name, State: c.State, Detail: c.Detail, Url: c.URL})
	}
	return out, nil
}

func refused(reason, format string, args ...any) error {
	e := wire.Errf("conflict", format, args...)
	e.Reason = reason
	return e
}

// Merge merges a pull request for the person in the app, whose own question is the confirmation.
func (s *Service) Merge(ctx context.Context, who auth.Identity, p *pb.PrMerge) (*pb.PullRequest, error) {
	k, err := s.asked(ctx, p.Project, p.Repo, p.Number)
	if err != nil {
		return nil, err
	}
	pr, err := s.q.GetProject(ctx, k.project)
	if err != nil {
		return nil, wire.Errf("not_found", "no such project")
	}
	if pr.Env == "prod" && !s.host.SteppedUp(ctx, who) {
		return nil, &wire.Error{Code: "forbidden", Message: "confirm with your passkey to merge on production", Reason: "passkey"}
	}
	now, err := s.now(ctx, k)
	if err != nil {
		return nil, err
	}
	switch {
	case now.State != "open":
		return nil, refused("not_open", "#%d is %s", k.number, now.State)
	case p.HeadSha != "" && p.HeadSha != now.HeadSha:
		return nil, refused("head_moved", "#%d changed since you opened it", k.number)
	case now.Checks == "failed":
		return nil, refused("checks_failed", "A check on #%d failed", k.number)
	case now.Checks == "running":
		return nil, refused("checks_running", "Checks on #%d are still running", k.number)
	}
	mctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	r, err := s.repo(mctx, k.repo)
	if err != nil {
		return nil, unavailable(err)
	}
	if err := r.Merge(mctx, k.number, now.HeadSha); err != nil {
		if ge, ok := errors.AsType[*github.Error](err); ok {
			s.host.Audit(ctx, who.UserID, "pr.merge_refused", map[string]any{"project": k.project, "repo": k.repo, "number": k.number, "why": ge.Message})
			switch ge.Status {
			case http.StatusConflict:
				return nil, refused("head_moved", "#%d changed since you opened it", k.number)
			case http.StatusMethodNotAllowed, http.StatusUnprocessableEntity, http.StatusForbidden:
				return nil, refused("blocked", "GitHub refused: %s", ge.Message)
			}
		}
		return nil, unavailable(err)
	}
	s.host.Audit(ctx, who.UserID, "pr.merge", map[string]any{"project": k.project, "repo": k.repo, "number": k.number, "head": now.HeadSha, "base": now.Base, "checks": now.Checks})
	return s.refresh(ctx, k)
}
