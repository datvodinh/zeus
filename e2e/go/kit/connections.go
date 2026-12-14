package kit

import (
	"fmt"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// ConnectionCard waits for the Inbox question that asks to hand a connection to a thread.
func ConnectionCard(t *testing.T, app *stack.App, thread, name string) *pb.Approval {
	t.Helper()
	var ap *pb.Approval
	stack.Eventually(t, 30*time.Second, "the Inbox asks for "+name, func() bool {
		for _, ev := range app.Events("inbox") {
			if a := ev.GetApprovalRequested().GetApproval(); a != nil && a.Action == "secret" && a.Detail == name && a.Thread == thread {
				ap = a
				return true
			}
		}
		return false
	})
	return ap
}

// AllowConnection allows a thread a connection, as you do in the Inbox.
func AllowConnection(t *testing.T, app *stack.App, thread, name string) {
	t.Helper()
	if err := Resolve(app, ConnectionCard(t, app, thread, name).Id, "allow", "once", nil); err != nil {
		t.Fatal(err)
	}
}

// SourceWhenAllowed is a shell line that sources the run's file once it holds variable, waiting up to 30 seconds
// for a person to allow its connection.
func SourceWhenAllowed(variable string) string {
	return fmt.Sprintf(`for i in $(seq 150); do set -a; . "$CONNECTORS_FILE"; set +a; [ -n "$%s" ] && break; sleep 0.2; done; `, variable)
}
