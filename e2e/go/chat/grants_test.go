package chat

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const grantsCoord = `{"rules":[{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`

// grantSecret is the value no computer but the one that runs the script may see.
const grantSecret = "sk-or-grant-7781"

// question is what a computer that holds projects asks the control side, with the grant it signs for a secret.
type question struct {
	Method string            `json:"method"`
	Args   []json.RawMessage `json:"args"`
	Grant  *grantOf          `json:"grant,omitempty"`
}

type grantOf struct {
	Machine   string `json:"machine"`
	ExpiresMs int64  `json:"expires_ms"`
	Sig       []byte `json:"sig"`
}

// ask builds a question, with a grant d signs for machine when signed.
func ask(d *stack.RawDaemon, method, machine string, signed bool, args ...any) []byte {
	q := question{Method: method}
	for _, a := range args {
		raw, _ := json.Marshal(a)
		q.Args = append(q.Args, raw)
	}
	if signed {
		exp := time.Now().Add(time.Minute).UnixMilli()
		h := sha256.New()
		for _, a := range q.Args {
			h.Write([]byte(strconv.Itoa(len(a)) + ":"))
			h.Write(a)
		}
		msg := "secret-grant-v1\n" + method + "\n" + machine + "\n" + strconv.FormatInt(exp, 10) + "\n" + string(h.Sum(nil))
		q.Grant = &grantOf{Machine: machine, ExpiresMs: exp, Sig: d.Sign([]byte(msg))}
	}
	body, _ := json.Marshal(q)
	return body
}

// A secret of a project on its computer reaches the script on another computer that needs it, while the computer
// that holds the project only grants it and never has the value. Asking without a signed grant, or with one signed
// for another secret, gets a stand-in at most.
func TestASecretGoesOnlyToTheComputerThatRuns(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	coord := b.StartCoordinator(grantsCoord)
	b.Pair(app, stack.MachineOpts{Name: "runner", Role: "code", HostScripts: true})
	on, runner := machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "runner")
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{
		Kind: "connection", Name: "deploy/token", Plain: true, Description: "The deploy service",
		Values: []*pb.CredentialValue{{Key: "DEPLOY_TOKEN", Value: grantSecret}},
	}})
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "github_token", Value: grantSecret + "-github"}})
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Ops", CoordinatorMachine: on.Id}}).GetProject().GetProject()
	app.Subscribe("schedules:" + pr.Id)

	// 1. The script runs on the runner with the secret in its environment.
	sc := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Backup", Every: "6h", Kind: "script", Notify: "always", Machine: "runner",
		Run: `test "$DEPLOY_TOKEN" = "` + grantSecret + `" && echo has-key; echo done`, Secrets: []string{"deploy/token"},
	})
	if _, err := kit.ActSchedule(app, sc.Id, "run_now"); err != nil {
		t.Fatal(err)
	}
	runs := kit.WaitRuns(t, app, sc.Id, "the script ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })
	if r := runs[0]; !strings.Contains(r.Log, "has-key") || strings.Contains(r.Log, grantSecret) || r.MachineName != "runner" {
		t.Fatalf("the run %+v", r)
	}

	// 2. The grant is on record: the project's computer gave the runner that secret.
	rows := b.Strings(`SELECT actor || ' ' || (detail->>'machine') FROM audit WHERE action = 'secret.grant' AND detail->>'what' LIKE 'secret %'`)
	if len(rows) == 0 || rows[0] != "machine:"+on.Id+" "+runner.Id {
		t.Fatalf("grants on record: %v", rows)
	}

	// 3. Nothing the project's computer keeps holds the value.
	kept, err := filepath.Glob(filepath.Join(coord.State, "*"))
	if err != nil {
		t.Fatal(err)
	}
	for len(kept) > 0 {
		path := kept[0]
		kept = kept[1:]
		if more, err := os.ReadDir(path); err == nil {
			for _, e := range more {
				kept = append(kept, filepath.Join(path, e.Name()))
			}
			continue
		}
		if raw, err := os.ReadFile(path); err == nil && bytes.Contains(raw, []byte(grantSecret)) {
			t.Errorf("%s on the project's computer holds the secret", path)
		}
	}

	// 4. A computer that asks the broker itself. With no grant it is refused.
	rogue := b.Pair(app, stack.MachineOpts{Name: "rogue", Role: "code"})
	rogueID := machineNamed(t, app, "rogue").Id
	rogue.Proc.Stop()
	raw := rogue.Raw(b)
	if f := raw.Control(ask(raw, "leases.named", "", false, "github_token", "github")); f.ErrorCode != "forbidden" {
		t.Fatalf("a secret with no grant: %q %q %s", f.ErrorCode, f.ErrorMessage, f.Body)
	}
	// A grant signed for another secret does not fit this one.
	wrong := ask(raw, "leases.named", rogueID, true, "github_token", "other")
	wrong = bytes.Replace(wrong, []byte(`"other"`), []byte(`"github"`), 1)
	if f := raw.Control(wrong); f.ErrorCode != "forbidden" {
		t.Fatalf("a grant for another secret: %q %q %s", f.ErrorCode, f.ErrorMessage, f.Body)
	}
	// With its own grant it gets a stand-in, never the value.
	f := raw.Control(ask(raw, "leases.named", rogueID, true, "github_token", "github"))
	var got string
	if f.ErrorCode != "" || json.Unmarshal(f.Body, &got) != nil || !strings.HasPrefix(got, "stand-in:") || bytes.Contains(f.Body, []byte(grantSecret)) {
		t.Fatalf("a granted secret: %q %s", f.ErrorCode, f.Body)
	}
	// A run's secrets go only to the computer the grant names: signed for itself, it gets none meant for the runner.
	f = raw.Control(ask(raw, "credentials.lease_secrets", rogueID, true, runner.Id, map[string]any{"ID": "run_x", "Harness": "script"}, []string{"deploy/token"}, map[string]string{}))
	if f.ErrorCode != "" || strings.TrimSpace(string(f.Body)) != "{}" {
		t.Fatalf("secrets for a computer the grant does not name: %q %s", f.ErrorCode, f.Body)
	}
}
