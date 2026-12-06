package chat

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The broker keeps a sealed backup of each project (ADR 0007): once the owner sets the public half of the key their
// recovery phrase makes, the project's computer seals a snapshot for it and the broker stores what it cannot read.
// The stored bytes have none of the chat in them, open with the private half as the contract says (section 20,
// Backup), and do not open with another key or as another project's backup. Nobody gets one without signing in.
func TestTheBrokerKeepsASealedBackup(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}})
	owner, app := b.Owner()
	app.Subscribe("projects", "fleet")
	b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	cm := machineNamed(t, app, stack.CoordinatorName)
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Kept", CoordinatorMachine: cm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	const said = "The harbor word is marzipan"
	stack.Eventually(t, 60*time.Second, "send", func() bool {
		_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: said}})
		return err == nil
	})
	answered(t, app, pr.Id, "Hello from the coordinator computer.")

	if got := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups(); got.PublicKey != "" || len(got.Backups) != 0 {
		t.Fatalf("no backup is made before a key is set: %v", got)
	}
	if _, err := app.Try(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: "bm90IGEga2V5"}}); err == nil {
		t.Fatal("a key that is not 32 bytes is refused")
	}
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub := base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
	if got := app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: pub}}).GetBackups(); got.PublicKey != pub {
		t.Fatalf("the key is set: %v", got)
	}

	// The backup settles once it has the whole exchange: the same sealed size twice is a project at rest.
	var sealed, plain []byte
	stack.Eventually(t, 90*time.Second, "the backup has the chat", func() bool {
		list := app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups()
		if len(list) != 1 || list[0].Project != pr.Id || list[0].Bytes == 0 || list[0].AtMs == 0 || list[0].KeyId == "" {
			return false
		}
		st, body := owner.Get("/v1/backups/" + pr.Id)
		if st != 200 {
			return false
		}
		out, err := openBackup(body, key, pr.Id)
		if err != nil {
			return false
		}
		sealed, plain = body, out
		return bytes.Contains(out, []byte(said)) && bytes.Contains(out, []byte("Hello from the coordinator computer."))
	})
	for _, text := range []string{said, "Hello from the coordinator", pr.Id, "Kept"} {
		if bytes.Contains(sealed, []byte(text)) {
			t.Fatalf("the broker's bytes have %q in them", text)
		}
	}
	if !bytes.Contains(plain, []byte("copy.head")) {
		t.Fatal("an opened backup starts with a copy's head")
	}
	other, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := openBackup(sealed, other, pr.Id); err == nil {
		t.Fatal("another key opens the backup")
	}
	if _, err := openBackup(sealed, key, "prj_other"); err == nil {
		t.Fatal("the backup opens as another project's")
	}
	if _, err := openBackup(sealed[:len(sealed)-40], key, pr.Id); err == nil {
		t.Fatal("a backup that was cut short opens")
	}
	if st, _ := b.NewBrowser().Get("/v1/backups/" + pr.Id); st != 401 {
		t.Fatalf("a backup without signing in: status %d", st)
	}
	if st, _ := owner.Get("/v1/backups/..%2Fbroker.key"); st != 404 {
		t.Fatalf("a path that is no project: status %d", st)
	}

	// A new key: the backup is made again for it, and the old key opens it no more.
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(other.PublicKey().Bytes())}})
	stack.Eventually(t, 90*time.Second, "the backup is sealed for the new key", func() bool {
		st, body := owner.Get("/v1/backups/" + pr.Id)
		if st != 200 {
			return false
		}
		_, err := openBackup(body, other, pr.Id)
		_, old := openBackup(body, key, pr.Id)
		return err == nil && old != nil
	})

	// Turned off: the broker deletes what it kept.
	if got := app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{}}).GetBackups(); got.PublicKey != "" || len(got.Backups) != 0 {
		t.Fatalf("backups are off and gone: %v", got)
	}
	if st, _ := owner.Get("/v1/backups/" + pr.Id); st != 404 {
		t.Fatalf("a backup after they were turned off: status %d", st)
	}
}

// openBackup opens a backup as the contract describes it: "BKP1", a data key sealed with HPKE (X25519, HKDF-SHA256,
// ChaCha20-Poly1305) under the info "project-backup-v1\n<project>", an 8-byte nonce prefix, then chunks under
// AES-256-GCM whose nonce is the prefix and the chunk's number and whose extra data is 1 for the last chunk, else 0.
func openBackup(sealed []byte, key *ecdh.PrivateKey, project string) ([]byte, error) {
	r := bytes.NewReader(sealed)
	head := make([]byte, 6)
	if _, err := io.ReadFull(r, head); err != nil || string(head[:4]) != "BKP1" {
		return nil, errors.New("not a backup")
	}
	box, prefix := make([]byte, binary.BigEndian.Uint16(head[4:])), make([]byte, 8)
	if _, err := io.ReadFull(r, box); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(r, prefix); err != nil {
		return nil, err
	}
	sk, err := hpke.NewDHKEMPrivateKey(key)
	if err != nil {
		return nil, err
	}
	data, err := hpke.Open(sk, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), []byte("project-backup-v1\n"+project), box)
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(data)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	var out []byte
	for n := uint32(0); ; n++ {
		var size [4]byte
		if _, err := io.ReadFull(r, size[:]); err != nil {
			return nil, errors.New("cut short")
		}
		chunk := make([]byte, binary.BigEndian.Uint32(size[:]))
		if _, err := io.ReadFull(r, chunk); err != nil {
			return nil, errors.New("cut short")
		}
		nonce := binary.BigEndian.AppendUint32(append([]byte(nil), prefix...), n)
		if last, err := gcm.Open(nil, nonce, chunk, []byte{1}); err == nil {
			return append(out, last...), nil
		}
		more, err := gcm.Open(nil, nonce, chunk, []byte{0})
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
}
