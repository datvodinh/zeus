package kit

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// BackupKey sets a recovery key, so the broker keeps a sealed backup of each project in its blob store: the one
// blob the broker keeps of a project, since the project's own files are on its computer.
func BackupKey(t *testing.T, app *stack.App) {
	t.Helper()
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())}})
}

// Backup is a project's sealed backup as the broker serves it, once it has one made after since and the project is
// at rest: the same bytes twice, three seconds apart.
func Backup(t *testing.T, app *stack.App, owner *stack.Browser, project string, since time.Time) []byte {
	t.Helper()
	var sealed []byte
	stack.Eventually(t, 90*time.Second, "a sealed backup of "+project+" at rest", func() bool {
		made := false
		for _, bk := range app.Do(&pb.Request_BackupList{BackupList: &pb.BackupList{}}).GetBackups().GetBackups() {
			made = made || (bk.Project == project && bk.Bytes > 0 && bk.AtMs > since.UnixMilli())
		}
		if !made {
			return false
		}
		st, body := owner.Get("/v1/backups/" + project)
		if st != http.StatusOK || len(body) == 0 {
			return false
		}
		time.Sleep(3 * time.Second)
		_, again := owner.Get("/v1/backups/" + project)
		sealed = body
		return bytes.Equal(body, again)
	})
	return sealed
}
