//go:build integration

package forge

import (
	"context"
	"errors"
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// A run's git pushes to the broker's gate, and its daemon asks here for a permit: one for the thread's own branch
// of one of its task's repositories on the App's host, and nothing for anything else.
func TestARunIsPermittedToPushItsOwnBranchOnly(t *testing.T) {
	cases := []struct {
		name, path, repo string
		audit            string
	}{
		{"the project's repository", "github.com/acme/app", "acme/app", "git.push_permit"},
		{"case, slashes and .git", "/GitHub.com/Acme/Lib.git/", "acme/lib", "git.push_permit"},
		{"another repository", "github.com/other/repo", "", "git.push_refused"},
		{"another host", "evil.example/acme/app", "", "git.push_refused"},
		{"no repository", "github.com", "", "git.push_refused"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			d := w.withRun()
			got, err := w.s.GitCredential(context.Background(), d, &pb.GitCredentialGet{Run: "run_1", Protocol: "http", Host: seam.PushGate, Path: c.path})
			if err != nil {
				t.Fatal(err)
			}
			if c.repo == "" {
				if got.Password != "" || len(w.gh.permits) != 0 {
					t.Fatalf("got %v, permits %v", got, w.gh.permits)
				}
			} else if got.Username != "x-push-permit" || got.Password != "permit-"+c.repo || got.ExpiresMs == 0 ||
				!slices.Equal(w.gh.permits, []string{"m1 " + c.repo + " refs/heads/thread/thr_1"}) {
				t.Fatalf("got %v, permits %v", got, w.gh.permits)
			}
			if !slices.Contains(w.h.actions(), c.audit) {
				t.Errorf("audits = %v, want %q", w.h.actions(), c.audit)
			}
			if len(w.gh.tokens) != 0 || len(w.gh.reads) != 0 {
				t.Errorf("a push asked for tokens %v %v", w.gh.tokens, w.gh.reads)
			}
		})
	}
}

func TestAPushIsRefusedWhenTheBrokerGivesNoPermit(t *testing.T) {
	w := newWorld(t)
	w.gh.permitErr = errors.New("another computer holds the project")
	got, err := w.s.GitCredential(context.Background(), w.withRun(), &pb.GitCredentialGet{Run: "run_1", Protocol: "http", Host: seam.PushGate, Path: "github.com/acme/app"})
	if err != nil || got.Password != "" || slices.Contains(w.h.actions(), "git.push_permit") {
		t.Fatalf("got %v, %v, audits %v", got, err, w.h.actions())
	}
}
