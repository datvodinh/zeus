package runner

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"testing"

	"golang.org/x/crypto/ssh"
)

// A private key reaches the run through its SSH agent: it leaves the environment and the connectors, and each other
// value stays where it was.
func TestAPrivateKeyLeavesTheEnvironmentForTheAgent(t *testing.T) {
	t.Parallel()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	key := string(pem.EncodeToMemory(block))
	env := map[string]string{"DEPLOY_KEY": key, "TOKEN": "t0ken-value"}
	keys := takeKeys(env)
	if len(keys) != 1 || keys["DEPLOY_KEY"] == nil {
		t.Fatalf("keys for the agent: %v", keys)
	}
	if _, has := env["DEPLOY_KEY"]; has || env["TOKEN"] != "t0ken-value" {
		t.Fatalf("env after: %v", env)
	}
	if takeKeys(map[string]string{}) != nil {
		t.Error("no keys made an agent")
	}
}
