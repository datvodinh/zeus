// Package forge is the code host for a thread: git credentials for its repositories and its pull requests.
package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/broker/lease"
	"example.com/app/services/internal/common/ids"
)

// Host is what forge needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// OwnRun is the run, when it runs on this machine.
	OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error)
	// Repo is the repository a thread was started on, if any.
	Repo(t store.Thread) string
	// Ask asks you to approve an action of a run.
	Ask(ctx context.Context, d *fleet.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error)
}

type Service struct {
	q      *store.Queries
	gh     *github.App
	lease  *lease.Leaser
	apiURL string
	logger *slog.Logger
	host   Host
}

// New: gh is nil when no GitHub App is set up; apiURL is the GitHub API to open pull requests on.
func New(q *store.Queries, gh *github.App, leaser *lease.Leaser, apiURL string, logger *slog.Logger, host Host) *Service {
	return &Service{q: q, gh: gh, lease: leaser, apiURL: apiURL, logger: logger, host: host}
}

// taskRepos are the repositories a thread may push to and open pull requests on: its own repo and its project's.
func (s *Service) taskRepos(ctx context.Context, t store.Thread) []string {
	var out []string
	add := func(r string) {
		r = strings.ToLower(strings.Trim(strings.TrimSuffix(strings.TrimSpace(r), ".git"), "/"))
		if strings.Count(r, "/") == 1 && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	add(s.host.Repo(t))
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		for _, r := range pr.Repos {
			add(r)
		}
	}
	return out
}

// GitCredential answers the daemon's git credential helper: an installation token for one of the run's task
// repositories on the app's forge, else nothing (git then fails without prompting).
func (s *Service) GitCredential(ctx context.Context, d *fleet.Machine, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	r, err := s.host.OwnRun(ctx, d, g.Run)
	if err != nil {
		return nil, err
	}
	if s.gh == nil {
		return &pb.GitCredential{}, nil
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil, err
	}
	web, _ := url.Parse(s.gh.Web)
	repo := strings.ToLower(strings.Trim(strings.TrimSuffix(strings.Trim(g.Path, "/"), ".git"), "/"))
	if !strings.EqualFold(g.Host, s.gh.Host()) || (web != nil && g.Protocol != web.Scheme) {
		return &pb.GitCredential{}, nil
	}
	if !slices.Contains(s.taskRepos(ctx, t), repo) {
		s.host.Audit(ctx, "machine:"+d.ID, "git.credential_refused", map[string]string{"run": r.ID, "repo": repo})
		return &pb.GitCredential{}, nil
	}
	tok, err := s.gh.TokenFor(ctx, []string{repo})
	if err != nil {
		s.logger.Warn("github token", "repo", repo, "err", err)
		return &pb.GitCredential{}, nil
	}
	s.host.Audit(ctx, "machine:"+d.ID, "git.credential", map[string]string{"run": r.ID, "repo": repo})
	return &pb.GitCredential{Username: "x-access-token", Password: tok.Value, ExpiresMs: tok.Expires.UnixMilli()}, nil
}

// OpenPullRequest is the agent's open_pull_request tool. The broker opens it with the app's token (or the
// workspace's GitHub token), so no GitHub token is ever leased to an agent. Opening one is a push: it asks first.
func (s *Service) OpenPullRequest(ctx context.Context, d *fleet.Machine, c *pb.AgentToolCall) (string, error) {
	r, err := s.host.OwnRun(ctx, d, c.Run)
	if err != nil {
		return "", err
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return "", err
	}
	var a struct {
		Repo, Title, Body, Head, Base string
		Draft                         bool
	}
	_ = json.Unmarshal([]byte(c.ArgsJson), &a)
	refuse := func(msg string) (string, error) {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
		return string(b), nil
	}
	repos := s.taskRepos(ctx, t)
	repo := strings.ToLower(strings.Trim(strings.TrimSuffix(a.Repo, ".git"), "/"))
	if repo == "" && len(repos) == 1 {
		repo = repos[0]
	}
	switch {
	case strings.TrimSpace(a.Title) == "":
		return refuse("a pull request needs a title")
	case a.Head == "" || a.Head == "HEAD":
		return refuse("push a branch first, then name it as head")
	case repo == "":
		return refuse("name the repository (owner/name)")
	case !slices.Contains(repos, repo):
		return refuse(repo + " is not one of this task's repositories")
	}
	base := a.Base
	if base == "" {
		base = "the default branch"
	}
	dec, err := s.host.Ask(ctx, d, &pb.ApprovalAsk{Run: r.ID, Approval: &pb.Approval{
		Action: "push", Detail: fmt.Sprintf("Open a pull request on %s: %s into %s", repo, a.Head, base), Why: a.Title,
	}})
	if err != nil {
		return "", err
	}
	if dec.GetDecision() != "allow" {
		return refuse("not approved: " + dec.GetReason())
	}
	token := ""
	if s.gh != nil {
		tok, err := s.gh.TokenFor(ctx, []string{repo})
		if err != nil {
			return refuse(err.Error())
		}
		token = tok.Value
	} else if v, err := s.lease.Named(ctx, "github_token", "github", ""); err == nil {
		token = v
	}
	if token == "" {
		return refuse("GitHub is not connected: install the GitHub App or connect GitHub in Settings")
	}
	cctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	op, err := github.OpenPullRequest(cctx, s.apiURL, token, github.PullRequest{Repo: repo, Head: a.Head, Base: a.Base, Title: a.Title, Body: a.Body, Draft: a.Draft})
	if err != nil {
		return refuse(err.Error())
	}
	s.host.Audit(ctx, "machine:"+d.ID, "github.pull_request", map[string]any{"run": r.ID, "repo": repo, "number": op.Number})
	o := &pb.Output{Id: ids.New("out"), Kind: "pr", Name: fmt.Sprintf("#%d %s", op.Number, a.Title), Url: op.URL}
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	b, _ := json.Marshal(map[string]any{"ok": true, "number": op.Number, "url": op.URL})
	return string(b), nil
}
