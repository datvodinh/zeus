package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"example.com/app/services/internal/seam"
)

// installation is one place the App is installed: an organization or a user account.
type installation struct {
	ID      int64 `json:"id"`
	Account struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"account"`
}

// installations are every account the App is installed on.
func (a *App) installations(ctx context.Context) ([]installation, error) {
	j, err := a.appJWT()
	if err != nil {
		return nil, err
	}
	var all []installation
	for page := 1; page <= 10; page++ {
		var got []installation
		if err := a.do(ctx, http.MethodGet, fmt.Sprintf("/app/installations?per_page=100&page=%d", page), "Bearer "+j, nil, &got); err != nil {
			return nil, err
		}
		all = append(all, got...)
		if len(got) < 100 {
			break
		}
	}
	a.mu.Lock()
	for _, in := range all {
		a.inst[strings.ToLower(in.Account.Login)] = in.ID
		a.inst[in.Account.Login] = in.ID
	}
	a.mu.Unlock()
	return all, nil
}

// installationToken is a token for everything one installation reaches, with these permissions.
func (a *App) installationToken(ctx context.Context, id int64, permissions map[string]string) (string, error) {
	j, err := a.appJWT()
	if err != nil {
		return "", err
	}
	var out struct {
		Token string `json:"token"`
	}
	body := map[string]any{"permissions": permissions}
	if err := a.do(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", id), "Bearer "+j, body, &out); err != nil {
		return "", err
	}
	return out.Token, nil
}

// Repositories are every repository the App reaches, and the organizations it may make one in.
func (a *App) Repositories(ctx context.Context) ([]seam.RepoInfo, []string, error) {
	ins, err := a.installations(ctx)
	if err != nil {
		return nil, nil, err
	}
	var repos []seam.RepoInfo
	var owners []string
	for _, in := range ins {
		if in.Account.Type == "Organization" {
			owners = append(owners, in.Account.Login)
		}
		tok, err := a.installationToken(ctx, in.ID, map[string]string{"metadata": "read"})
		if err != nil {
			return nil, nil, err
		}
		for page := 1; page <= 20; page++ {
			var got struct {
				Repositories []struct {
					FullName string `json:"full_name"`
					Private  bool   `json:"private"`
					Archived bool   `json:"archived"`
				} `json:"repositories"`
			}
			if err := a.do(ctx, http.MethodGet, fmt.Sprintf("/installation/repositories?per_page=100&page=%d", page), "token "+tok, nil, &got); err != nil {
				return nil, nil, err
			}
			for _, r := range got.Repositories {
				if !r.Archived {
					repos = append(repos, seam.RepoInfo{Name: r.FullName, Private: r.Private})
				}
			}
			if len(got.Repositories) < 100 {
				break
			}
		}
	}
	return repos, owners, nil
}

// MakeRepository makes a private repository owner/name with a first commit, in an organization the App is
// installed on. GitHub lets an App make one in an organization only, not in a person's account.
func (a *App) MakeRepository(ctx context.Context, owner, name string) error {
	ins, err := a.installations(ctx)
	if err != nil {
		return err
	}
	for _, in := range ins {
		if !strings.EqualFold(in.Account.Login, owner) {
			continue
		}
		if in.Account.Type != "Organization" {
			return fmt.Errorf("the GitHub App can make a repository only in an organization, and %s is a person's account: make it on GitHub and give the App access", owner)
		}
		tok, err := a.installationToken(ctx, in.ID, map[string]string{"administration": "write", "contents": "write"})
		if err != nil {
			return err
		}
		body := map[string]any{"name": name, "private": true, "auto_init": true}
		err = a.do(ctx, http.MethodPost, "/orgs/"+url.PathEscape(in.Account.Login)+"/repos", "token "+tok, body, nil)
		var ge *seam.GitHubError
		if errors.As(err, &ge) && ge.Status == http.StatusUnprocessableEntity {
			return seam.ErrRepositoryExists
		}
		return err
	}
	return fmt.Errorf("the GitHub App is not installed on %s", owner)
}
