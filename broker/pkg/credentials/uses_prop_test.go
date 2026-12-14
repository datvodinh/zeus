//go:build integration

package credentials

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
)

// A thread allowed a connection read "Not in use" between runs, a revoked one kept its lease bar (connectors H10, P8).
// Property: for any mix of allowing, resolving and revoking, a connection lists exactly the threads allowed it that
// have neither resolved nor been revoked since, and every schedule that names it.
func TestAConnectionListsExactlyTheThreadsStillAllowedIt(t *testing.T) {
	t.Parallel()
	k := newKit(t)
	names := []string{"stripe", "sentry"}
	for i, n := range names {
		k.set(t, conn(n, fmt.Sprintf("KEY_%d", i), "v"))
	}
	rapid.Check(t, func(rt *rapid.T) {
		if _, err := k.pool.Exec(t.Context(), `DELETE FROM connection_uses`); err != nil {
			rt.Fatal(err)
		}
		want := map[string]bool{}
		for range rapid.IntRange(0, 25).Draw(rt, "steps") {
			name := rapid.SampledFrom(names).Draw(rt, "name")
			thread := rapid.SampledFrom([]string{"t1", "t2", "t3"}).Draw(rt, "thread")
			switch rapid.SampledFrom([]string{"allow", "schedule", "resolve", "revoke", "revoke everywhere"}).Draw(rt, "op") {
			case "allow":
				k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Thread: thread}, name)
				want[thread+"|"+name] = true
			case "schedule":
				k.s.Allow(t.Context(), seam.ConnectionAt{Project: "p1", Schedule: "s1"}, name)
				want["s1|"+name] = true
			case "resolve":
				k.s.Release(t.Context(), seam.ConnectionAt{Project: "p1", Thread: thread})
				maps.DeleteFunc(want, func(u string, _ bool) bool { return u == thread+"|stripe" || u == thread+"|sentry" })
			case "revoke":
				if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{Name: name, Thread: thread}); err != nil {
					rt.Fatal(err)
				}
				delete(want, thread+"|"+name)
			case "revoke everywhere":
				if err := k.s.Disallow(t.Context(), k.me, &pb.CredentialDisallow{Name: name}); err != nil {
					rt.Fatal(err)
				}
				maps.DeleteFunc(want, func(u string, _ bool) bool { return u[0] == 't' && u[3:] == name })
			}
			all, err := k.s.List(t.Context())
			if err != nil {
				rt.Fatal(err)
			}
			var got []string
			for _, c := range all.Credentials {
				for _, u := range c.Allowed {
					got = append(got, u.Thread+u.Schedule+"|"+c.Name)
				}
			}
			slices.Sort(got)
			if w := slices.Sorted(maps.Keys(want)); !slices.Equal(got, w) {
				rt.Fatalf("listed %v, want %v", got, w)
			}
		}
	})
}
