package projects

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	coordSaysHello = `{"rules":[{"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"}}}]},
 {"match":["chat.message"],"steps":[{"text":"Hello from the coordinator."}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}]}`
	workerKeepsWorking = `{"rules":[{"match":["start: build"],"steps":[{"text":"Working on it."},{"sleep_ms":120000},{"text":"Done."}]}]}`
)

func machineNamed(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

// listed says whether project.list names the project, among the archived ones or the others.
func listed(app *stack.App, id string, archived bool) bool {
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: archived}}).GetProjects().GetProjects() {
		if p.Id == id {
			return true
		}
	}
	return false
}

func refusedFor(t *testing.T, err error, code, reason string) {
	t.Helper()
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != code || re.Reason != reason {
		t.Fatalf("error = %v, want %s %s", err, code, reason)
	}
}

func deleteProject(app *stack.App, id string) error {
	_, err := app.Try(&pb.Request_ProjectDelete{ProjectDelete: &pb.ProjectDelete{Id: id}})
	return err
}

func archive(app *stack.App, id string) {
	yes := true
	app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: id, Archived: &yes}})
}

// recordsRows counts the rows of a project in every computer's records.
func recordsRows(b *stack.Broker, project string) string {
	return b.Strings(`SELECT coalesce(sum((xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I.projects WHERE id = %L', nspname, $1::text), false, true, '')))[1]::text::int), 0)::text
		FROM pg_namespace WHERE nspname LIKE 'records\_%'`, project)[0]
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// copyKept says whether a computer keeps a standby copy of a project.
func copyKept(m *stack.Machine, project string) bool {
	marks := map[string]json.RawMessage{}
	if body, err := os.ReadFile(filepath.Join(m.State, "project", "copies", "marks.json")); err == nil {
		_ = json.Unmarshal(body, &marks)
	}
	_, marked := marks[project]
	return marked || exists(filepath.Join(m.State, "project", "copies", "objects", project))
}

// Deleting a project (contract 18) needs a passkey from a moment ago and an archived project. Then its run stops,
// its records leave its computer, its standby's copy, its backup and the worker's folders go, every app hears
// project.removed and the list never names it again. Its repository is not touched.
func TestDeleteProject(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-backup-every=1s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet", "inbox")
	b.StartCoordinator(coordSaysHello)
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: workerKeepsWorking})
	cm, lm := machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "linux-1")
	repo := stack.NewRepository("storefront")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: repo, MakeRepository: true, Name: "Storefront", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Storefront", CoordinatorStandby: lm.Id}})
	app.Subscribe("chat:" + pr.Id)
	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})

	th := kit.StartThread(t, app, pr.Id, "start: build")
	stack.Eventually(t, 60*time.Second, "the run works", func() bool {
		runs := kit.RunsOf(t, app, th.Id)
		return len(runs) == 1 && runs[0].State == "running"
	})
	work := filepath.Join(linux.State, "work")
	stack.Eventually(t, 60*time.Second, "the thread's folders, the standby copy and the backup", func() bool {
		backups := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		return exists(filepath.Join(work, th.Id)) && exists(filepath.Join(work, "projects", pr.Id)) && copyKept(linux, pr.Id) && len(backups) == 1
	})

	b.SQL(`UPDATE web_sessions SET stepup_at = now() - interval '5 minutes'`)
	refusedFor(t, deleteProject(app, pr.Id), "forbidden", "passkey")
	app.StepUp()
	refusedFor(t, deleteProject(app, pr.Id), "conflict", "not_archived")
	refusedFor(t, deleteProject(app, "p_nope"), "not_found", "")
	if recordsRows(b, pr.Id) != "1" || !exists(filepath.Join(work, th.Id)) {
		t.Fatal("a refused delete deleted something")
	}

	archive(app, pr.Id)
	if err := deleteProject(app, pr.Id); err != nil {
		t.Fatalf("delete: %v", err)
	}
	app.Wait("projects", 30*time.Second, "project.removed", func(ev *pb.StreamEvent) bool {
		return ev.GetProjectRemoved().GetId() == pr.Id
	})
	if listed(app, pr.Id, false) || listed(app, pr.Id, true) {
		t.Fatal("the deleted project is still listed")
	}
	if n := recordsRows(b, pr.Id); n != "0" {
		t.Fatalf("records that still hold the project: %s", n)
	}
	stack.Eventually(t, 60*time.Second, "the run stops and the worker's folders, the copy and the backup go", func() bool {
		backups := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		st, _ := owner.Get("/v1/backups/" + pr.Id)
		return !exists(filepath.Join(work, th.Id)) && !exists(filepath.Join(work, "projects", pr.Id)) && !copyKept(linux, pr.Id) &&
			len(backups) == 0 && st == 404
	})
	if rows := b.Strings(`SELECT name FROM deleted_projects WHERE id = $1`, pr.Id); !slices.Equal(rows, []string{"Storefront"}) {
		t.Fatalf("tombstone %v", rows)
	}
	if rows := b.Strings(`SELECT detail->>'name' FROM audit WHERE action = 'project.deleted'`); !slices.Equal(rows, []string{"Storefront"}) {
		t.Fatalf("audit %v", rows)
	}
	if rows := b.Strings(`SELECT count(*)::text FROM project_homes WHERE project_id = $1`, pr.Id); rows[0] != "0" {
		t.Fatal("the broker still says where the project is")
	}
	// The repository is the git host's: it is still there, and free for a new project.
	stack.Eventually(t, 20*time.Second, "the repository is free", func() bool {
		for _, r := range app.Do(&pb.Request_RepositoryList{RepositoryList: &pb.RepositoryList{}}).GetRepositories().GetRepositories() {
			if r.Name == repo {
				return r.TakenBy == ""
			}
		}
		return false
	})
	refusedFor(t, deleteProject(app, pr.Id), "not_found", "")
}

// A project whose computer is away is deleted at once: the broker says project.removed itself and lists it no more,
// and the computer deletes its records when it is back, before it is asked anything else.
func TestDeleteProjectWhileAway(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(coordSaysHello)
	cm := machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("old-landing"), MakeRepository: true, Name: "Old landing", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hi"}})
	app.Wait("chat:"+pr.Id, 60*time.Second, "the coordinator answers", func(ev *pb.StreamEvent) bool {
		return ev.GetChatMessage().GetText() == "Hello from the coordinator."
	})
	archive(app, pr.Id)

	co.Proc.Stop()
	stack.Eventually(t, 60*time.Second, "the project is away", func() bool {
		for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: true}}).GetProjects().GetProjects() {
			if p.Id == pr.Id {
				return p.CoordinatorState == "away"
			}
		}
		return false
	})
	app.StepUp()
	if err := deleteProject(app, pr.Id); err != nil {
		t.Fatalf("delete while away: %v", err)
	}
	app.Wait("projects", 30*time.Second, "project.removed", func(ev *pb.StreamEvent) bool {
		return ev.GetProjectRemoved().GetId() == pr.Id
	})
	if listed(app, pr.Id, true) || recordsRows(b, pr.Id) != "1" {
		t.Fatal("while away: the project is listed, or its records already went")
	}

	co.Run()
	stack.Eventually(t, 60*time.Second, "the computer deletes the project when it is back", func() bool {
		return recordsRows(b, pr.Id) == "0" && len(b.Strings(`SELECT project_id FROM project_drops WHERE what = 'records'`)) == 0
	})
	time.Sleep(2 * time.Second)
	if listed(app, pr.Id, true) || listed(app, pr.Id, false) {
		t.Fatal("the project is listed again after its computer came back")
	}
}
