package remote

import (
	"context"
	"strings"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

// ChecksToken asks the control side for a token that reads checks.
func (c *Client) ChecksToken(ctx context.Context, repos []string) (string, error) {
	var tok string
	err := c.do(ctx, "github.checks_token", &tok, repos)
	return tok, err
}

// On is a repository read and changed through the control side, which is the one that reaches GitHub.
func (c *Client) On(repo, token string) seam.Repo { return repoClient{c: c, repo: repo, token: token} }

type repoClient struct {
	c           *Client
	repo, token string
}

func (r repoClient) Open(ctx context.Context, p seam.NewPull) (seam.Opened, error) {
	var o seam.Opened
	err := r.c.do(ctx, "github.repo.open", &o, r.repo, r.token, p)
	return o, err
}

func (r repoClient) Pull(ctx context.Context, n int) (*seam.Pull, error) {
	p := &seam.Pull{}
	if err := r.c.do(ctx, "github.repo.pull", p, r.repo, r.token, n); err != nil {
		return nil, err
	}
	return p, nil
}

func (r repoClient) Files(ctx context.Context, n, page int) ([]seam.File, error) {
	var fs []seam.File
	err := r.c.do(ctx, "github.repo.files", &fs, r.repo, r.token, n, page)
	return fs, err
}

func (r repoClient) Checks(ctx context.Context, sha string) ([]seam.Check, error) {
	var cs []seam.Check
	err := r.c.do(ctx, "github.repo.checks", &cs, r.repo, r.token, sha)
	return cs, err
}

func (r repoClient) Merge(ctx context.Context, n int, sha string) error {
	return r.c.do(ctx, "github.repo.merge", nil, r.repo, r.token, n, sha)
}

func (r repoClient) CanPush(ctx context.Context) (bool, error) {
	var ok bool
	err := r.c.do(ctx, "github.repo.can_push", &ok, r.repo, r.token)
	return ok, err
}

func (r repoClient) DefaultBranch(ctx context.Context) (string, error) {
	var b string
	err := r.c.do(ctx, "github.repo.default_branch", &b, r.repo, r.token)
	return b, err
}

func (r repoClient) Branch(ctx context.Context, branch string) error {
	return r.c.do(ctx, "github.repo.branch", nil, r.repo, r.token, branch)
}

func (r repoClient) Ahead(ctx context.Context, base, head string) (int, error) {
	var n int
	err := r.c.do(ctx, "github.repo.ahead", &n, r.repo, r.token, base, head)
	return n, err
}

func (r repoClient) ReadFile(ctx context.Context, branch, path string) ([]byte, bool, error) {
	var f struct {
		Body  []byte `json:"body"`
		Found bool   `json:"found"`
	}
	err := r.c.do(ctx, "github.repo.read_file", &f, r.repo, r.token, branch, path)
	return f.Body, f.Found, err
}

func (r repoClient) Commit(ctx context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	var sha string
	err := r.c.do(ctx, "github.repo.commit", &sha, r.repo, r.token, branch, message, changes)
	return sha, err
}

func (r repoClient) Blob(ctx context.Context, sha string) ([]byte, error) {
	var b []byte
	err := r.c.do(ctx, "github.repo.blob", &b, r.repo, r.token, sha)
	return b, err
}

func (r repoClient) ListFiles(ctx context.Context, branch, prefix string) (map[string]string, error) {
	var out map[string]string
	err := r.c.do(ctx, "github.repo.list_files", &out, r.repo, r.token, branch, prefix)
	return out, err
}

func (r repoClient) BranchFrom(ctx context.Context, branch, from string) error {
	return r.c.do(ctx, "github.repo.branch_from", nil, r.repo, r.token, branch, from)
}

func (r repoClient) Close(ctx context.Context, n int) error {
	return r.c.do(ctx, "github.repo.close", nil, r.repo, r.token, n)
}

func (r repoClient) OpenPull(ctx context.Context, head, base string) (int, error) {
	var n int
	err := r.c.do(ctx, "github.repo.open_pull", &n, r.repo, r.token, head, base)
	return n, err
}

// reposAnswer is the repositories the App reaches and where it may make one.
type reposAnswer struct {
	Repos  []seam.RepoInfo `json:"repos"`
	Owners []string        `json:"owners"`
}

// Repositories asks the control side, which holds the App, which repositories it reaches.
func (c *Client) Repositories(ctx context.Context) ([]seam.RepoInfo, []string, error) {
	var a reposAnswer
	err := c.do(ctx, "github.repositories", &a)
	return a.Repos, a.Owners, err
}

// PushPermit asks for a permit for machine to push refs (branches) of repo through the broker's gate: a stand-in,
// filled on its way to that computer.
func (c *Client) PushPermit(ctx context.Context, machine, repo string, refs []string) (string, error) {
	var v string
	err := c.do(For(ctx, machine), "github.push_permit", &v, repo, refs)
	return v, err
}

// MakeRepository has the control side make a repository through the App.
func (c *Client) MakeRepository(ctx context.Context, owner, name string) error {
	err := c.do(ctx, "github.make_repository", nil, owner, name)
	if err != nil && strings.Contains(err.Error(), seam.ErrRepositoryExists.Error()) {
		return seam.ErrRepositoryExists
	}
	return err
}

// repo answers a question about one repository: its first arguments are the repository and the token.
func (s *Server) repo(ctx context.Context, method string, a *in) (any, error) {
	// The token is a stand-in the asking computer was given: the broker uses the value behind it.
	repo, tok := a.str(), a.str()
	host, _ := ctx.Value(fromHost{}).(string)
	if s.Stands != nil {
		tok = s.Stands.Token(host, tok)
	}
	if writing[method] {
		if err := s.writes(ctx, host, repo); err != nil {
			return nil, err
		}
	}
	on := s.GitHub.On(repo, tok)
	switch method {
	case "github.repo.open":
		var p seam.NewPull
		if a.next(&p); a.err != nil {
			return nil, a.err
		}
		return on.Open(ctx, p)
	case "github.repo.pull":
		var n int
		if a.next(&n); a.err != nil {
			return nil, a.err
		}
		return on.Pull(ctx, n)
	case "github.repo.files":
		var n, page int
		a.next(&n)
		if a.next(&page); a.err != nil {
			return nil, a.err
		}
		return on.Files(ctx, n, page)
	case "github.repo.checks":
		sha := a.str()
		if a.err != nil {
			return nil, a.err
		}
		return on.Checks(ctx, sha)
	case "github.repo.merge":
		var n int
		a.next(&n)
		sha := a.str()
		if a.err != nil {
			return nil, a.err
		}
		return nil, on.Merge(ctx, n, sha)
	case "github.repo.can_push":
		return on.CanPush(ctx)
	case "github.repo.default_branch":
		return on.DefaultBranch(ctx)
	case "github.repo.branch":
		branch := a.str()
		if a.err != nil {
			return nil, a.err
		}
		return nil, on.Branch(ctx, branch)
	case "github.repo.ahead", "github.repo.open_pull":
		x, y := a.str(), a.str()
		if a.err != nil {
			return nil, a.err
		}
		if method == "github.repo.ahead" {
			return on.Ahead(ctx, x, y)
		}
		return on.OpenPull(ctx, x, y)
	case "github.repo.list_files", "github.repo.branch_from":
		x, y := a.str(), a.str()
		if a.err != nil {
			return nil, a.err
		}
		if method == "github.repo.list_files" {
			return on.ListFiles(ctx, x, y)
		}
		return nil, on.BranchFrom(ctx, x, y)
	case "github.repo.close":
		var n int
		if a.next(&n); a.err != nil {
			return nil, a.err
		}
		return nil, on.Close(ctx, n)
	case "github.repo.blob":
		sha := a.str()
		if a.err != nil {
			return nil, a.err
		}
		return on.Blob(ctx, sha)
	case "github.repo.read_file":
		branch, path := a.str(), a.str()
		if a.err != nil {
			return nil, a.err
		}
		body, found, err := on.ReadFile(ctx, branch, path)
		return map[string]any{"body": body, "found": found}, err
	case "github.repo.commit":
		branch, message := a.str(), a.str()
		var changes []seam.FileChange
		if a.next(&changes); a.err != nil {
			return nil, a.err
		}
		if err := stateOnly(changes); err != nil {
			return nil, err
		}
		return on.Commit(ctx, branch, message, changes)
	}
	return nil, wire.Errf("bad_request", "the control side does not know %q", method)
}
