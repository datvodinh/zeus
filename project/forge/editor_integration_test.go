//go:build integration

package forge

import (
	"context"
	"slices"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestTheEditorsCredentialIsTheThreadsRepoOnly(t *testing.T) {
	ask := func(path string, threads []string, person string) *pb.GitCredentialGet {
		return &pb.GitCredentialGet{EditorSession: "ed_1", Protocol: "https", Host: "github.com", Path: path, Threads: threads, Person: person}
	}
	cases := []struct {
		name  string
		ask   *pb.GitCredentialGet
		token bool
		audit string
	}{
		{"the thread's repository", ask("acme/app.git", []string{"thr_1"}, "u1"), true, "git.credential"},
		{"another repository", ask("other/repo.git", []string{"thr_1"}, "u1"), false, "git.credential_refused"},
		{"a thread the session does not show", ask("acme/app.git", []string{"thr_none"}, "u1"), false, "git.credential_refused"},
		{"no person: the broker did not fill it in", ask("acme/app.git", []string{"thr_1"}, ""), false, ""},
		{"another host", &pb.GitCredentialGet{EditorSession: "ed_1", Protocol: "https", Host: "evil.example", Path: "acme/app.git", Threads: []string{"thr_1"}, Person: "u1"}, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			got, err := w.s.GitCredential(context.Background(), &computers.Machine{ID: "m1"}, c.ask)
			if err != nil {
				t.Fatal(err)
			}
			if c.token != (got.Password == "read-token") || len(w.gh.tokens) != 0 {
				t.Errorf("credential = %v, want a token: %v", got, c.token)
			}
			if c.audit == "" && len(w.h.actions()) != 0 || c.audit != "" && !slices.Contains(w.h.actions(), c.audit) {
				t.Errorf("audits = %v, want %q", w.h.actions(), c.audit)
			}
		})
	}
}
