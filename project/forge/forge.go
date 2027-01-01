// Package forge is the code host for a thread: git credentials for its repositories and its pull requests.
package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/app/project/blob"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// Host is what forge needs from the rest of the broker.
type Host interface {
	Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent
	Audit(ctx context.Context, actor, action string, detail any)
	// OwnRun is the run, when it runs on this machine.
	OwnRun(ctx context.Context, d *computers.Machine, run string) (store.Run, error)
	// Repo is the repository a thread was started on, if any.
	Repo(t store.Thread) string
	// Ask asks you to approve an action of a run.
	Ask(ctx context.Context, d *computers.Machine, a *pb.ApprovalAsk) (*pb.ApprovalDecision, error)
	// MachineName is a machine's name, empty when it is gone.
	MachineName(ctx context.Context, id string) string
}

type Service struct {
	q      *store.Queries
	gh     seam.GitHub
	lease  seam.Leases
	log    *eventlog.Log
	online *computers.Online
	blobs  *blob.Store
	logger *slog.Logger
	host   Host

	mu sync.Mutex
	// denied is when GitHub last refused a token that reads a repository's checks.
	denied map[string]time.Time
	// pace, when set, replaces the paces Poll was started with (SetPace).
	pace *pace
	// waiting are the machines asked for a thread's changes, by request id.
	waiting map[string]waiter
	// defaults are repositories' default branches, by name (DefaultBranch).
	defaults map[string]keptBranch
}

func New(q *store.Queries, gh seam.GitHub, leaser seam.Leases, log *eventlog.Log, online *computers.Online, blobs *blob.Store, logger *slog.Logger, host Host) *Service {
	return &Service{
		q: q, gh: gh, lease: leaser, log: log, online: online, blobs: blobs, logger: logger, host: host,
		denied: map[string]time.Time{}, waiting: map[string]waiter{}, defaults: map[string]keptBranch{},
	}
}

// taskRepos are the repositories a thread may push to and open pull requests on: its own repo and its project's.
func (s *Service) taskRepos(ctx context.Context, t store.Thread) []string {
	var out []string
	if r := repoName(s.host.Repo(t)); r != "" {
		out = append(out, r)
	}
	for _, r := range s.projectRepos(ctx, t.ProjectID) {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// mayRead says whether a thread's git may read repo: a task repository, or one the person lets its project read.
func (s *Service) mayRead(ctx context.Context, t store.Thread, repo string) bool {
	if repo == "" {
		return false
	}
	if slices.Contains(s.taskRepos(ctx, t), repo) {
		return true
	}
	pr, err := s.q.GetProject(ctx, t.ProjectID)
	return err == nil && slices.Contains(pr.Readable, repo)
}

// projectRepos are the project's own repositories.
func (s *Service) projectRepos(ctx context.Context, project string) []string {
	pr, err := s.q.GetProject(ctx, project)
	if err != nil {
		return nil
	}
	var out []string
	if r := repoName(pr.Repository); r != "" {
		out = append(out, r)
	}
	for _, r := range pr.Repos {
		if r = repoName(r); r != "" && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// repoName is owner/name in lower case, or nothing when r is not one.
func repoName(r string) string {
	r = strings.ToLower(strings.Trim(strings.TrimSuffix(strings.TrimSpace(r), ".git"), "/"))
	if strings.Count(r, "/") != 1 {
		return ""
	}
	return r
}

// repo is the repository on GitHub, with the app's token or the workspace's own GitHub token.
// Repo is a repository with the broker's GitHub App token, else the workspace's GitHub connection.
func (s *Service) Repo(ctx context.Context, repo string) (seam.Repo, error) { return s.repo(ctx, repo) }

func (s *Service) repo(ctx context.Context, repo string) (seam.Repo, error) {
	if _, _, ok := s.gh.App(); ok {
		tok, _, err := s.gh.AppToken(ctx, []string{repo})
		if err != nil {
			return nil, err
		}
		return s.gh.On(repo, tok), nil
	}
	if v, err := s.lease.Named(ctx, "github_token", "github"); err == nil && v != "" {
		return s.gh.On(repo, v), nil
	}
	return nil, errors.New("GitHub is not connected: install the GitHub App or connect GitHub in Settings")
}

// GitCredential answers the daemon's git credential helper: an installation token that reads one of the
// run's task repositories or one its project may read, on the app's forge, else nothing (git then fails without prompting).
func (s *Service) GitCredential(ctx context.Context, d *computers.Machine, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	if g.Project != "" {
		return s.projectCredential(ctx, d, g.Project)
	}
	if g.EditorSession != "" {
		return s.editorCredential(ctx, d, g)
	}
	r, err := s.host.OwnRun(ctx, d, g.Run)
	if err != nil {
		return nil, err
	}
	webURL, ghHost, ok := s.gh.App()
	if !ok {
		return &pb.GitCredential{}, nil
	}
	t, err := s.q.GetThread(ctx, r.ThreadID)
	if err != nil {
		return nil, err
	}
	if g.Host == seam.PushGate {
		return s.runPermit(ctx, d, r, t, g.Path), nil
	}
	web, _ := url.Parse(webURL)
	repo := strings.ToLower(strings.Trim(strings.TrimSuffix(strings.Trim(g.Path, "/"), ".git"), "/"))
	// Asked by the repository alone, the daemon has no checkout of it and clones it: the answer carries the remote.
	clone := g.Host == "" && g.Protocol == ""
	if !clone && (!strings.EqualFold(g.Host, ghHost) || (web != nil && g.Protocol != web.Scheme)) {
		return &pb.GitCredential{}, nil
	}
	if !s.mayRead(ctx, t, repo) {
		s.host.Audit(ctx, "machine:"+d.ID, "git.credential_refused", map[string]string{"run": r.ID, "repo": repo})
		return &pb.GitCredential{}, nil
	}
	value, expires, err := s.gh.ReadToken(ctx, []string{repo})
	if err != nil {
		s.logger.Warn("github token", "repo", repo, "err", err)
		return &pb.GitCredential{}, nil
	}
	s.host.Audit(ctx, "machine:"+d.ID, "git.credential", map[string]string{"run": r.ID, "repo": repo})
	c := &pb.GitCredential{Username: "x-access-token", Password: value, ExpiresMs: expires.UnixMilli()}
	if clone {
		c.Url = strings.TrimRight(webURL, "/") + "/" + repo + ".git"
	}
	return c, nil
}

// OpenPullRequest is the agent's open_pull_request tool. The broker opens it with the app's token (or the
// workspace's GitHub token), so no GitHub token is ever leased to an agent. Opening one goes through policy as a push.
func (s *Service) OpenPullRequest(ctx context.Context, d *computers.Machine, c *pb.AgentToolCall) (string, error) {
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
		return refuse(repo + " is not one of this task's repositories: a project pushes to one, and nothing in the app adds another. " +
			"Tell the coordinator what " + repo + " needs, as that is work for a project of its own")
	}
	// A pull request on the project's own repository merges into its integration branch unless the thread names
	// another base.
	if a.Base == "" {
		a.Base = s.BaseBranch(ctx, t.ProjectID, repo)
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
	cctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	gr, err := s.repo(cctx, repo)
	if err != nil {
		return refuse(err.Error())
	}
	op, err := gr.Open(cctx, seam.NewPull{Head: a.Head, Base: a.Base, Title: a.Title, Body: a.Body, Draft: a.Draft})
	if err != nil {
		return refuse(err.Error())
	}
	s.host.Audit(ctx, "machine:"+d.ID, "github.pull_request", map[string]any{"run": r.ID, "repo": repo, "number": op.Number})
	o := &pb.Output{Id: ids.New("out"), Kind: "pr", Name: fmt.Sprintf("#%d %s", op.Number, a.Title), Url: op.URL}
	s.host.Emit(ctx, eventlog.ThreadStream(t.ID), &pb.StreamEvent{Id: "out:" + o.Id, Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: o}}})
	s.track(ctx, key{t.ProjectID, repo, op.Number}, t.ID, eventlog.ThreadStream(t.ID))
	b, _ := json.Marshal(map[string]any{"ok": true, "number": op.Number, "url": op.URL, "link": link(repo, op.Number)})
	return string(b), nil
}
