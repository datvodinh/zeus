package chat

import (
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/e2e/stack"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// olderDaemon is a daemon whose records stop one migration short of the newest: a computer that has not updated to
// the release that brought the last migration. It is built with the migrations capped at link time.
func olderDaemon(t *testing.T) (bin string, schema int64) {
	t.Helper()
	versions := stack.RecordsVersions(t)
	if len(versions) < 2 {
		t.Fatal("fewer than two migrations")
	}
	schema = versions[len(versions)-2]
	bin = filepath.Join(t.TempDir(), "daemon")
	cmd := exec.Command("go", "build", "-ldflags", "-X example.com/app/shared/db.upTo="+strconv.FormatInt(schema, 10), "-o", bin, "./cmd/daemon")
	cmd.Dir = filepath.Join(stack.Root, "worker", "daemon")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build the older daemon: %v\n%s", err, out)
	}
	return bin, schema
}

// ofItsTime: it has the coordinator on the core from before the last migration.
var ofItsTime = []string{"AGENT_CORE=0"}

// copySchema is the schema of the copy a computer keeps of a project, 0 when it keeps none.
func copySchema(m *stack.Machine, project string) int64 {
	marks := map[string]tunnel.CopyBegin{}
	if body, err := os.ReadFile(filepath.Join(m.State, "project", "copies", "marks.json")); err == nil {
		_ = json.Unmarshal(body, &marks)
	}
	return marks[project].Schema
}

// noScratchLeft fails when a computer left a schema it opened an older copy in.
func noScratchLeft(t *testing.T, b *stack.Broker) {
	t.Helper()
	if left := b.Strings(`SELECT nspname FROM pg_namespace WHERE starts_with(nspname, 'copy_forward_')`); len(left) != 0 {
		t.Fatalf("scratch schemas left: %v", left)
	}
}

// The project's computer has not updated to the last migration and its standby has: the standby's copy is on the
// older schema, and when the computer stays away the standby opens it forward and runs the project.
func TestTheStandbyTakesOverAcrossASchemaChange(t *testing.T) {
	bin, older := olderDaemon(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-standby-every=1s", "-standby-after=3s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.Pair(app, stack.MachineOpts{Name: stack.CoordinatorName, Role: "coordinator", Scenario: strings.Replace(sayHello, "%s", "the coordinator computer", 1), Daemon: bin, ExtraEnv: ofItsTime})
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)

	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: pr.Id, Name: "Kept", CoordinatorStandby: lm.Id}})
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	say := func(a *stack.App, text string) {
		t.Helper()
		stack.Eventually(t, 60*time.Second, "send "+text, func() bool {
			_, err := a.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}})
			return err == nil
		})
	}
	say(app, "First")
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	last := ""
	stack.Eventually(t, 60*time.Second, "the standby's copy is current", func() bool {
		now := copyMark(linux, pr.Id)
		settled := now != "" && now == last
		last = now
		return settled
	})
	if got := copySchema(linux, pr.Id); got != older {
		t.Fatalf("the standby's copy is on schema %d, want the older computer's %d", got, older)
	}

	co.Proc.Stop()
	waitRow(t, app, pr.Id, "the project runs on its standby", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == cm.Id && p.CoordinatorState == "standby"
	})
	there := owner.Open()
	there.Subscribe(chat)
	stack.Eventually(t, 30*time.Second, "the chat on the standby has what was said", func() bool {
		got := there.Text(chat)
		return slices.Contains(got, "First") && slices.Contains(got, "Hello from the coordinator computer.")
	})
	say(there, "Second")
	answered(t, there, pr.Id, "Hello from linux-1.")
	noScratchLeft(t, b)
}

// A backup made by a computer on the older schema is restored onto one on the newest: the copy opens forward.
func TestAnOlderBackupIsRestored(t *testing.T) {
	bin, older := olderDaemon(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.Pair(app, stack.MachineOpts{Name: stack.CoordinatorName, Role: "coordinator", Scenario: strings.Replace(sayHello, "%s", "the coordinator computer", 1), Daemon: bin, ExtraEnv: ofItsTime})
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "First"}})
	answered(t, app, pr.Id, "Hello from the coordinator computer.")

	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	var kept *pb.Backup
	var head tunnel.CopyBegin
	stack.Eventually(t, 90*time.Second, "the backup has the chat", func() bool {
		list := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		if len(list) != 1 || len(list[0].SealedKey) == 0 {
			return false
		}
		st, body := owner.Get("/v1/backups/" + pr.Id)
		if st != 200 {
			return false
		}
		plain, err := openBackup(body, phrase, pr.Id)
		kept = list[0]
		return err == nil && strings.Contains(string(plain), "Hello from the coordinator computer.") && backupHead(plain, &head)
	})
	if head.Schema != older {
		t.Fatalf("the backup is on schema %d, want the older computer's %d", head.Schema, older)
	}

	co.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "the project's computer is away", func() bool {
		return !machineNamed(t, app, stack.CoordinatorName).Online
	})
	sk, err := hpke.NewDHKEMPrivateKey(phrase)
	if err != nil {
		t.Fatal(err)
	}
	data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+pr.Id), kept.SealedKey)
	if err != nil {
		t.Fatal(err)
	}
	box := app.Do(&pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: lm.Id}}).GetBoxKey()
	pk, err := hpke.DHKEM(ecdh.X25519()).NewPublicKey(box.GetKey())
	if err != nil {
		t.Fatal(err)
	}
	key, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("backup-restore-v1\n"+pr.Id+"\n"+lm.Id), data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Try(&pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: pr.Id, Machine: lm.Id, Key: key}}); err != nil {
		t.Fatalf("restore a backup on schema %d: %v", older, err)
	}
	waitRow(t, app, pr.Id, "the project runs where it was restored", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "ready"
	})
	there := owner.Open()
	there.Subscribe(chat)
	stack.Eventually(t, 30*time.Second, "the restored chat has what was said", func() bool {
		got := there.Text(chat)
		return slices.Contains(got, "First") && slices.Contains(got, "Hello from the coordinator computer.")
	})
	there.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Second"}})
	answered(t, there, pr.Id, "Hello from linux-1.")
	noScratchLeft(t, b)
}

// backupHead reads the head of a backup's records into head.
func backupHead(plain []byte, head *tunnel.CopyBegin) bool {
	if len(plain) < 4 || len(plain)-4 < int(binary.BigEndian.Uint32(plain)) {
		return false
	}
	f := &pb.HostFrame{}
	if proto.Unmarshal(plain[4:4+binary.BigEndian.Uint32(plain)], f) != nil || f.Kind != tunnel.KindCopyHead {
		return false
	}
	return json.Unmarshal(f.Body, head) == nil
}
