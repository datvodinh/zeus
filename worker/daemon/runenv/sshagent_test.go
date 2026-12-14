package runenv

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// openSSHKey is a new ed25519 key in OpenSSH form, and its public half as authorized_keys holds it.
func openSSHKey(t *testing.T) (private, public string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "deploy")
	if err != nil {
		t.Fatal(err)
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(block)), strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sp)))
}

func TestOnlyAPrivateKeyWithoutAPassphraseIsTakenForOne(t *testing.T) {
	t.Parallel()
	key, _ := openSSHKey(t)
	if _, ok := PrivateKey(key); !ok {
		t.Fatal("an OpenSSH private key was not taken for one")
	}
	if _, ok := PrivateKey("  \n" + key + "\n\n"); !ok {
		t.Fatal("a key with blank lines around it was not taken for one")
	}
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	locked, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"", "sk_live_0123456789", "-----BEGIN OPENSSH PRIVATE KEY-----\nnot a key\n-----END OPENSSH PRIVATE KEY-----", string(pem.EncodeToMemory(locked))} {
		if _, ok := PrivateKey(v); ok {
			t.Errorf("%.40q was taken for a key the agent can hold", v)
		}
	}
}

func TestTheRunsAgentListsItsKeysAndSignsWithThem(t *testing.T) {
	t.Parallel()
	key, public := openSSHKey(t)
	k, _ := PrivateKey(key)
	sock := filepath.Join(shortTemp(t), "ssh.sock")
	a, err := StartAgent(sock, map[string]any{"DEPLOY_KEY": k})
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(sock); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the socket: %v, mode %v; want 0600", err, fi.Mode().Perm())
	}
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	c := agent.NewClient(conn)
	keys, err := c.List()
	if err != nil || len(keys) != 1 {
		t.Fatalf("listed %v, %v", keys, err)
	}
	if got := strings.Fields(keys[0].String()); len(got) < 2 || !strings.HasPrefix(public, got[0]+" "+got[1]) || keys[0].Comment != "DEPLOY_KEY" {
		t.Fatalf("listed %q, want %q named DEPLOY_KEY", keys[0].String(), public)
	}
	sig, err := c.Sign(keys[0], []byte("data"))
	if err != nil || keys[0].Verify([]byte("data"), sig) != nil {
		t.Fatalf("sign: %v", err)
	}
	// Nothing on the socket hands a key out or takes one in.
	if err := c.Add(agent.AddedKey{PrivateKey: k}); err == nil {
		t.Error("the run added a key to its agent")
	}
	if err := c.RemoveAll(); err == nil {
		t.Error("the run removed its agent's keys")
	}
	_ = conn.Close()
	a.Close()
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("the socket is left after Close: %v", err)
	}
	if _, err := net.Dial("unix", sock); err == nil {
		t.Fatal("the agent still answers after Close")
	}
}

// shortTemp is a folder with a short path: a unix socket's path is limited to about 100 bytes.
func shortTemp(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("", "ra")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(d) })
	return d
}
