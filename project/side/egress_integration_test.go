//go:build integration

package side_test

import (
	"context"
	"slices"
	"testing"

	"example.com/app/project/side"
	"example.com/app/project/side/sidetest"
	"example.com/app/shared/db/gen/store"
)

// No stand-ins (connectors P7, D20): a thread's allowlist holds the hosts of the connections it names and may have,
// and none of a connection it names that nobody allowed, or one it does not name.
func TestAThreadMayReachTheHostsOfTheConnectionsItWasAllowed(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Credentials.Rows = []store.ListRunCredentialsRow{
		{Kind: "connection", Name: "stripe", Hosts: []string{"api.stripe.com"}},
		{Kind: "connection", Name: "supabase", Hosts: []string{"*.supabase.co"}},
		{Kind: "connection", Name: "linear", Hosts: []string{"api.linear.app"}},
	}
	exec(t, w, `INSERT INTO threads (id, project_id, title, goal, state, needs) VALUES ('t1', 'p1', 'T', 'g', 'working', '{"secrets":["stripe","supabase"]}')`)
	ctx := context.Background()
	if got := side.ThreadEgress(ctx, w.Side, "t1"); len(got) != 0 {
		t.Fatalf("before any answer: %v, want nothing", got)
	}
	exec(t, w, `INSERT INTO approvals (id, thread_id, project_id, pattern, body, status, expires_at) VALUES ('a1', 't1', 'p1', 'secret|stripe', '{}', 'allowed', now())`)
	if got := side.ThreadEgress(ctx, w.Side, "t1"); !slices.Equal(got, []string{"api.stripe.com"}) {
		t.Fatalf("after allowing stripe: %v, want its host only", got)
	}
}
