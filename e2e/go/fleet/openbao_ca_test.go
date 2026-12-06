package fleet

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A broker that kept its machine CA's key in a file is given OpenBao: the key moves into OpenBao and the file is
// not read again, the CA is the same, so a computer paired before stays paired, and what the CA signs from then
// on (a computer's certificate, a relay token) is signed by OpenBao.
func TestMachineCAKeyMovesToOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "before", Role: "code"})
	id := machineNamed(t, app, "before")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", Env: "dev", CoordinatorMachine: id}}).GetProject().GetProject()
	answers := func(app *stack.App, project, machine string) {
		t.Helper()
		stack.Eventually(t, 30*time.Second, "the computer answers a relayed call", func() bool {
			res, err := app.Try(hostInfo(project))
			return err == nil && res.GetRelayResult().GetHostInfo().GetMachine() == machine
		})
	}
	answers(app, pr.Id, id)
	keyFile, certFile := filepath.Join(b.DataDir, "ca.key"), filepath.Join(b.DataDir, "ca.pem")
	cert, err := os.ReadFile(certFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(keyFile); err != nil {
		t.Fatalf("before OpenBao the CA key is a file: %v", err)
	}

	b.RestartWith(bao...)
	if !strings.Contains(b.Proc.Output(), "ca.key is not read any more") {
		t.Fatal("the broker does not say the key file is left over")
	}
	// The file is gone for good: every signature from here on is OpenBao's.
	b.Stop()
	if err := os.Remove(keyFile); err != nil {
		t.Fatal(err)
	}
	b.Start()
	app = br.Open()
	app.Subscribe("fleet")
	if now, err := os.ReadFile(certFile); err != nil || !bytes.Equal(now, cert) {
		t.Fatalf("the CA changed: %v", err)
	}
	// The computer paired before comes back with a new certificate and takes a relay token, both signed in OpenBao
	// and checked against the CA it pinned.
	answers(app, pr.Id, id)
	// A computer pairs with no key file anywhere.
	b.Pair(app, stack.MachineOpts{Name: "after", Role: "code"})
	after := machineNamed(t, app, "after")
	pr2 := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Ledger", Env: "dev", CoordinatorMachine: after}}).GetProject().GetProject()
	answers(app, pr2.Id, after)
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) {
		t.Fatalf("with OpenBao no key file comes back: %v", err)
	}
}

// A broker that starts with OpenBao never has its machine CA's key on disk: the key is made in OpenBao, and a
// computer pairs and answers a relayed call all the same.
func TestMachineCAKeyIsMadeInOpenBao(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{Args: bao})
	_, app := b.Owner()
	app.Subscribe("fleet")
	if _, err := os.Stat(filepath.Join(b.DataDir, "ca.key")); !os.IsNotExist(err) {
		t.Fatalf("the CA key is on disk: %v", err)
	}
	if _, err := os.Stat(filepath.Join(b.DataDir, "ca.pem")); err != nil {
		t.Fatalf("the CA certificate: %v", err)
	}
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code"})
	id := machineNamed(t, app, "linux-1")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Billing", Env: "dev", CoordinatorMachine: id}}).GetProject().GetProject()
	if got := app.Do(hostInfo(pr.Id)).GetRelayResult().GetHostInfo().GetMachine(); got != id {
		t.Fatalf("the computer should answer for itself: %q", got)
	}
	if strings.Contains(b.Proc.Output(), "ca.key is not read any more") {
		t.Fatal("the broker warns about a key file that never was")
	}
}

// A broker whose CA was made with a key OpenBao does not have, and whose key file is gone, does not start: it
// would sign with a CA no computer pinned.
func TestMachineCAWithoutItsKeyStopsTheBroker(t *testing.T) {
	bao := kit.OpenBao(t)
	b := stack.StartBroker(t, stack.Options{})
	b.Stop()
	if err := os.Remove(filepath.Join(b.DataDir, "ca.key")); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"-data", b.DataDir, "-db", b.DB, "-http", "127.0.0.1:0", "-daemon", "127.0.0.1:0"}, bao...)
	p := stack.Start(t, "broker", stack.Bin(t, "broker"), nil, args...)
	if err := p.Wait(30 * time.Second); err == nil || strings.Contains(err.Error(), "still running") {
		t.Fatalf("the broker started without its CA key: %v", err)
	}
	if out := p.Output(); !strings.Contains(out, "machine CA") || !strings.Contains(out, "neither in OpenBao") {
		t.Fatalf("the log does not say why: %s", out)
	}
}
