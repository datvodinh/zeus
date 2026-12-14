package fleet

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker that kept its keys in its data folder is given OpenBao: the blob store's key is sealed by OpenBao and
// its plain file deleted, as are the vault's and the CA's key files, and what was stored before still reads. The
// setup token is gone once the workspace has an owner, and a broker that starts with OpenBao keeps it sealed.
func TestBrokerKeysStayInOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}})
	br, app := b.Owner()
	b.StartCoordinator(`{"rules":[{"match":["chat.message"],"steps":[{"text":"Noted."}]}]}`)
	pr := kit.NewProject(t, app, "Shop")
	const secret = "tok-e2e-keys-stay-0123456789abcdefgh"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "secret", Name: "deploy/token", Value: secret}})
	// The broker's own blob is the project's sealed backup: the project's files are on its computer.
	const plan = "the launch plan, written while the keys were files"
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: plan}})
	kit.ChatSays(t, app, pr.Id, "Noted.")
	kit.BackupKey(t, app)
	backup := kit.Backup(t, app, br, pr.Id, time.Time{})

	blobKey := filepath.Join(b.DataDir, "blobs", "blob.key")
	for _, f := range []string{blobKey, filepath.Join(b.DataDir, "vault.key"), filepath.Join(b.DataDir, "ca.key")} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("before OpenBao %s is a file: %v", filepath.Base(f), err)
		}
	}
	for _, f := range []string{"owner-setup-token", "owner-setup-token.sealed"} {
		if _, err := os.Stat(filepath.Join(b.DataDir, f)); !os.IsNotExist(err) {
			t.Fatalf("%s outlived the owner's sign-up: %v", f, err)
		}
	}

	b.RestartWith(bao...)
	for _, f := range []string{blobKey, filepath.Join(b.DataDir, "vault.key"), filepath.Join(b.DataDir, "ca.key")} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("%s is still on disk with OpenBao: %v", filepath.Base(f), err)
		}
	}
	sealed, err := os.ReadFile(blobKey + ".sealed")
	if err != nil || !strings.HasPrefix(string(sealed), "vault:v") {
		t.Fatalf("the blob key is not sealed by OpenBao: %v %q", err, sealed)
	}
	if _, got := br.Get("/v1/backups/" + pr.Id); !bytes.Equal(got, backup) {
		t.Fatal("a backup stored before reads differently")
	}
	b.Restart()
	if _, got := br.Get("/v1/backups/" + pr.Id); !bytes.Equal(got, backup) {
		t.Fatal("after a restart a backup reads differently")
	}
	if out := b.Proc.Output(); strings.Contains(out, secret) || strings.Contains(out, plan) {
		t.Fatal("a secret or a file reached the log")
	}

	// A broker that starts with OpenBao seals its setup token from the first start, and deletes it once claimed.
	fresh := stack.StartBroker(t, stack.Options{Args: bao})
	if _, err := os.Stat(filepath.Join(fresh.DataDir, "owner-setup-token")); !os.IsNotExist(err) {
		t.Fatalf("the setup token is on disk in the clear: %v", err)
	}
	if _, err := os.Stat(filepath.Join(fresh.DataDir, "owner-setup-token.sealed")); err != nil {
		t.Fatalf("no sealed setup token: %v", err)
	}
	fresh.Owner()
	if _, err := os.Stat(filepath.Join(fresh.DataDir, "owner-setup-token.sealed")); !os.IsNotExist(err) {
		t.Fatalf("the sealed setup token outlived the owner's sign-up: %v", err)
	}
}
