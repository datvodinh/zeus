package files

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

// A broker that kept its blobs (the projects' sealed backups) in its data folder is given an S3 bucket: the blobs
// it had move there, new ones go straight there, every one under its workspace's prefix and sealed, and each reads
// back as it was.
func TestBlobsInABucket(t *testing.T) {
	bucket := kit.NewBucket(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-backup-every=1s"}, Env: bucket.Env})
	br, app := b.Owner()
	b.StartCoordinator(`{"rules":[{"match":["chat.message"],"steps":[{"text":"Noted."}]}]}`)
	pr := kit.NewProject(t, app, "Shop")
	say := func(text string) {
		t.Helper()
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: text}})
		kit.ChatSays(t, app, pr.Id, "Noted.")
	}
	onDisk := func() int {
		t.Helper()
		entries, err := os.ReadDir(filepath.Join(b.DataDir, "blobs", "objects"))
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}

	const before = "the launch plan, written while blobs were on disk"
	say(before)
	kit.BackupKey(t, app)
	first := kit.Backup(t, app, br, pr.Id, time.Time{})
	had := onDisk()
	if had == 0 {
		t.Fatal("no blob on disk first")
	}

	b.RestartWith(bucket.Args...)
	if n := onDisk(); n != 0 {
		t.Fatalf("%d blobs stayed on disk", n)
	}
	if got := len(bucket.Objects()); got != had {
		t.Fatalf("the bucket has %d blobs, the disk had %d", got, had)
	}
	if _, body := br.Get("/v1/backups/" + pr.Id); !bytes.Equal(body, first) {
		t.Fatal("a backup that moved to the bucket reads differently")
	}

	const after = "the pricing page, said with the bucket in place"
	restarted := time.Now()
	app = br.Open()
	app.Subscribe("chat:" + pr.Id)
	stack.Eventually(t, 20*time.Second, "the project's computer is back", func() bool {
		_, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: after}})
		return err == nil
	})
	kit.ChatSays(t, app, pr.Id, "Noted.")
	second := kit.Backup(t, app, br, pr.Id, restarted)
	if onDisk() != 0 {
		t.Fatal("a new blob did not go to the bucket alone")
	}
	workspace := b.Strings(`SELECT id FROM workspaces`)[0]
	for key, sealed := range bucket.Objects() {
		if !strings.HasPrefix(key, workspace+"/") {
			t.Fatalf("blob %s is outside its workspace's prefix %s/", key, workspace)
		}
		if bytes.Contains(sealed, []byte(before)) || bytes.Contains(sealed, []byte(after)) {
			t.Fatalf("blob %s is in the bucket unsealed", key)
		}
	}

	// A restart finds them again.
	b.Restart()
	if _, body := br.Get("/v1/backups/" + pr.Id); !bytes.Equal(body, second) {
		t.Fatal("the backup reads differently after a restart")
	}
}
