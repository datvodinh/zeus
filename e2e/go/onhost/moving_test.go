package onhost

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// While a project moves to another computer its row says moving, with the computer it goes to, on the projects
// stream and in the list; ready once it lands there. A move that is called off says what the row said before.
// The computer it goes to is held up by a lock on its records, so the move lasts as long as the test needs.
func TestAMovingProjectSaysSo(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet", "inbox")
	b.StartCoordinator(coordBasic)
	mac := b.Pair(app, stack.MachineOpts{Name: "mac-studio", Role: "code", Scenario: workerBasic})
	pr := onHost(t, app, "Billing web")
	from := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id)[0]
	studio := ""
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "mac-studio" {
			studio = mc.Id
		}
	}
	// A project of its own opens mac-studio's records, so they can be held up before the move.
	app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("other"), MakeRepository: true, Name: "Other", CoordinatorMachine: studio}})
	schema := mac.RecordsSchema()
	stack.Eventually(t, 30*time.Second, "mac-studio's records", func() bool {
		return b.Strings(`SELECT count(*)::text FROM information_schema.tables WHERE table_schema = $1 AND table_name = 'file_uploads'`, schema)[0] == "1"
	})
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	hold, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hold.Exec(ctx, `LOCK TABLE `+schema+`.file_uploads IN EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	upd := &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, SessionVisibility: pr.SessionVisibility, CoordinatorMachine: studio}
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: upd})
	moving := rowAfter(t, app, pr.Id, 0, "the row says moving", func(p *pb.Project) bool { return p.CoordinatorState == "moving" })
	if moving.row.CoordinatorMachine != studio {
		t.Fatalf("moving to %q, want mac-studio %q", moving.row.CoordinatorMachine, studio)
	}
	if got := listed(t, app, pr.Id); got.CoordinatorState != "moving" || got.CoordinatorMachine != studio {
		t.Fatalf("the list says %q on %q during the move", got.CoordinatorState, got.CoordinatorMachine)
	}

	// mac-studio cannot take it in time: the move is called off and the row says what it said before.
	off := rowAfter(t, app, pr.Id, moving.seq, "the move called off", func(p *pb.Project) bool { return p.CoordinatorState != "moving" })
	if off.row.CoordinatorState != "ready" {
		t.Fatalf("after the move was called off the row says %q", off.row.CoordinatorState)
	}
	if got := listed(t, app, pr.Id).CoordinatorState; got != "ready" {
		t.Fatalf("after the move was called off the list says %q", got)
	}
	if home := b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id)[0]; home != from {
		t.Fatalf("the project is on %q after the move was called off", home)
	}

	// Let go: the next try lands, and the row says ready from mac-studio.
	_ = hold.Rollback(ctx)
	again := rowAfter(t, app, pr.Id, off.seq, "the second try says moving", func(p *pb.Project) bool { return p.CoordinatorState == "moving" })
	rowAfter(t, app, pr.Id, again.seq, "ready after the move", func(p *pb.Project) bool { return p.CoordinatorState == "ready" })
	stack.Eventually(t, 30*time.Second, "the project on mac-studio", func() bool {
		return b.Strings(`SELECT machine_id FROM project_homes WHERE project_id = $1`, pr.Id)[0] == studio
	})
	if got := listed(t, app, pr.Id); got.CoordinatorState != "ready" || got.CoordinatorMachine != studio {
		t.Fatalf("after the move the list says %q on %q", got.CoordinatorState, got.CoordinatorMachine)
	}
}

// seen is a project's row as the projects stream gave it, with its place there.
type seen struct {
	row *pb.Project
	seq uint64
}

// rowAfter waits for a row of the project on the projects stream after seq that f wants.
func rowAfter(t *testing.T, app *stack.App, id string, seq uint64, what string, f func(p *pb.Project) bool) seen {
	t.Helper()
	var got seen
	stack.Eventually(t, 60*time.Second, what, func() bool {
		for _, ev := range app.Events("projects") {
			if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == id && ev.Seq > seq && f(p) {
				got = seen{row: p, seq: ev.Seq}
				return true
			}
		}
		return false
	})
	return got
}

// listed is the project's row in project.list.
func listed(t *testing.T, app *stack.App, id string) *pb.Project {
	t.Helper()
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == id {
			return p
		}
	}
	t.Fatalf("no project %s in the list", id)
	return nil
}
