package chat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// You choose a standby computer for a project (ADR 0007, contract 20): another of your computers that can run a
// coordinator. The project's row says which one it is, a change that names none keeps it, "none" turns it off, and
// moving the coordinator onto its standby leaves the project with no standby.
func TestChooseTheStandbyComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	b.Pair(app, stack.MachineOpts{Name: "db-node", Role: "capability", Commands: nodeCommands})
	lm, cm, node := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "db-node")

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	if pr.CoordinatorStandby != "" || pr.StandbyFor != "" {
		t.Fatalf("a new project has no standby: %q %q", pr.CoordinatorStandby, pr.StandbyFor)
	}
	update := func(name, machine, standby string) (*pb.Project, error) {
		res, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: name, CoordinatorMachine: machine, CoordinatorStandby: standby}})
		return res.GetProject().GetProject(), err
	}

	got, err := update("Kept", "", lm.Id)
	if err != nil || got.CoordinatorStandby != lm.Id || got.CoordinatorMachine != cm.Id {
		t.Fatalf("choosing linux-1 as the standby: %v, %v", got, err)
	}
	waitRow(t, app, pr.Id, "the row names the standby", func(p *pb.Project) bool { return p.CoordinatorStandby == lm.Id })
	if row := projectRow(t, app, pr.Id); row.CoordinatorStandby != lm.Id {
		t.Fatalf("the list names the standby: %q", row.CoordinatorStandby)
	}

	for what, id := range map[string]string{"the coordinator's own computer": cm.Id, "a capability node": node.Id, "a computer that does not exist": "m_nope"} {
		if _, err := update("Kept", "", id); err == nil || !strings.Contains(err.Error(), "bad_request") {
			t.Fatalf("a standby on %s: %v", what, err)
		}
	}
	// A refused choice changed nothing, and a change that names no standby keeps the one there is.
	if got, err = update("Renamed", "", ""); err != nil || got.Name != "Renamed" || got.CoordinatorStandby != lm.Id {
		t.Fatalf("a rename keeps the standby: %v, %v", got, err)
	}

	if got, err = update("Renamed", "", "none"); err != nil || got.CoordinatorStandby != "" {
		t.Fatalf("turning the standby off: %v, %v", got, err)
	}
	waitRow(t, app, pr.Id, "the row has no standby", func(p *pb.Project) bool { return p.CoordinatorStandby == "" })

	// The coordinator moves onto its standby: that computer is no standby of the project any more.
	if got, err = update("Renamed", "", lm.Id); err != nil || got.CoordinatorStandby != lm.Id {
		t.Fatalf("the standby again: %v, %v", got, err)
	}
	if got, err = update("Renamed", lm.Id, ""); err != nil || got.CoordinatorMachine != lm.Id || got.CoordinatorStandby != "" {
		t.Fatalf("moving onto the standby: %v, %v", got, err)
	}
	// Moving and naming the old computer as the standby in one change swaps the two.
	waitRow(t, app, pr.Id, "the project is on linux-1", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "ready"
	})
	stack.Eventually(t, 60*time.Second, "the swap", func() bool {
		got, err = update("Renamed", cm.Id, lm.Id)
		return err == nil
	})
	if got.CoordinatorMachine != cm.Id || got.CoordinatorStandby != lm.Id {
		t.Fatalf("swapping the coordinator and its standby: %v", got)
	}
}

// copyMark is the mark of the copy a computer keeps of a project, "" when it keeps none.
func copyMark(m *stack.Machine, project string) string {
	marks := map[string]struct {
		Mark string `json:"mark"`
	}{}
	if body, err := os.ReadFile(filepath.Join(m.State, "project", "copies", "marks.json")); err == nil {
		_ = json.Unmarshal(body, &marks)
	}
	if _, err := os.Stat(filepath.Join(m.State, "project", "copies", "objects", project)); err != nil {
		return ""
	}
	return marks[project].Mark
}

// A project's standby keeps a copy of it (ADR 0007): the broker has the project's computer give a snapshot whenever
// the project changed, and the standby keeps it sealed in one file beside its records, never in them. A standby that
// is turned off drops its copy.
func TestTheStandbyKeepsACopy(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s"}})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	first := ""
	stack.Eventually(t, 60*time.Second, "the standby has a copy", func() bool {
		first = copyMark(linux, pr.Id)
		return first != ""
	})

	const said = "Plan the launch with the purple elephants"
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: said}})
	app.Wait(chat, 60*time.Second, "coordinator idle", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.Id, "coordinator:") && ev.GetSessionState().GetState() == "idle"
	})
	// The copy follows the project: the same mark twice in a row, later than the first, is the copy of a project at rest.
	last := ""
	stack.Eventually(t, 60*time.Second, "the copy follows the project", func() bool {
		now := copyMark(linux, pr.Id)
		settled := now != "" && now != first && now == last
		last = now
		return settled
	})
	sealed, err := os.ReadFile(filepath.Join(linux.State, "project", "copies", "objects", pr.Id))
	if err != nil || len(sealed) < len(said) || bytes.Contains(sealed, []byte(said)) || bytes.Contains(sealed, []byte(pr.Id)) {
		t.Fatalf("the copy is sealed: %d bytes, %v", len(sealed), err)
	}
	// The copy is in no computer's records: the project's rows are on its own computer only.
	rows := b.Strings(`SELECT coalesce(sum((xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I.projects WHERE id = %L', nspname, $1::text), false, true, '')))[1]::text::int), 0)::text
		FROM pg_namespace WHERE nspname LIKE 'records\_%'`, pr.Id)
	if rows[0] != "1" {
		t.Fatalf("records that hold the project: %s", rows[0])
	}
	if p := projectRow(t, app, pr.Id); p.CoordinatorMachine != cm.Id || p.CoordinatorState != "ready" {
		t.Fatalf("the project stays where it is: %q %q", p.CoordinatorMachine, p.CoordinatorState)
	}

	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: "none"}})
	stack.Eventually(t, 60*time.Second, "a standby turned off drops its copy", func() bool { return copyMark(linux, pr.Id) == "" })
}
