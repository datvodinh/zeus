package remote

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Leases now named no thread of a project on its computer, so the project side now sends the title with the lease.
// Property: whatever the title and secrets, the control side gets the title sent, and an older computer that sends
// none still gets its lease.
func TestALeaseCarriesItsThreadsTitle(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		title := rapid.String().Draw(rt, "title")
		secrets := rapid.SliceOfN(rapid.StringMatching(`[A-Z][A-Z_]{0,7}`), 1, 4).Draw(rt, "secrets")
		older := rapid.Bool().Draw(rt, "older")
		s := newSide(t)
		run := store.Run{ID: "r_1", ThreadID: "th_1"}
		l := &pb.Lease{Env: map[string]string{}}
		want := title
		if older {
			var got leaseParts
			if err := s.client.do(For(ctx, "m1"), "credentials.lease", &got, "m1", run, secrets); err != nil {
				rt.Fatal(err)
			}
			l.Env = got.Env
			want = ""
		} else {
			if err := s.client.LeaseSecrets(ctx, computers.NewMachine("m1", "mac", nil), run, title, secrets, l); err != nil {
				rt.Fatal(err)
			}
		}
		if !slices.Equal(s.control.titles, []string{want}) {
			rt.Fatalf("the control side got titles %q, want %q", s.control.titles, want)
		}
		for _, k := range secrets {
			if l.Env[k] == "" {
				rt.Fatalf("secret %s missing from the lease %v", k, l.Env)
			}
		}
	})
}
