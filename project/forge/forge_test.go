package forge

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestRepoNameIsOwnerSlashNameInLowerCase(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"acme/app", "acme/app"},
		{"Acme/App", "acme/app"},
		{"  acme/app  ", "acme/app"},
		{"acme/app.git", "acme/app"},
		{"/acme/app/", "acme/app"},
		{"acme/app.git/", "acme/app.git"},
		{"", ""},
		{"app", ""},
		{"acme/app/extra", ""},
		{"https://github.com/acme/app", ""},
		{"/", ""},
		{".git", ""},
	}
	for _, c := range cases {
		if got := repoName(c.in); got != c.want {
			t.Errorf("repoName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRepoUsesTheAppsTokenWhenThereIsAnApp(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	s, _ := bare(gh, fakeLeases{token: "workspace-token"})
	r, err := s.Repo(context.Background(), "acme/app")
	if err != nil || r == nil {
		t.Fatalf("Repo = %v, %v", r, err)
	}
	if got := gh.repo("acme/app").usedTokens; len(got) != 1 || got[0] != "app-token" {
		t.Errorf("tokens used = %v, want the app's", got)
	}
	if len(gh.tokens) != 1 || len(gh.tokens[0]) != 1 || gh.tokens[0][0] != "acme/app" {
		t.Errorf("token asked for %v, want only acme/app", gh.tokens)
	}
}

func TestRepoFailsWhenTheAppGivesNoToken(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.tokenErr = errors.New("not installed on acme/app")
	s, _ := bare(gh, fakeLeases{token: "workspace-token"})
	r, err := s.Repo(context.Background(), "acme/app")
	if !errors.Is(err, gh.tokenErr) || r != nil {
		t.Fatalf("Repo = %v, %v: want the token error and no fallback to the workspace token", r, err)
	}
}

func TestRepoFallsBackToTheWorkspaceToken(t *testing.T) {
	t.Parallel()
	gh := newGitHub(false)
	s, _ := bare(gh, fakeLeases{token: "workspace-token"})
	if _, err := s.Repo(context.Background(), "acme/app"); err != nil {
		t.Fatal(err)
	}
	if got := gh.repo("acme/app").usedTokens; len(got) != 1 || got[0] != "workspace-token" {
		t.Errorf("tokens used = %v, want the workspace's", got)
	}
}

func TestRepoRefusesWhenGitHubIsNotConnected(t *testing.T) {
	t.Parallel()
	for name, l := range map[string]fakeLeases{"no token": {}, "lease error": {token: "x", err: errors.New("vault sealed")}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := bare(newGitHub(false), l)
			r, err := s.Repo(context.Background(), "acme/app")
			if err == nil || r != nil {
				t.Fatalf("Repo = %v, %v, want a refusal", r, err)
			}
			if !strings.Contains(err.Error(), "GitHub is not connected") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestGitCredentialRefusesARunOfAnotherMachine(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	s, h := bare(gh, fakeLeases{})
	h.runErr = wire.Errf("forbidden", "not your run")
	c, err := s.GitCredential(context.Background(), computers.NewMachine("m1", "one", &fakeLink{}), &pb.GitCredentialGet{Run: "r1", Host: "github.com", Protocol: "https", Path: "acme/app"})
	wantCode(t, err, "forbidden")
	if c != nil {
		t.Errorf("credential = %v", c)
	}
	if len(gh.tokens) != 0 {
		t.Errorf("a token was minted for a refused run")
	}
}

func TestGitCredentialIsEmptyWithoutAnApp(t *testing.T) {
	t.Parallel()
	s, h := bare(newGitHub(false), fakeLeases{token: "workspace-token"})
	h.run = store.Run{ID: "r1", ThreadID: "t1"}
	c, err := s.GitCredential(context.Background(), computers.NewMachine("m1", "one", &fakeLink{}), &pb.GitCredentialGet{Run: "r1", Host: "github.com", Protocol: "https", Path: "acme/app"})
	if err != nil {
		t.Fatal(err)
	}
	if c.GetPassword() != "" || c.GetUsername() != "" {
		t.Errorf("credential = %v, want empty: the workspace token never reaches a computer", c)
	}
}

func TestOpenPullRequestRefusesARunOfAnotherMachine(t *testing.T) {
	t.Parallel()
	s, h := bare(newGitHub(true), fakeLeases{})
	h.runErr = wire.Errf("not_found", "no such run")
	out, err := s.OpenPullRequest(context.Background(), computers.NewMachine("m1", "one", &fakeLink{}), &pb.AgentToolCall{Run: "r1", ArgsJson: `{"title":"x","head":"b"}`})
	wantCode(t, err, "not_found")
	if out != "" || len(h.asked) != 0 {
		t.Errorf("out = %q, asked = %v", out, h.asked)
	}
}
