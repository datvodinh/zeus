package onhost

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// stored are the sealed objects under a blob folder.
func stored(dir string) []string {
	ents, _ := os.ReadDir(filepath.Join(dir, "objects"))
	var out []string
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), ".") {
			out = append(out, e.Name())
		}
	}
	return out
}

// A file of a project on its computer: the app sends it to the broker as always, the broker passes it on in pieces
// and keeps none of it, and the download comes back the same way.
func TestAFileOfAProjectOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host"}})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	host := b.StartCoordinator(kit.CoordStart)
	pr := onHost(t, app, "Shop")

	// Larger than one piece of the tunnel, so the body crosses in several.
	body := make([]byte, 1300<<10)
	_, _ = rand.Read(body)
	req, _ := http.NewRequest(http.MethodPost, b.URL+"/v1/files/"+pr.Id+"/upload?name="+url.QueryEscape("data.bin"), bytes.NewReader(body))
	req.Header.Set("Origin", b.URL)
	res, err := br.HTTP.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var up map[string]any
	_ = json.NewDecoder(res.Body).Decode(&up)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || up["size"] != float64(len(body)) {
		t.Fatalf("upload: %d %v", res.StatusCode, up)
	}
	get := func(path string, header ...string) (int, []byte) {
		req, _ := http.NewRequest(http.MethodGet, b.URL+path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		res, err := br.HTTP.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		got, _ := io.ReadAll(res.Body)
		return res.StatusCode, got
	}
	raw := "/v1/files/" + pr.Id + "/raw?path=" + url.QueryEscape(up["path"].(string))
	if st, got := get(raw); st != http.StatusOK || !bytes.Equal(got, body) {
		t.Fatalf("download: %d, %d bytes", st, len(got))
	}
	if st, got := get(raw, "Range", "bytes=10-19"); st != http.StatusPartialContent || !bytes.Equal(got, body[10:20]) {
		t.Fatalf("range: %d, %d bytes", st, len(got))
	}
	if st, _ := b.NewBrowser().Get(raw); st != http.StatusUnauthorized {
		t.Fatalf("without signing in: %d", st)
	}
	if st, _ := get("/v1/files/" + pr.Id + "/raw?path=nothing.txt"); st != http.StatusNotFound {
		t.Fatalf("a file that is not there: %d", st)
	}
	if n := stored(filepath.Join(b.DataDir, "blobs")); len(n) != 0 {
		t.Fatalf("the broker kept %d objects", len(n))
	}
	if n := stored(filepath.Join(host.State, "project", "blobs")); len(n) == 0 {
		t.Fatal("nothing stored on the project's computer")
	}
}

const workerMoves = `{"rules":[
 {"match":["You are continuing on another computer"],"steps":[
   {"tool":"Bash","input":{"command":"cat feature.txt; git log --format=%s -1; git status --porcelain | sort | tr '\\n' ';'","description":"Look at the work"}},
   {"text":"Picked up on the new computer."}]},
 {"match":["continue the tests"],"steps":[{"text":"Testing now."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: build"],"steps":[
   {"tool":"Bash","input":{"command":"echo 'line two' >> README.md && git add README.md && git -c user.name=agent -c user.email=agent@example.com commit -q -m 'Readme line' && echo 'new feature' > feature.txt && echo written","description":"Write the feature"}},
   {"text":"Feature written; tests next."}]}
]}`

// A thread of a project on its computer moves with its work: the checkpoint the first computer saves goes through
// the broker to the project's computer, sealed, and from there to the computer that carries on.
func TestAMoveOfAProjectOnItsComputerCarriesTheWork(t *testing.T) {
	_, co := kit.Origin(t, "a", "b")
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second, Args: []string{"-records-on-host"}})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	host := b.StartCoordinator(kit.CoordRepo)
	alpha := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["a"]}})
	var on string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == stack.CoordinatorName {
			on = mc.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repos: []string{"acme/web"}, CoordinatorMachine: on}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)

	th := kit.StartThread(t, app, pr.Id, "start: build")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	blobs := filepath.Join(host.State, "project", "blobs")
	stack.Eventually(t, 20*time.Second, "the checkpoint on the project's computer", func() bool { return len(stored(blobs)) == 1 })
	raw, _ := os.ReadFile(filepath.Join(blobs, "objects", stored(blobs)[0]))
	if !strings.HasPrefix(string(raw), "BLB1") || strings.Contains(string(raw), "new feature") {
		t.Fatal("the checkpoint is not sealed")
	}
	if n := stored(filepath.Join(b.DataDir, "blobs")); len(n) != 0 {
		t.Fatalf("the broker kept %d objects", len(n))
	}

	b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerMoves, Repos: map[string]string{"acme/web": co["b"]}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "continue the tests"}})
	app.Wait("thread:"+th.Id, 30*time.Second, "second turn", func(ev *pb.StreamEvent) bool {
		a := ev.GetAgentMessage()
		return a != nil && a.Text == "Testing now."
	})
	alpha.Proc.Kill()
	mv := app.Wait("thread:"+th.Id, 30*time.Second, "run moved", func(ev *pb.StreamEvent) bool { return ev.GetRunMoved() != nil }).GetRunMoved()
	if mv.From.MachineName != "alpha" || mv.To.MachineName != "beta" {
		t.Fatalf("moved %v", mv)
	}
	stack.Eventually(t, 60*time.Second, "picked up on beta", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Picked up on the new computer."
	})
	out := ""
	if tc := kit.ToolBy(app, th.Id, "Bash"); tc != nil {
		out = tc.Output
	}
	for _, want := range []string{"new feature", "Readme line", "?? feature.txt;"} {
		if !strings.Contains(out, want) {
			t.Fatalf("work on beta lacks %q:\n%s", want, out)
		}
	}
}
