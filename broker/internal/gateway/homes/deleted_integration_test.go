//go:build integration

package homes

import (
	"context"
	"testing"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestNothingOfADeletedProjectIsTakenAgainAndItsInboxGoes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t, dbtest.Pool(t))
	ask := &pb.StreamEvent{Id: "ap:a1", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &pb.Approval{Id: "a1", Project: "p1"}}}}
	other := &pb.StreamEvent{Id: "ap:a2", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &pb.Approval{Id: "a2", Project: "p2"}}}}
	s.share(ctx, "linux", inboxStream, ask, 0, false)
	s.share(ctx, "linux", inboxStream, other, 0, false)
	if err := s.SetProjectHome(ctx, "p1", "linux"); err != nil {
		t.Fatal(err)
	}
	if err := s.Tombstone(ctx, "p1", "One", "linux", []string{"linux", "mac"}); err != nil {
		t.Fatal(err)
	}
	s.Forget(ctx, "p1")
	if kept := s.Kept(inboxStream, 0, 1<<40); len(kept) != 1 || kept[0].Id != "ap:a2" {
		t.Fatalf("the Inbox keeps %v, want only p2's approval", kept)
	}
	if s.Owner(ctx, "project", "p1") != "" {
		t.Fatal("the deleted project still has a home")
	}
	s.SaveProject(ctx, &pb.Project{Id: "p1", Name: "One"})
	s.share(ctx, "linux", inboxStream, ask, 0, false)
	s.share(ctx, "linux", projectsStream, &pb.StreamEvent{Id: "p:p1", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: &pb.Project{Id: "p1"}}}}, 0, false)
	if s.Row(ctx, "p1") != nil || len(s.Kept(inboxStream, 0, 1<<40)) != 1 || len(s.Kept(projectsStream, 0, 1<<40)) != 0 {
		t.Fatal("a row or an event of the deleted project was taken again")
	}
	s.Removed(ctx, "linux", "p1")
	if kept := s.Kept(projectsStream, 0, 1<<40); len(kept) != 1 || kept[0].GetProjectRemoved().GetId() != "p1" {
		t.Fatalf("the projects stream keeps %v, want project.removed", kept)
	}
	s.Untombstone(ctx, "p2")
	if !s.Deleted(ctx, "p1") || s.Deleted(ctx, "p2") {
		t.Fatal("the tombstones are wrong")
	}
}
