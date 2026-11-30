package forge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/common/wire"
)

var (
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
	jsonOut = protojson.MarshalOptions{}
)

// key is one pull request in a project.
type key struct {
	project, repo string
	number        int
}

// link is how a message names a pull request: the apps draw it as a chip with its state.
func link(repo string, number int) string {
	return fmt.Sprintf("[#%d](pr:%s#%d)", number, repo, number)
}

// askTimeout is how long one question to GitHub may take.
const askTimeout = 30 * time.Second

// track follows a pull request the thread opened or a stream names: its state reaches those streams now and whenever
// it changes.
func (s *Service) track(ctx context.Context, k key, thread string, streams ...string) {
	row, err := s.q.GetPullRequest(ctx, store.GetPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)})
	known := err == nil
	if !known || (thread != "" && row.ThreadID == "") {
		if err := s.q.AddPullRequest(ctx, store.AddPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number), ThreadID: thread}); err != nil {
			s.logger.Error("track pull request", "repo", k.repo, "number", k.number, "err", err)
			return
		}
	}
	var fresh []string
	for _, st := range streams {
		n, err := s.q.AddPullRequestStream(ctx, store.AddPullRequestStreamParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number), Stream: st})
		if err == nil && n > 0 {
			fresh = append(fresh, st)
		}
	}
	if known && row.State != "" {
		for _, st := range fresh {
			s.emit(ctx, st, s.view(ctx, row))
		}
		return
	}
	if _, err := s.refresh(ctx, k); err != nil {
		s.logger.Warn("read pull request", "repo", k.repo, "number", k.number, "err", err)
	}
}

// view is a stored pull request as the apps get it.
func (s *Service) view(ctx context.Context, row store.PullRequest) *pb.PullRequest {
	out := &pb.PullRequest{}
	_ = jsonIn.Unmarshal(row.Body, out)
	out.Project, out.Repo, out.Number, out.CheckedMs = row.ProjectID, row.Repo, row.Number, pgval.Ms(row.CheckedAt)
	out.Thread, out.ThreadTitle = "", ""
	if t, err := s.q.GetThread(ctx, row.ThreadID); err == nil {
		out.Thread, out.ThreadTitle = t.ID, t.Title
	}
	return out
}

// refresh asks GitHub for a pull request, keeps what it said and tells the streams that name it when that changed.
func (s *Service) refresh(ctx context.Context, k key) (*pb.PullRequest, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	row, err := s.q.GetPullRequest(ctx, store.GetPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)})
	if err != nil {
		return nil, wire.Errf("not_found", "no such pull request")
	}
	r, err := s.repo(ctx, k.repo)
	if err != nil {
		return nil, unavailable(err)
	}
	p, err := r.Pull(ctx, k.number)
	if err != nil {
		_ = s.q.TouchPullRequest(ctx, store.TouchPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)})
		return nil, unavailable(err)
	}
	old := s.view(ctx, row)
	now := &pb.PullRequest{
		Repo: k.repo, Number: int32(k.number), State: p.Lifecycle(), Files: p.ChangedFiles, Additions: p.Additions, Deletions: p.Deletions,
		Title: p.Title, Url: p.URL, Head: p.Head.Ref, Base: p.Base.Ref, HeadSha: p.Head.SHA, Checks: old.Checks,
	}
	// A merged or closed pull request's checks no longer change.
	if now.Checks == "" || now.State == "open" || now.State == "draft" || now.HeadSha != old.HeadSha {
		cs, err := s.checks(ctx, k.repo, now.HeadSha)
		if err == nil {
			now.Checks = summary(cs)
		} else if now.Checks == "" {
			now.Checks = "unknown"
		}
	}
	body, err := jsonOut.Marshal(now)
	if err != nil {
		return nil, err
	}
	if err := s.q.SavePullRequest(ctx, store.SavePullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number), State: now.State, Body: body}); err != nil {
		return nil, err
	}
	if row, err = s.q.GetPullRequest(ctx, store.GetPullRequestParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)}); err != nil {
		return nil, err
	}
	out := s.view(ctx, row)
	before := proto.Clone(old).(*pb.PullRequest)
	before.CheckedMs = out.CheckedMs
	if !proto.Equal(before, out) {
		streams, _ := s.q.PullRequestStreams(ctx, store.PullRequestStreamsParams{ProjectID: k.project, Repo: k.repo, Number: int32(k.number)})
		for _, st := range streams {
			s.emit(ctx, st, out)
		}
	}
	return out, nil
}

func (s *Service) emit(ctx context.Context, stream string, p *pb.PullRequest) {
	s.host.Emit(ctx, stream, &pb.StreamEvent{
		Id: fmt.Sprintf("pr:%s#%d", p.Repo, p.Number), Kind: "pr.changed",
		Body: &pb.StreamEvent_PullRequestChanged{PullRequestChanged: &pb.PullRequestChanged{PullRequest: p}},
	})
}

// unavailable is what the app is told when GitHub cannot be asked or refuses.
func unavailable(err error) error {
	var ge *github.Error
	if errors.As(err, &ge) && ge.Status == http.StatusNotFound {
		return wire.Errf("not_found", "GitHub has no such pull request, or this workspace cannot see it")
	}
	return wire.Errf("unavailable", "%s", err.Error())
}

// errDenied: the GitHub App has no permission to read checks.
var errDenied = errors.New("the GitHub App may not read checks")

// deniedFor is how long after a refusal the app's checks permission is asked for again.
const deniedFor = 10 * time.Minute

// checks are the checks on a commit, or errDenied.
func (s *Service) checks(ctx context.Context, repo, sha string) ([]github.Check, error) {
	if s.gh == nil {
		r, err := s.repo(ctx, repo)
		if err != nil {
			return nil, err
		}
		return denied(r.Checks(ctx, sha))
	}
	s.mu.Lock()
	again := time.Since(s.denied[repo]) > deniedFor
	s.mu.Unlock()
	if !again {
		return nil, errDenied
	}
	tok, err := s.gh.ChecksTokenFor(ctx, []string{repo})
	var cs []github.Check
	if err == nil {
		cs, err = github.On(s.apiURL, repo, tok.Value).Checks(ctx, sha)
	}
	if cs, err = denied(cs, err); errors.Is(err, errDenied) {
		s.mu.Lock()
		s.denied[repo] = time.Now()
		s.mu.Unlock()
	}
	return cs, err
}

func denied(cs []github.Check, err error) ([]github.Check, error) {
	var ge *github.Error
	if errors.As(err, &ge) && (ge.Status == http.StatusForbidden || ge.Status == http.StatusUnprocessableEntity) {
		return nil, errDenied
	}
	return cs, err
}

// summary is one word for a pull request's checks.
func summary(cs []github.Check) string {
	out := "none"
	for _, c := range cs {
		switch c.State {
		case "failed":
			return "failed"
		case "running":
			out = "running"
		case "passed":
			if out == "none" {
				out = "passed"
			}
		}
	}
	return out
}

// checkOrder puts what needs you first.
var checkOrder = []string{"failed", "running", "passed", "skipped"}

func sortChecks(cs []github.Check) {
	slices.SortStableFunc(cs, func(a, b github.Check) int {
		if d := slices.Index(checkOrder, a.State) - slices.Index(checkOrder, b.State); d != 0 {
			return d
		}
		return strings.Compare(a.Name, b.Name)
	})
}
