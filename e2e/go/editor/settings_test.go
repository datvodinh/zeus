package editor

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func choose(app *stack.App, id, editor string) error {
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{
		Machine: id, Decision: "update", Settings: &pb.MachineSettings{Editor: &editor},
	}})
	return err
}

// A worker started with no editor flag says which editors it found and offers none; you choose one on its page and it
// opens. Turned off, the open editor ends and the next one is refused, and turned on again it opens again.
func TestAnEditorTurnedOnFromThePageOpens(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "dev-box", ExtraEnv: []string{stack.EditorsOnPath(t)}})
	row := func() *pb.Machine { return machine(t, app, "dev-box") }
	id := row().Id
	if m := row(); m.Editor || !strings.Contains(strings.Join(m.Settings.GetEditors(), ","), "openvscode-server") || m.Settings.GetApplied().GetEditor() != "off" || !m.Settings.EditorAddress {
		t.Fatalf("before a choice: editor %v, settings %v", m.Editor, m.Settings)
	}
	applied := func(want string) {
		t.Helper()
		stack.Eventually(t, 20*time.Second, "the daemon says "+want, func() bool {
			m := row()
			return m.Settings.GetApplied().GetEditor() == want && m.Editor == (want != "off")
		})
	}

	app.StepUp()
	if err := choose(app, id, "openvscode-server"); err != nil {
		t.Fatal(err)
	}
	applied("openvscode-server")
	s := open(t, app, id)
	if res, page := get(t, http.MethodGet, s.Url, "", nil); res.StatusCode != http.StatusOK || !strings.Contains(page, "Fake editor (openvscode-server)") {
		t.Fatalf("page: %d %s", res.StatusCode, page)
	}

	if err := choose(app, id, "off"); err != nil {
		t.Fatal(err)
	}
	// At once, not when the daemon has answered.
	if _, err := app.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: id}}); err == nil || !strings.Contains(err.Error(), "offers no editor") {
		t.Fatalf("an editor that was turned off opened: %v", err)
	}
	if res, _ := get(t, http.MethodGet, s.Url, "", nil); res.StatusCode == http.StatusOK {
		t.Fatal("the open editor went on after it was turned off")
	}
	applied("off")

	if err := choose(app, id, "code-server"); err != nil {
		t.Fatal(err)
	}
	applied("code-server")
	if _, page := get(t, http.MethodGet, open(t, app, id).Url, "", nil); !strings.Contains(page, "Fake editor (code-server)") {
		t.Fatalf("the other editor: %s", page)
	}
	if rows := b.Strings(`SELECT detail->>'editor' FROM audit WHERE action = 'machine.settings' ORDER BY id`); strings.Join(rows, ",") != "openvscode-server,off,code-server" {
		t.Fatalf("audit has machine.settings for %v", rows)
	}
}

// microsoft stands in for VS Code's update service: its download is the stand-in editor, or spoiled on the way.
func microsoft(t *testing.T, spoiled bool) string {
	t.Helper()
	program, err := os.ReadFile(stack.Bin(t, "openvscode-server"))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if runtime.GOOS == "linux" {
		gz := gzip.NewWriter(&b)
		w := tar.NewWriter(gz)
		_ = w.WriteHeader(&tar.Header{Name: "code", Mode: 0o755, Size: int64(len(program)), Typeflag: tar.TypeReg})
		_, _ = w.Write(program)
		_, _ = w.Close(), gz.Close()
	} else {
		w := zip.NewWriter(&b)
		f, _ := w.Create("code")
		_, _ = f.Write(program)
		_ = w.Close()
	}
	sum := sha256.Sum256(b.Bytes())
	if spoiled {
		b.WriteByte(0)
	}
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("GET /api/update/{build}/stable/latest", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"url": srv.URL + "/archive", "sha256hash": hex.EncodeToString(sum[:])})
	})
	mux.HandleFunc("GET /archive", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(b.Bytes()) })
	return srv.URL
}

// A worker with no editor offers to install VS Code. Chosen with your passkey, it is downloaded, checked, turned on and
// opens, with nobody at the computer; a download that is not what it should be installs nothing and the row says why.
func TestAnEditorTheWorkerLacksIsInstalledWhenYouChooseIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	// Nothing is on the worker's PATH: an editor of this computer's own may be in any of its folders.
	bare := "PATH=" + t.TempDir()
	good := b.Pair(app, stack.MachineOpts{Name: "good-box", ExtraEnv: []string{bare, "DAEMON_EDITOR_DOWNLOADS=" + microsoft(t, false)}})
	b.Pair(app, stack.MachineOpts{Name: "bad-box", ExtraEnv: []string{bare, "DAEMON_EDITOR_DOWNLOADS=" + microsoft(t, true)}})
	b.Pair(app, stack.MachineOpts{Name: "never-box", ExtraEnv: []string{bare, "DAEMON_EDITOR_DOWNLOADS=off"}})
	id := machine(t, app, "good-box").Id
	if s := machine(t, app, "good-box").Settings; strings.Join(s.GetInstalls(), ",") != "vscode" || len(s.GetEditors()) != 0 {
		t.Fatalf("before a choice: %v", s)
	}
	if err := choose(app, machine(t, app, "never-box").Id, "vscode"); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("a worker that installs nothing took it: %v", err)
	}

	app.StepUp()
	for _, name := range []string{"good-box", "bad-box"} {
		if err := choose(app, machine(t, app, name).Id, "vscode"); err != nil {
			t.Fatal(err)
		}
	}
	stack.Eventually(t, 30*time.Second, "VS Code is installed and turned on", func() bool {
		m := machine(t, app, "good-box")
		return m.Editor && m.Settings.GetApplied().GetEditor() == "vscode" && len(m.Settings.Installs) == 0
	})
	if _, page := get(t, http.MethodGet, open(t, app, id).Url, "", nil); !strings.Contains(page, "Fake editor (code)") {
		t.Fatalf("page: %s", page)
	}
	if _, err := os.Stat(filepath.Join(good.State, "bin", "code")); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 30*time.Second, "the row says why", func() bool {
		m := machine(t, app, "bad-box")
		return !m.Editor && strings.Contains(m.Settings.GetErrors()["editor"], "SHA-256")
	})
	if rows := b.Strings(`SELECT detail->>'installs' FROM audit WHERE action = 'machine.settings' ORDER BY id`); strings.Join(rows, ",") != "true,true" {
		t.Fatalf("audit has installs for %v", rows)
	}
}
