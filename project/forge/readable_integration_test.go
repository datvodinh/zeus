//go:build integration

package forge

import (
	"context"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// A repository the person lets a project read, a private submodule's say, is read by its runs and editors. It gives no
// permit to push and no pull request, and another project's runs get nothing.
func TestAReadableRepositoryIsReadAndNeverPushedTo(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	d := w.withRun()
	w.exec(`UPDATE projects SET readable = '{other/repo}' WHERE id = 'p1'`)

	run := &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "github.com", Path: "Other/Repo.git"}
	editor := &pb.GitCredentialGet{EditorSession: "ed_1", Protocol: "https", Host: "github.com", Path: "other/repo", Threads: []string{"thr_1"}, Person: "u1"}
	for name, ask := range map[string]*pb.GitCredentialGet{"a run": run, "an editor": editor} {
		if got, err := w.s.GitCredential(ctx, d, ask); err != nil || got.Password != "read-token" {
			t.Errorf("%s reads with %v, %v", name, got, err)
		}
	}

	run.Protocol, run.Host, run.Path = "http", seam.PushGate, "github.com/other/repo"
	editor.Protocol, editor.Host, editor.Path = "http", seam.PushGate, "github.com/other/repo"
	for name, ask := range map[string]*pb.GitCredentialGet{"a run": run, "an editor": editor} {
		if got, err := w.s.GitCredential(ctx, d, ask); err != nil || got.Password != "" {
			t.Errorf("%s pushes with %v, %v", name, got, err)
		}
	}
	out, err := w.s.OpenPullRequest(ctx, d, &pb.AgentToolCall{Run: "run_1", ArgsJson: `{"repo":"other/repo","title":"Add","head":"feature"}`})
	if err != nil || !strings.Contains(out, "not one of this task's repositories") {
		t.Errorf("a pull request there: %s, %v", out, err)
	}
	if len(w.gh.permits) != 0 || len(w.gh.tokens) != 0 || !slices.Contains(w.h.actions(), "git.push_refused") {
		t.Errorf("permits %v, write tokens %v, audits %v", w.gh.permits, w.gh.tokens, w.h.actions())
	}

	w.exec(`UPDATE threads SET project_id = 'p2' WHERE id = 'thr_1'`)
	got, err := w.s.GitCredential(ctx, &computers.Machine{ID: "m1"}, &pb.GitCredentialGet{Run: "run_1", Protocol: "https", Host: "github.com", Path: "other/repo"})
	if err != nil || got.Password != "" {
		t.Errorf("another project's run got %v, %v", got, err)
	}
}
