package forge

import (
	"context"
	"errors"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/seam"
)

// Bug: New Project refused every repository on zeus.thinkmay.net with "the GitHub App cannot push": the check read
// `permissions.push` from a repository answer GitHub gives an installation token without it.
// Fix: the verdict follows what GitHub lets the App do: make the repository, mint a write token, write the branch.
func TestARepositoryVerdictFollowsOnlyWhatGitHubLetsTheAppDo(t *testing.T) {
	// Property: whatever the permissions field says or fails to say, a repository is accepted exactly when making it
	// (if asked), the write token and the integration branch all succeed, and each failure has its code.
	rapid.Check(t, func(t *rapid.T) {
		makeIt := rapid.Bool().Draw(t, "makeIt")
		makeErr := rapid.SampledFrom([]error{nil, seam.ErrRepositoryExists, errors.New("no such owner")}).Draw(t, "makeErr")
		tokenErr := rapid.SampledFrom([]error{nil, errors.New("not granted (422)")}).Draw(t, "tokenErr")
		branchErr := rapid.SampledFrom([]error{nil, errors.New("not accessible (403)")}).Draw(t, "branchErr")
		gh := newGitHub(true)
		gh.makeErr, gh.tokenErr = makeErr, tokenErr
		r := gh.repo("acme/app")
		r.canPush = rapid.Bool().Draw(t, "canPush")
		r.pushErr = rapid.SampledFrom([]error{nil, errors.New("no permissions field")}).Draw(t, "pushErr")
		r.branchErr = branchErr
		s, _ := bare(gh, fakeLeases{})

		err := s.Repository(context.Background(), "acme/app", makeIt)
		want := ""
		switch {
		case makeIt && errors.Is(makeErr, seam.ErrRepositoryExists):
			want = "repository_exists"
		case makeIt && makeErr != nil, tokenErr != nil, branchErr != nil:
			want = "repository_unreachable"
		}
		var we *wire.Error
		switch {
		case want == "" && err != nil:
			t.Fatalf("refused with %v", err)
		case want != "" && (!errors.As(err, &we) || we.Code != want):
			t.Fatalf("error %v, want code %s", err, want)
		}
	})
}
