package logins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A broker that kept the vault's key in a file is given OpenBao: the keys it stored move under a key that never
// leaves OpenBao, the key file is not needed again, a key stored from then on never touches it, and a run still
// gets its key. Nothing of a key reaches a log.
func TestCredentialsSealedByOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	const key = "AIzaSyE2EOpenBaoSecret0123456789abcdefgh"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "google", Value: key}})

	// byOpenBao says, for each stored credential, whether OpenBao's Transit sealed it.
	byOpenBao := func() string {
		return strings.Join(b.Strings(`SELECT provider || '=' || (substring(value_sealed from 1 for 7) = 'vault:v'::bytea)::text
			FROM credentials WHERE kind = 'api_key' ORDER BY provider`), " ")
	}
	keyFile := filepath.Join(b.DataDir, "vault.key")
	if _, err := os.Stat(keyFile); err != nil || byOpenBao() != "google=false" {
		t.Fatalf("before OpenBao the key is a file: %v, sealed %q", err, byOpenBao())
	}

	b.RestartWith(bao...)
	if got := byOpenBao(); got != "google=true" {
		t.Fatalf("the stored key did not move to OpenBao: %q", got)
	}
	// The file key sealed nothing that is left, so the broker starts without it.
	b.Stop()
	if err := os.Remove(keyFile); err != nil {
		t.Fatal(err)
	}
	b.Start()
	app = br.Open()
	const xai = "xai-e2e-openbao-secret-0123456789abcdef"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "xai", Value: xai}})
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) || byOpenBao() != "google=true xai=true" {
		t.Fatalf("with OpenBao no key file comes back: %v, sealed %q", err, byOpenBao())
	}

	// The key OpenBao opens is the one a run gets.
	pr := kit.NewProject(t, app, "Gemini")
	b.StartCoordinator(coordGeminiGrok)
	m := b.Pair(app, stack.MachineOpts{Name: "gem", Role: "code", Scenario: workerGeminiGrok, Idle: 3 * time.Second})
	th := kit.StartThread(t, app, pr.Id, "start: gemini")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	launches := kit.Calls(m.Calls(), "acp_launch")
	if len(launches) != 1 || launches[0]["keys"].(map[string]any)["google"] != keyHash(key) {
		t.Fatalf("the run did not get the stored key: %v", launches)
	}
	for _, secret := range []string{key, xai} {
		if strings.Contains(b.Proc.Output(), secret) || strings.Contains(m.Proc.Output(), secret) {
			t.Fatal("a key leaked into a log")
		}
	}
}

// A broker told to keep its keys in OpenBao does not start when OpenBao refuses it: a wrong token is found at
// the start and not at the first lease.
func TestOpenBaoRefusedStopsTheBroker(t *testing.T) {
	bao := kit.OpenBao(t)
	bad := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(bad, []byte("not-a-token"), 0o600); err != nil {
		t.Fatal(err)
	}
	db := stack.FreshDB(t)
	p := stack.Start(t, "broker", stack.Bin(t, "broker"), nil,
		"-data", t.TempDir(), "-db", db, "-http", "127.0.0.1:0", "-daemon", "127.0.0.1:0", bao[0], bao[1], "-bao-token-file", bad)
	if err := p.Wait(30 * time.Second); err == nil || strings.Contains(err.Error(), "still running") {
		t.Fatalf("the broker started with a token OpenBao refuses: %v", err)
	}
	if out := p.Output(); !strings.Contains(out, "openbao") || !strings.Contains(out, "permission denied") {
		t.Fatalf("the log does not say why: %s", out)
	}
}
