package forge

import (
	"context"
	"testing"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAPullRequestThatCannotBeOneIsNotFoundBeforeAnyQuestion(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	s, h := bare(gh, fakeLeases{})
	ctx := context.Background()
	cases := []struct {
		name, repo string
		number     int32
	}{
		{"no repository", "", 1},
		{"a bare name", "app", 1},
		{"an address", "https://github.com/acme/app", 1},
		{"number zero", "acme/app", 0},
		{"a negative number", "acme/app", -3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.Get(ctx, &pb.PrGet{Project: "p1", Repo: c.repo, Number: c.number})
			wantCode(t, err, "not_found")
			_, err = s.Files(ctx, &pb.PrFiles{Project: "p1", Repo: c.repo, Number: c.number})
			wantCode(t, err, "not_found")
			_, err = s.Checks(ctx, &pb.PrChecks{Project: "p1", Repo: c.repo, Number: c.number})
			wantCode(t, err, "not_found")
			_, err = s.Merge(ctx, who.Identity{UserID: "u1"}, &pb.PrMerge{Project: "p1", Repo: c.repo, Number: c.number})
			wantCode(t, err, "not_found")
		})
	}
	if len(gh.tokens) != 0 || len(h.audits) != 0 {
		t.Errorf("GitHub was asked (%v) or something was audited (%v)", gh.tokens, h.audits)
	}
}
