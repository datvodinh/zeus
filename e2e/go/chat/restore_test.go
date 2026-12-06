package chat

import (
	"bytes"
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A project is restored from its backup (ADR 0007): its computer is gone and it has no standby. The app opens the
// backup's data key with the recovery phrase's key and seals it again for the computer that restores; the broker
// carries the sealed backup there and the project runs there with what was said, and answers. A key sealed for
// another computer or with the wrong phrase restores nothing, and a project whose computer is connected is not
// restored over. When the first computer comes back it puts its rows aside and the project stays where it is.
func TestAProjectIsRestoredFromItsBackup(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	b.Pair(app, stack.MachineOpts{Name: "linux-2", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-2", 1)})
	lm, other, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, "linux-2"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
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

	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	// The backup that will be restored has the whole exchange.
	var kept *pb.Backup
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
		return err == nil && strings.Contains(string(plain), "Hello from the coordinator computer.") &&
			bytes.Equal(body[6:6+int(binary.BigEndian.Uint16(body[4:6]))], kept.SealedKey)
	})

	// What the app does with the phrase: open the data key, seal it for the computer that restores.
	sealFor := func(key *ecdh.PrivateKey, machine, named string) []byte {
		t.Helper()
		sk, err := hpke.NewDHKEMPrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+pr.Id), kept.SealedKey)
		if err != nil {
			// The wrong phrase opens nothing; the app stops here. Some key is sent to see the computer refuse it too.
			data = make([]byte, 32)
		}
		box := app.Do(&pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: machine}}).GetBoxKey()
		if box.GetMachine() != machine || len(box.GetKey()) != 32 || len(box.GetCert()) == 0 || len(box.GetSig()) == 0 {
			t.Fatalf("the computer's box key: %v", box)
		}
		pk, err := hpke.DHKEM(ecdh.X25519()).NewPublicKey(box.Key)
		if err != nil {
			t.Fatal(err)
		}
		out, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("backup-restore-v1\n"+pr.Id+"\n"+named), data)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	restore := func(machine string, key []byte) error {
		_, err := app.Try(&pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: pr.Id, Machine: machine, Key: key}})
		return err
	}
	if err := restore(lm.Id, sealFor(phrase, lm.Id, lm.Id)); err == nil {
		t.Fatal("a project whose computer is connected was restored over")
	}

	co.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "the project's computer is away", func() bool {
		return !machineNamed(t, app, stack.CoordinatorName).Online
	})
	wrong, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := restore(lm.Id, sealFor(wrong, lm.Id, lm.Id)); err == nil {
		t.Fatal("the wrong phrase restored the project")
	}
	if err := restore(lm.Id, sealFor(phrase, other.Id, other.Id)); err == nil {
		t.Fatal("a key sealed for another computer restored the project")
	}
	if err := restore(lm.Id, sealFor(phrase, lm.Id, other.Id)); err == nil {
		t.Fatal("a key sealed as for another computer restored the project")
	}
	if got := hostOf(app, pr.Id); got != cm.Id {
		t.Fatalf("a refused restore moved the project to %q", got)
	}

	if err := restore(lm.Id, sealFor(phrase, lm.Id, lm.Id)); err != nil {
		t.Fatalf("restore: %v", err)
	}
	// The apps were told where it is restored while it was, and that it is away again after each refused one.
	stack.Eventually(t, 20*time.Second, "the project's states through the restores", func() bool {
		var states []string
		for _, ev := range app.Events("projects") {
			if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == pr.Id {
				states = append(states, p.CoordinatorState+" "+p.RestoringOn)
			}
		}
		at := slices.Index(states, "restoring "+lm.Id)
		return at >= 0 && slices.Contains(states[at:], "away ") && states[len(states)-1] == "ready "
	})
	waitRow(t, app, pr.Id, "the project runs where it was restored", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.StandbyFor == "" && p.CoordinatorState == "ready"
	})
	there := owner.Open()
	there.Subscribe(chat)
	stack.Eventually(t, 30*time.Second, "the restored chat has what was said", func() bool {
		got := there.Text(chat)
		return slices.Contains(got, "First") && slices.Contains(got, "Hello from the coordinator computer.")
	})
	// The chat says which backup it is, by its time of day.
	line := there.Wait(chat, 30*time.Second, "the restored line", func(ev *pb.StreamEvent) bool {
		return strings.HasPrefix(ev.GetQuietLine().GetText(), "Restored from the backup of ")
	}).GetQuietLine().Text
	if _, err := time.Parse("15:04", strings.TrimPrefix(strings.TrimPrefix(line, "Restored from the backup of "), "Yesterday ")); err != nil {
		t.Fatalf("the restored line %q: %v", line, err)
	}
	say(there, "Second")
	answered(t, there, pr.Id, "Hello from linux-1.")

	// The first computer is back: its rows are older than the project, so they are set aside and it stays.
	co.Run()
	stack.Eventually(t, 60*time.Second, "the first computer set its rows aside", func() bool {
		_, err := os.Stat(filepath.Join(co.State, "project", "copies", "objects", pr.Id+".aside"))
		return err == nil
	})
	if got := b.Strings(`SELECT machine_id FROM public.project_homes WHERE project_id = $1`, pr.Id)[0]; got != lm.Id {
		t.Fatalf("the project's records are on %q", got)
	}
	say(there, "Third")
	stack.Eventually(t, 60*time.Second, "it still answers where it was restored", func() bool {
		return len(slices.DeleteFunc(there.Text(chat), func(s string) bool { return s != "Hello from linux-1." })) == 2
	})
}
