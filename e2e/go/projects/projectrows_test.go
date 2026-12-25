package projects

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const coordRows = `{"rules":[
 {"match":["chat.message","pick one"],"steps":[
   {"mcp":"request_decision","args":{"question":"Which **plan** for March?","options":["Small","Large"]}}]},
 {"match":["chat.message","hello"],"steps":[{"mcp":"post_message","args":{"text":"**Done.** The refunds are in ` + "`refunds.csv`" + `,\n- three of them"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

func rowIn(app *stack.App, id string, f func(*pb.Project) bool) *pb.Project {
	var got *pb.Project
	for _, ev := range app.Events("projects") {
		if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == id && f(p) {
			got = p
		}
	}
	return got
}

func waitRow(t *testing.T, app *stack.App, id, what string, f func(*pb.Project) bool) *pb.Project {
	t.Helper()
	var p *pb.Project
	stack.Eventually(t, 30*time.Second, what, func() bool {
		p = rowIn(app, id, f)
		return p != nil
	})
	return p
}

func listIDs(app *stack.App, archived bool) []string {
	var ids []string
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: archived}}).GetProjects().GetProjects() {
		ids = append(ids, p.Id)
	}
	return ids
}

// Projects are a chat list (contract 18): each has its own Mochi, the latest post as a plain preview, unread and
// open-question counts, and pin, mute and archive; every change arrives as the whole row on the projects stream.
func TestProjectsAreAChatList(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects")
	billing := kit.NewProject(t, app, "Billing")
	docs := kit.NewProject(t, app, "Docs")
	b.StartCoordinator(coordRows)

	hat := func(look string) string { return strings.Split(look, ".")[0] }
	if strings.Count(billing.Avatar, ".") != 2 || strings.Count(docs.Avatar, ".") != 2 || hat(billing.Avatar) == hat(docs.Avatar) {
		t.Fatalf("each project wears its own look: %q %q", billing.Avatar, docs.Avatar)
	}
	wear := func(look string) (string, error) {
		res, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: docs.Id, Name: "Docs", Avatar: look}})
		return res.GetProject().GetProject().GetAvatar(), err
	}
	if _, err := wear("dragon.sky"); err == nil {
		t.Fatal("an unknown look was accepted")
	}
	for look, now := range map[string]string{"wizard.grape": "wizard.grape", "chef-2": "chef.coral"} {
		if got, err := wear(look); err != nil || got != now {
			t.Fatalf("look after %q: %q, %v", look, got, err)
		}
	}

	// The coordinator's reply is the row's preview, as plain text; only posts that aren't yours count as unread.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: billing.Id, Text: "hello"}})
	row := waitRow(t, app, billing.Id, "the reply on the row", func(p *pb.Project) bool {
		return p.LastMessage != nil && p.LastMessage.From == "coordinator"
	})
	if row.LastMessage.Text != "Done. The refunds are in refunds.csv, three of them" || row.Unread != 1 {
		t.Fatalf("row %+v", row)
	}
	if ids := listIDs(app, false); len(ids) != 2 || ids[0] != billing.Id {
		t.Fatalf("latest message first: %v", ids)
	}

	// Reading the chat clears unread on every device.
	evs := app.Events("chat:" + billing.Id)
	app.Do(&pb.Request_ProjectRead{ProjectRead: &pb.ProjectRead{Project: billing.Id, Seq: evs[len(evs)-1].Seq}})
	waitRow(t, app, billing.Id, "read", func(p *pb.Project) bool { return p.Unread == 0 && p.LastMessage != nil })

	// A question counts on the row; its words stand in the Inbox and the chat, and the row keeps the last message.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: docs.Id, Text: "pick one"}})
	waitRow(t, app, docs.Id, "the question on the row", func(p *pb.Project) bool {
		return p.OpenQuestions == 1 && p.LastMessage.GetFrom() == "user" && p.LastMessage.GetText() == "pick one"
	})

	// Pinned rows come first; archived ones leave the list and are listed on their own.
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: billing.Id, Pinned: new(true)}})
	waitRow(t, app, billing.Id, "pinned", func(p *pb.Project) bool { return p.Pinned })
	if ids := listIDs(app, false); ids[0] != billing.Id {
		t.Fatalf("pinned first: %v", ids)
	}
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: docs.Id, Archived: new(true), Muted: new(true)}})
	waitRow(t, app, docs.Id, "archived", func(p *pb.Project) bool { return p.Archived && p.Muted && !p.Pinned })
	if ids := listIDs(app, false); len(ids) != 1 || ids[0] != billing.Id {
		t.Fatalf("archived still listed: %v", ids)
	}
	if ids := listIDs(app, true); len(ids) != 1 || ids[0] != docs.Id {
		t.Fatalf("archived list: %v", ids)
	}

	// A card you closed in the chat stays closed on the row every device gets.
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: billing.Id, Close: "repository"}})
	waitRow(t, app, billing.Id, "closed", func(p *pb.Project) bool { return slices.Equal(p.Closed, []string{"repository"}) && p.Pinned })
}
