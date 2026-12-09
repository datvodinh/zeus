package forge

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestFileStatusIsOneOfFour(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"added": "added", "copied": "added", "removed": "removed", "renamed": "renamed",
		"modified": "modified", "changed": "modified", "unchanged": "modified", "": "modified", "ADDED": "modified",
	} {
		if got := fileStatus(in); got != want {
			t.Errorf("fileStatus(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClipKeepsAPatchUnderTheLimit(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"", "@@ -1 +1 @@\n-a\n+b", strings.Repeat("x", maxPatch)} {
		got, cut := clip(p)
		if got != p || cut {
			t.Errorf("clip(%d bytes) = %d bytes, cut %v", len(p), len(got), cut)
		}
	}
}

func TestClipCutsALongPatchAtALineEnd(t *testing.T) {
	t.Parallel()
	line := "+0123456789\n"
	p := strings.Repeat(line, maxPatch/len(line)+10)
	got, cut := clip(p)
	if !cut {
		t.Fatal("a patch over the limit was not marked cut")
	}
	if len(got) > maxPatch || len(got) < maxPatch-len(line) {
		t.Errorf("cut to %d bytes, want just under %d", len(got), maxPatch)
	}
	if !strings.HasPrefix(p, got) || !strings.HasSuffix(got, "+0123456789") {
		t.Errorf("the cut does not end at a whole line: %q", got[len(got)-20:])
	}
}

func TestClipCutsAOneLinePatchAtTheLimit(t *testing.T) {
	t.Parallel()
	got, cut := clip(strings.Repeat("x", maxPatch+1))
	if !cut || len(got) != maxPatch {
		t.Errorf("clip = %d bytes, cut %v", len(got), cut)
	}
}

func TestRefusedIsAConflictWithItsReason(t *testing.T) {
	t.Parallel()
	we := wireErr(t, refused("head_moved", "#%d changed since you opened it", 7), "conflict")
	if we.Reason != "head_moved" || we.Message != "#7 changed since you opened it" {
		t.Errorf("refused = %+v", we)
	}
}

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
