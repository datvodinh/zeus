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

// A connection's values are in OpenBao's key-value store, under the workspace's own path, and nowhere in the
// database, which keeps only each value's variable and hint; a run gets them from there, and a broker without
// OpenBao does not start. Nothing of a value reaches a log.
func TestValuesInOpenBao(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	const key = "tok-e2e-openbao-secret-0123456789abcdefgh"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy/token", Plain: true, Description: "The deploy service",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: key}},
	}})
	ws := b.Strings(`SELECT id FROM public.workspaces WHERE schema_name = current_schema()`)
	if len(ws) != 1 {
		t.Fatalf("workspaces: %v", ws)
	}
	if got := kit.BaoSecret(t, "workspaces/"+ws[0]+"/connectors/deploy/token"); got["DEPLOY_TOKEN"] != key {
		t.Fatalf("OpenBao holds %d values for the connection", len(got))
	}
	if cols := b.Strings(`SELECT table_name || '.' || column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND column_name IN ('value_sealed', 'sealed_as')`); len(cols) != 0 {
		t.Fatalf("the database still has sealed columns: %v", cols)
	}
	if hints := b.Strings(`SELECT key || '=' || hint FROM credential_values`); len(hints) != 1 || strings.Contains(hints[0], key) {
		t.Fatalf("the database keeps more than the variable and its hint: %d rows", len(hints))
	}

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
		t.Fatalf("the run did not get the stored value: %+v", runs[0])
	}
	if strings.Contains(b.Proc.Output(), key) || strings.Contains(m.Proc.Output(), key) {
		t.Fatal("a value leaked into a log")
	}

	b.Stop()
	p := stack.Start(t, "broker", stack.Bin(t, "broker"), []string{"BROKER_BAO_ADDR="},
		"-data", b.DataDir, "-db", b.DB, "-http", "127.0.0.1:0", "-daemon", "127.0.0.1:0")
	if err := p.Wait(30 * time.Second); err == nil || strings.Contains(err.Error(), "still running") {
		t.Fatalf("the broker started without OpenBao: %v", err)
	}
	if out := p.Output(); !strings.Contains(out, "OpenBao is required") {
		t.Fatalf("the log does not say why: %s", out)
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
