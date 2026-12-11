package chat

import (
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// removeComputer removes a computer as Machines does, with its connection closed at once.
func removeComputer(t *testing.T, app *stack.App, id string) {
	t.Helper()
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "revoke"}})
}

// sayTo sends text to a project's chat until it is taken.
func sayTo(t *testing.T, a *stack.App, project, text string) {
	t.Helper()
	stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
		_, err := a.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: project, Text: text}})
		return err == nil
	})
}

// Removing a project's computer while its standby keeps a copy: the standby runs the project at once, long before
// the standby's wait, and keeps it, with nothing to go back to and no aside left for the removed computer.
func TestRemovingAComputerHandsItsProjectToTheStandby(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-standby-after=10m"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	app.Subscribe("chat:" + pr.Id)
	sayTo(t, app, pr.Id, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(linux, pr.Id)
		settled := now != "" && now == last
		last = now
		return settled
	})

	start := time.Now()
	removeComputer(t, app, cm.Id)
	waitRow(t, app, pr.Id, "the project runs on its standby and stays", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == "" && p.CoordinatorState == "ready" && p.LostWith == ""
	})
	if took := time.Since(start); took > time.Minute {
		t.Fatalf("the standby took over after %s, not at once", took)
	}
	stack.Eventually(t, 30*time.Second, "its records are on the standby, with no aside left", func() bool {
		return b.Strings(`SELECT machine_id FROM public.project_homes WHERE project_id = $1`, pr.Id)[0] == lm.Id &&
			len(b.Strings(`SELECT machine_id FROM public.project_asides WHERE project_id = $1`, pr.Id)) == 0
	})
	there := owner.Open()
	there.Subscribe("chat:" + pr.Id)
	stack.Eventually(t, 30*time.Second, "the chat on the standby has what was said", func() bool {
		return slices.Contains(there.Text("chat:"+pr.Id), "Hello from the coordinator computer.")
	})
	sayTo(t, there, pr.Id, "Second")
	answered(t, there, pr.Id, "Hello from linux-1.")
}

// A project its standby already runs, for a computer that is then removed, stays on the standby: it no longer waits
// to go back.
func TestRemovingTheComputerAStandbyRunsForKeepsItThere(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-standby-after=3s"}})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	app.Subscribe("chat:" + pr.Id)
	sayTo(t, app, pr.Id, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	stack.Eventually(t, 60*time.Second, "the standby keeps a copy", func() bool { return copyMark(linux, pr.Id) != "" })

	co.Proc.Stop()
	waitRow(t, app, pr.Id, "the project runs on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == cm.Id && p.CoordinatorState == "standby"
	})
	removeComputer(t, app, cm.Id)
	waitRow(t, app, pr.Id, "the project stays on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == "" && p.CoordinatorState == "ready"
	})
	if left := b.Strings(`SELECT machine_id FROM public.project_asides WHERE project_id = $1`, pr.Id); len(left) != 0 {
		t.Fatalf("asides left for the removed computer: %v", left)
	}
}

// Removing a project's computer with no standby and a backup: the project stays away, not lost, and is restored
// onto another computer, which runs it; nothing waits for the removed computer.
func TestARemovedComputersProjectIsRestored(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s", "-standby-every=1s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	sayTo(t, app, pr.Id, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	var kept *pb.Backup
	stack.Eventually(t, 90*time.Second, "the backup has the chat", func() bool {
		list := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		if len(list) != 1 || len(list[0].SealedKey) == 0 {
			return false
		}
		st, body := owner.Get("/v1/backups/" + pr.Id)
		plain, err := openBackup(body, phrase, pr.Id)
		kept = list[0]
		return st == 200 && err == nil && strings.Contains(string(plain), "Hello from the coordinator computer.")
	})

	removeComputer(t, app, cm.Id)
	stack.Eventually(t, 20*time.Second, "the project is away", func() bool { return projectRow(t, app, pr.Id).CoordinatorState == "away" })
	time.Sleep(3 * time.Second)
	if p := projectRow(t, app, pr.Id); p.LostWith != "" || p.CoordinatorState != "away" || p.CoordinatorMachine != cm.Id {
		t.Fatalf("a project with a backup, once its computer was removed: %v", p)
	}

	sk, err := hpke.NewDHKEMPrivateKey(phrase)
	if err != nil {
		t.Fatal(err)
	}
	data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+pr.Id), kept.SealedKey)
	if err != nil {
		t.Fatal(err)
	}
	box := app.Do(&pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: lm.Id}}).GetBoxKey()
	pk, err := hpke.DHKEM(ecdh.X25519()).NewPublicKey(box.Key)
	if err != nil {
		t.Fatal(err)
	}
	key, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("backup-restore-v1\n"+pr.Id+"\n"+lm.Id), data)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: pr.Id, Machine: lm.Id, Key: key}})
	waitRow(t, app, pr.Id, "the project runs where it was restored", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == "" && p.CoordinatorState == "ready"
	})
	stack.Eventually(t, 30*time.Second, "no aside is left for the removed computer", func() bool {
		return len(b.Strings(`SELECT machine_id FROM public.project_asides WHERE project_id = $1`, pr.Id)) == 0
	})
	there := owner.Open()
	there.Subscribe("chat:" + pr.Id)
	sayTo(t, there, pr.Id, "Second")
	answered(t, there, pr.Id, "Hello from linux-1.")
}

// Removing a project's computer with no standby copy and no backup (D5): the project stays listed away, lost with
// that computer by name, and read only; nothing restarts it. Archive takes it out of the list into the archived one.
func TestAProjectLostWithItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s"}})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	cm := machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Storefront", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	sayTo(t, app, pr.Id, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")

	removeComputer(t, app, cm.Id)
	waitRow(t, app, pr.Id, "the project is lost with its computer", func(p *pb.Project) bool {
		return p.LostWith == stack.CoordinatorName && p.CoordinatorState == "away" && p.CoordinatorMachine == cm.Id
	})
	if p := projectRow(t, app, pr.Id); p.LostWith != stack.CoordinatorName || p.CoordinatorState != "away" || p.Name != "Storefront" {
		t.Fatalf("the listed row: %v", p)
	}
	if _, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Anyone?"}}); err == nil {
		t.Fatal("a message was taken for a project lost with its computer")
	}
	time.Sleep(3 * time.Second)
	if got := hostOf(app, pr.Id); got != cm.Id {
		t.Fatalf("a lost project was started again on %q", got)
	}

	yes := true
	res := app.Do(&pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: pr.Id, Archived: &yes}}).GetProject().GetProject()
	if !res.Archived || res.LostWith != stack.CoordinatorName {
		t.Fatalf("the archived row: %v", res)
	}
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == pr.Id {
			t.Fatal("an archived lost project is still in the list")
		}
	}
	var archived *pb.Project
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{Archived: true}}).GetProjects().GetProjects() {
		if p.Id == pr.Id {
			archived = p
		}
	}
	if archived == nil || archived.LostWith != stack.CoordinatorName {
		t.Fatalf("the archived list has %v", archived)
	}
}
