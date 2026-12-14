package logins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A broker that kept the vault's key in a file is given OpenBao: the secrets it stored move under a key that never
// leaves OpenBao, the key file is deleted, a secret stored from then on never touches it, and a run still
// gets its secret. Nothing of a secret reaches a log.
func TestCredentialsSealedByOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	const key = "tok-e2e-openbao-secret-0123456789abcdefgh"
	connection := func(name, key, value string) *pb.Request_CredentialSet {
		return &pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
			Kind: "connection", Name: name, Plain: true, Description: "The deploy service",
			Values: []*pb.CredentialValue{{Key: key, Value: value}},
		}}
	}
	app.Do(connection("deploy/token", "DEPLOY_TOKEN", key))

	// byOpenBao says, for each stored credential, whether OpenBao's Transit sealed it.
	byOpenBao := func() string {
		return strings.Join(b.Strings(`SELECT name || '=' || (substring(value_sealed from 1 for 7) = 'vault:v'::bytea)::text
			FROM credential_values ORDER BY name`), " ")
	}
	keyFile := filepath.Join(b.DataDir, "vault.key")
	if _, err := os.Stat(keyFile); err != nil || byOpenBao() != "deploy/token=false" {
		t.Fatalf("before OpenBao the key is a file: %v, sealed %q", err, byOpenBao())
	}

	b.RestartWith(bao...)
	if got := byOpenBao(); got != "deploy/token=true" {
		t.Fatalf("the stored key did not move to OpenBao: %q", got)
	}
	// The file key sealed nothing that is left, so the broker deleted it.
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) {
		t.Fatalf("the key file is still there once OpenBao sealed everything: %v", err)
	}
	b.Restart()
	app = br.Open()
	const xai = "sk-e2e-openbao-later-0123456789abcdef"
	app.Do(connection("stripe/key", "STRIPE_KEY", xai))
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) || byOpenBao() != "deploy/token=true stripe/key=true" {
		t.Fatalf("with OpenBao no key file comes back: %v, sealed %q", err, byOpenBao())
	}

	// The secret OpenBao opens is the one a run gets.
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(`{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	m := b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	app.Subscribe("schedules:" + pr.Id)
	sc := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Deploy", Every: "6h", Kind: "script", Notify: "never", Machine: "runner",
		Run: `test "$DEPLOY_TOKEN" = "` + key + `" && echo has-secret`, Secrets: []string{"deploy/token"},
	})
	if _, err := kit.ActSchedule(app, sc.Id, "run_now"); err != nil {
		t.Fatal(err)
	}
	runs := kit.WaitRuns(t, app, sc.Id, "the script ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if !strings.Contains(runs[0].Log, "has-secret") || strings.Contains(runs[0].Log, key) {
		t.Fatalf("the run did not get the stored secret: %+v", runs[0])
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
