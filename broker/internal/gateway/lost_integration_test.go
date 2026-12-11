//go:build integration

package gateway

import (
	"context"
	"testing"

	"example.com/app/broker/pkg/auth"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project lost with its removed computer is archived by the broker, which keeps its row, and leaves the list for
// the archived one; a project whose computer is only away is not, and its own computer answers.
func TestALostProjectIsArchivedByTheBroker(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ctx := t.Context()
	w.fl.Hold(t, "m9", &pb.Project{Id: "lost", Name: "Storefront", CoordinatorMachine: "m9"})
	w.fl.Hold(t, "m9", &pb.Project{Id: "away", Name: "Away", CoordinatorMachine: "m9"})
	w.fl.Homes.Lost(ctx, "lost", "linux-02")
	var audited []string
	w.r.Audit = func(_ context.Context, actor, action string, _ any) { audited = append(audited, actor+" "+action) }
	who := auth.Identity{UserID: "u1", Name: "Ann"}
	yes := true
	flags := func(id string) (*pb.Response, error) {
		res, _, err := w.r.Request(ctx, who, nil, &pb.Request{Method: "project.flags", Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: id, Archived: &yes}}})
		return res, err
	}

	res, err := flags("lost")
	if err != nil {
		t.Fatalf("archive a lost project: %v", err)
	}
	if pr := res.GetProject().GetProject(); !pr.Archived || pr.LostWith != "linux-02" || pr.CoordinatorState != "away" {
		t.Fatalf("the archived row = %v", pr)
	}
	if len(audited) != 1 || audited[0] != "u1 project.flags" {
		t.Fatalf("audited %v", audited)
	}
	if !w.fl.Homes.Row(ctx, "lost").Archived {
		t.Fatal("the kept row is not archived")
	}
	// The list takes the away rows with the archived flag asked for.
	for _, pr := range w.fl.Homes.AwayProjects(ctx) {
		if pr.Archived != (pr.Id == "lost") {
			t.Fatalf("listed away %s archived %v", pr.Id, pr.Archived)
		}
	}
	if _, err := flags("away"); err == nil {
		t.Fatal("the broker archived a project whose computer is only away")
	}
	if w.fl.Homes.Row(ctx, "away").Archived {
		t.Fatal("an away project's kept row was archived")
	}
}
