package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/common/ids"
)

// taskRepos are the repositories a thread may push to and open pull requests on: its own repo and its project's.
func (s *Server) taskRepos(ctx context.Context, t store.Thread) []string {
	var out []string
	add := func(r string) {
		r = strings.ToLower(strings.Trim(strings.TrimSuffix(strings.TrimSpace(r), ".git"), "/"))
		if strings.Count(r, "/") == 1 && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	add(needsFromJSON(t.Needs).GetRepo())
	if pr, err := s.q.GetProject(ctx, t.ProjectID); err == nil {
		for _, r := range pr.Repos {
			add(r)
		}
	}
	return out
}

// gitCredential answers the daemon's git credential helper: an installation token for one of the run's task
// repositories on the app's forge, else nothing (git then fails without prompting).
func (s *Server) gitCredential(ctx context.Context, d *daemonSess, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	r, err := s.ownRun(ctx, d, g.Run)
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
		s.audit(ctx, "machine:"+d.id, "git.credential_refused", map[string]string{"run": r.ID, "repo": repo})
		return &pb.GitCredential{}, nil
	}
	tok, err := s.gh.TokenFor(ctx, []string{repo})
	if err != nil {
		s.logger.Warn("github token", "repo", repo, "err", err)
		return &pb.GitCredential{}, nil
	}
	s.audit(ctx, "machine:"+d.id, "git.credential", map[string]string{"run": r.ID, "repo": repo})
	return &pb.GitCredential{Username: "x-access-token", Password: tok.Value, ExpiresMs: tok.Expires.UnixMilli()}, nil
}

// openPullRequest is the agent's open_pull_request tool. The broker opens it with the app's token (or the
// workspace's GitHub token), so no GitHub token is ever leased to an agent. Opening one is a push: it asks first.
func (s *Server) openPullRequest(ctx context.Context, d *daemonSess, c *pb.AgentToolCall) (string, error) {
	r, err := s.ownRun(ctx, d, c.Run)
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
	dec, err := s.askApproval(ctx, d, &pb.ApprovalAsk{Run: r.ID, Approval: &pb.Approval{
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
	op, err := github.OpenPullRequest(cctx, s.cfg.GitHubAPIURL, token, github.PullRequest{Repo: repo, Head: a.Head, Base: a.Base, Title: a.Title, Body: a.Body, Draft: a.Draft})
	if err != nil {
		return refuse(err.Error())
	}
	s.audit(ctx, "machine:"+d.id, "github.pull_request", map[string]any{"run": r.ID, "repo": repo, "number": op.Number})
	o := &pb.Output{Id: ids.New("out"), Kind: "pr", Name: fmt.Sprintf("#%d %s", op.Number, a.Title), Url: op.URL}
	s.emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	b, _ := json.Marshal(map[string]any{"ok": true, "number": op.Number, "url": op.URL})
	return string(b), nil
}
