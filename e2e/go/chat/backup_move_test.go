package chat

import (
	"bytes"
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker that kept its sealed backups as files in <data>/backups is given a bucket: at its first start the backups
// move into the blob store, sealed again by it under the workspace's prefix, the folder is left empty, the apps get
// the same backup, and a project whose computer is gone is restored from it.
func TestBackupsMoveToTheBucket(t *testing.T) {
	bucket := kit.NewBucket(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}, Env: bucket.Env})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	lm, cm := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	stack.Eventually(t, 60*time.Second, "send", func() bool {
		_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "First"}})
		return err == nil
	})
	answered(t, app, pr.Id, "Hello from the coordinator computer.")

	phrase, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(phrase.PublicKey().Bytes())}})
	var sealed []byte
	stack.Eventually(t, 90*time.Second, "the backup has the chat", func() bool {
		st, body := owner.Get("/v1/backups/" + pr.Id)
		if st != 200 {
			return false
		}
		plain, err := openBackup(body, phrase, pr.Id)
		sealed = body
		return err == nil && strings.Contains(string(plain), "Hello from the coordinator computer.")
	})

	// What an older broker left: the sealed backup as a file in <data>/backups, and nothing in the blob store.
	b.Stop()
	old := filepath.Join(b.DataDir, "backups")
	if err := os.MkdirAll(old, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, pr.Id), sealed, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(b.DataDir, "blobs", "objects", "backup-"+pr.Id)); err != nil {
		t.Fatalf("the backup was not in the blob store on disk: %v", err)
	}

	b.RestartWith(bucket.Args...)
	if entries, err := os.ReadDir(old); err == nil && len(entries) > 0 || err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the old backups folder still holds %v (%v)", entries, err)
	}
	workspace := b.Strings(`SELECT id FROM workspaces`)[0]
	kept, ok := bucket.Objects()[workspace+"/backup-"+pr.Id]
	if !ok {
		t.Fatalf("the bucket has no backup-%s under %s/", pr.Id, workspace)
	}
	if bytes.Contains(kept, sealed[:64]) {
		t.Fatal("the bucket holds the backup without the blob store's seal")
	}
	there := owner.Open()
	there.Subscribe("projects", "fleet")
	var listed *pb.Backup
	stack.Eventually(t, 30*time.Second, "the moved backup is listed and served", func() bool {
		list := there.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		st, body := owner.Get("/v1/backups/" + pr.Id)
		if len(list) != 1 || st != 200 || len(body) < 6 {
			return false
		}
		listed = list[0]
		_, err := openBackup(body, phrase, pr.Id)
		return err == nil && bytes.Equal(body[6:6+int(binary.BigEndian.Uint16(body[4:6]))], listed.SealedKey)
	})

	// The project's computer is gone: the moved backup restores it on linux-1.
	co.Proc.Stop()
	stack.Eventually(t, 30*time.Second, "the project's computer is away and linux-1 is back", func() bool {
		return !machineNamed(t, there, stack.CoordinatorName).Online && machineNamed(t, there, "linux-1").Online
	})
	sk, err := hpke.NewDHKEMPrivateKey(phrase)
	if err != nil {
		t.Fatal(err)
	}
	data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+pr.Id), listed.SealedKey)
	if err != nil {
		t.Fatal(err)
	}
	box := there.Do(&pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: lm.Id}}).GetBoxKey()
	pk, err := hpke.DHKEM(ecdh.X25519()).NewPublicKey(box.GetKey())
	if err != nil {
		t.Fatal(err)
	}
	key, err := hpke.Seal(pk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("backup-restore-v1\n"+pr.Id+"\n"+lm.Id), data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := there.Try(&pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: pr.Id, Machine: lm.Id, Key: key}}); err != nil {
		t.Fatalf("restore from the moved backup: %v", err)
	}
	waitRow(t, there, pr.Id, "the project runs where it was restored", func(p *pb.Project) bool {
		return p.CoordinatorMachine == lm.Id && p.CoordinatorState == "ready"
	})
	after := owner.Open()
	after.Subscribe("chat:" + pr.Id)
	stack.Eventually(t, 30*time.Second, "the restored chat has what was said", func() bool {
		return slices.Contains(after.Text("chat:"+pr.Id), "First")
	})
}
