package fleet

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerVia = `{"rules":[
 {"match":["start: big"],"steps":[
   {"tool":"Bash","input":{"command":"head -c 300000 /dev/urandom > big.bin && echo made","description":"Make a big file"}},
   {"text":"Made a big file."}]}
]}`

func online(app *stack.App, name string) bool {
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == name {
			return mc.Online
		}
	}
	return false
}

// A broker whose daemon URL is "via+<public address>" takes its computers on the app listener: only that address
// has to be open, as behind a tunnel that ends TLS in front of the broker. A computer pairs through it, comes
// online, does a thread's work and sends the checkpoint (a transfer beside its socket), and comes back after the
// broker restarts. What crosses the public address is the same TLS connection the daemon port takes, so a
// connection that is not one gets nothing: no request reaches the daemon routes without it.
func TestComputersReachTheBrokerThroughItsPublicAddress(t *testing.T) {
	_, co := kit.Origin(t, "a")
	b := stack.StartBroker(t, stack.Options{Via: true})
	br, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	coord := b.StartCoordinator(kit.CoordRepo)
	if !strings.HasPrefix(b.DaemonURL, "via+http://") {
		t.Fatalf("daemon URL %q", b.DaemonURL)
	}
	m := b.Pair(app, stack.MachineOpts{Name: "far-box", Role: "code", Scenario: workerVia, Repos: map[string]string{"acme/web": co["a"]}})
	raw, _ := os.ReadFile(filepath.Join(m.State, "machine.json"))
	if !strings.Contains(string(raw), b.DaemonURL) {
		t.Fatalf("the computer did not keep the public address: %s", raw)
	}

	th := kit.StartThread(t, app, pr.Id, "start: big")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	stack.Eventually(t, 20*time.Second, "the checkpoint arrives through the public address", func() bool {
		// The broker passes it on to the project's computer, which keeps it.
		ents, _ := os.ReadDir(filepath.Join(coord.State, "project", "blobs", "objects"))
		for _, e := range ents {
			if i, err := e.Info(); err == nil && !strings.HasPrefix(e.Name(), ".") && i.Size() > 300000 {
				return true
			}
		}
		return false
	})

	b.Restart()
	app = br.Open()
	stack.Eventually(t, 40*time.Second, "far-box back online after the broker restarts", func() bool { return online(app, "far-box") })

	// Plain HTTP inside the WebSocket is not a TLS connection: the broker ends it and serves nothing.
	ws, _, err := websocket.Dial(t.Context(), strings.Replace(b.URL, "http://", "ws://", 1)+"/v1/via", nil)
	if err != nil {
		t.Fatalf("dial the public address: %v", err)
	}
	defer func() { _ = ws.CloseNow() }()
	if err := ws.Write(t.Context(), websocket.MessageBinary, []byte("GET /v1/daemon HTTP/1.1\r\nHost: localhost\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	if _, body, err := ws.Read(t.Context()); err == nil && strings.Contains(string(body), "200") {
		t.Fatalf("a connection with no TLS was served: %q", body)
	}
}

// A computer paired on the daemon port moves to the public address with `daemon reach`: same key, same certificate,
// same computer. A broker with a plain daemon URL has no such door.
func TestAPairedComputerMovesToThePublicAddress(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	m := b.Pair(app, stack.MachineOpts{Name: "near-box", Role: "code"})
	r, err := http.Get(b.URL + "/v1/via")
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Body.Close()
	if r.StatusCode == http.StatusSwitchingProtocols || r.StatusCode == http.StatusOK {
		t.Fatalf("a broker with a plain daemon URL answered /v1/via with %d", r.StatusCode)
	}

	via := "via+" + b.URL
	b.RestartWith("-daemon-url", via)
	app = br.Open()
	m.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "near-box offline", func() bool { return !online(app, "near-box") })
	m.Reach(via)
	raw, _ := os.ReadFile(filepath.Join(m.State, "machine.json"))
	if !strings.Contains(string(raw), via) {
		t.Fatalf("the computer did not keep the public address: %s", raw)
	}
	m.Run()
	stack.Eventually(t, 20*time.Second, "near-box online through the public address", func() bool { return online(app, "near-box") })
	n := 0
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == "near-box" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d computers named near-box", n)
	}
}
