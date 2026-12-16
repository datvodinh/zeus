package kit

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// HeldChange waits for the Inbox card of a change to .zeus/ made on the integration branch outside the app that
// names path, one not in seen, and returns it. The app must follow the inbox stream.
func HeldChange(t *testing.T, app *stack.App, path string, seen ...string) *pb.Approval {
	t.Helper()
	var card *pb.Approval
	stack.Eventually(t, 30*time.Second, "the card of the change to "+path, func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "repository_change" && strings.Contains(a.Detail, path) && !slices.Contains(seen, a.Id) {
				card = a
				return true
			}
		}
		return false
	})
	return card
}

// Keep decides a held change: approve keeps it, deny puts back the version before it.
func Keep(t *testing.T, app *stack.App, card *pb.Approval, keep bool) {
	t.Helper()
	decision := "deny"
	if keep {
		decision = "allow"
	}
	if err := Resolve(app, card.Id, decision, "once", nil); err != nil {
		t.Fatalf("%s the change: %v", decision, err)
	}
}

// SchemaOf is the schema of the records that hold a project: the broker's, or a computer's.
func SchemaOf(t *testing.T, b *stack.Broker, project string) string {
	t.Helper()
	for _, s := range b.Strings(`SELECT table_schema::text FROM information_schema.tables WHERE table_name = 'projects' AND (table_schema = 'public' OR table_schema LIKE 'records\_%')`) {
		if len(b.Strings(`SELECT id FROM `+s+`.projects WHERE id = $1`, project)) == 1 {
			return s
		}
	}
	t.Fatalf("no records hold %s", project)
	return ""
}
