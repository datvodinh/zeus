package projects

import (
	"strings"
	"testing"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The project panel's Settings: every field is written as sent, checked like a new project's, and the list shows it.
// The repository is not a setting: a project keeps the one it was made with, and its repositories are that one.
// Nor is the old list of machines: a save lets a project use a machine only through allow_machines.
func TestProjectSettings(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Billing web")

	up := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{
		Id: pr.Id, Name: "  Billing  ", Instructions: "Ask before refunds", Repos: []string{"acme/billing"},
		Machines: []string{"mac-studio"}, SessionVisibility: "tree", Icon: "chart", Color: "teal",
	}}).GetProject().GetProject()
	if up.Id != pr.Id || up.Name != "Billing" || up.Instructions != "Ask before refunds" || up.SessionVisibility != "tree" ||
		up.Icon != "chart" || up.Color != "teal" || strings.Join(up.Repos, ",") != pr.Repository || up.Repository != pr.Repository || len(up.Machines) != 0 {
		t.Fatalf("updated %+v", up)
	}
	listed := app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects()
	if len(listed) != 1 || listed[0].Name != "Billing" || listed[0].Color != "teal" {
		t.Fatalf("listed %+v", listed)
	}
	// Clearing a field clears it; an empty visibility falls back to the default.
	up = app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Billing"}}).GetProject().GetProject()
	if up.SessionVisibility != "project" || strings.Join(up.Repos, ",") != pr.Repository || up.Instructions != "" || up.Icon != "" {
		t.Fatalf("cleared %+v", up)
	}
	for _, c := range []struct {
		what string
		u    *pb.ProjectUpdate
	}{
		{"no name", &pb.ProjectUpdate{Id: pr.Id, Name: " "}},
		{"bad visibility", &pb.ProjectUpdate{Id: pr.Id, Name: "x", SessionVisibility: "all"}},
		{"bad icon", &pb.ProjectUpdate{Id: pr.Id, Name: "x", Icon: "rocket"}},
		{"bad color", &pb.ProjectUpdate{Id: pr.Id, Name: "x", Color: "neon"}},
		{"no such project", &pb.ProjectUpdate{Id: "p_nope", Name: "x"}},
		{"another repository", &pb.ProjectUpdate{Id: pr.Id, Name: "x", Repository: "acme/web"}},
	} {
		if _, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: c.u}); err == nil {
			t.Fatalf("%s accepted", c.what)
		}
	}
}
