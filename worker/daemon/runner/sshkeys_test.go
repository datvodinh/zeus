package runner

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"testing"

	"golang.org/x/crypto/ssh"

	pb "example.com/app/shared/gen/protocolv1"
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
	lease := &pb.Lease{Connectors: []*pb.LeasedConnector{{Name: "git", Hosts: []string{"git.example"}, Values: map[string]string{"GIT_KEY": key, "API": "a-value"}}}}
	keys := takeKeys(env, lease)
	if len(keys) != 2 || keys["DEPLOY_KEY"] == nil || keys["GIT_KEY"] == nil {
		t.Fatalf("keys for the agent: %v", keys)
	}
	if _, has := env["DEPLOY_KEY"]; has || env["TOKEN"] != "t0ken-value" {
		t.Fatalf("env after: %v", env)
	}
	if v := lease.Connectors[0].Values; len(v) != 1 || v["API"] != "a-value" {
		t.Fatalf("the connector keeps %v", v)
	}
	if takeKeys(map[string]string{}, nil) != nil {
		t.Error("no keys made an agent")
	}
}
