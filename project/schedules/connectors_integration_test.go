//go:build integration

package schedules

import (
	"context"
	"testing"
)

// A schedule's connections reach its runs once a person saved it naming them (D17): the coordinator naming one,
// or changing which, waits until you save it in the app.
func TestAScheduleTheCoordinatorNamesConnectionsInWaitsForAPerson(t *testing.T) {
	w := newWorld(t)
	in := script("Deploy")
	in.Secrets = []string{"deploy"}
	sc, err := w.s.Set(context.Background(), "coordinator", in)
	if err != nil {
		t.Fatal(err)
	}
	if ConnectorsApproved(sc) {
		t.Fatal("the coordinator's schedule has its connections without a person")
	}
	sc = w.set(sc)
	if !ConnectorsApproved(Of(w.row(sc.Id))) {
		t.Fatal("saved by a person, the schedule's connections are still not approved")
	}
	// The coordinator changes something else: the approval stands.
	sc.Run = "make deploy"
	if sc, err = w.s.Set(context.Background(), "coordinator", sc); err != nil || !ConnectorsApproved(sc) {
		t.Fatalf("an edit that keeps the connections dropped their approval: %v", err)
	}
	// It names another: that waits for a person again.
	sc.Secrets = []string{"deploy", "stripe"}
	if sc, err = w.s.Set(context.Background(), "coordinator", sc); err != nil || ConnectorsApproved(sc) {
		t.Fatalf("a connection the coordinator added is approved: %v", err)
	}
}
