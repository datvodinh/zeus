package fleet

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker that kept its keys in its data folder is given OpenBao: the blob store's key is sealed by OpenBao and
// its plain file deleted, as are the vault's and the CA's key files, and what was stored before still reads. The
// setup token is gone once the workspace has an owner, and a broker that starts with OpenBao keeps it sealed.
func TestBrokerKeysStayInOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	const secret = "tok-e2e-keys-stay-0123456789abcdefgh"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "secret", Name: "deploy/token", Value: secret}})
	const plan = "the launch plan, written while the keys were files"
	path := uploadFile(t, b, br, pr.Id, "plan.txt", plan)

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
	if got := readFile(t, br, pr.Id, path); got != plan {
		t.Fatalf("a file stored before reads %q", got)
	}
	b.Restart()
	if got := readFile(t, br, pr.Id, path); got != plan {
		t.Fatalf("after a restart a file reads %q", got)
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

func uploadFile(t *testing.T, b *stack.Broker, br *stack.Browser, project, name, body string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, b.URL+"/v1/files/"+project+"/upload?name="+url.QueryEscape(name), strings.NewReader(body))
	req.Header.Set("Origin", b.URL)
	res, err := br.HTTP.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("upload %s: %d %v", name, res.StatusCode, out)
	}
	return out["path"].(string)
}

func readFile(t *testing.T, br *stack.Browser, project, path string) string {
	t.Helper()
	st, body := br.Get("/v1/files/" + project + "/raw?path=" + url.QueryEscape(path))
	if st != http.StatusOK {
		t.Fatalf("read %s: %d %s", path, st, body)
	}
	return string(body)
}
