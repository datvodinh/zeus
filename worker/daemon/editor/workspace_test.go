//go:build !windows

package editor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func readWorkspace(t *testing.T, path string) wsFile {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ws wsFile
	if err := json.Unmarshal(b, &ws); err != nil {
		t.Fatal(err)
	}
	return ws
}

func TestTheWorkspaceNamesEachTreeByItsTitleAndLeavesOutWhatIsNotHere(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	for _, d := range []string{"th_a", "th_b", "th_c", filepath.Join("projects", "p1")} {
		if err := os.MkdirAll(filepath.Join(work, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := New(Config{WorkDir: work})
	trees := []*pb.EditorTree{
		{Thread: "th_a", Title: "Fix login"},
		{Thread: "th_b", Title: "Fix login"},
		{Thread: "th_c"},
		{Thread: "th_gone", Title: "Elsewhere"},
		{Thread: "../p", Title: "Not an id"},
	}
	path := filepath.Join(t.TempDir(), workspaceName)
	busy := func(th string) bool { return th == "th_b" }
	if err := writeWorkspace(path, trees, s.treeDirs(trees), busy); err != nil {
		t.Fatal(err)
	}
	ws := readWorkspace(t, path)
	want := []wsFolder{
		{Name: "Fix login (th_a)", Path: filepath.Join(work, "th_a")},
		{Name: "Fix login (th_b)", Path: filepath.Join(work, "th_b")},
		{Name: "th_c", Path: filepath.Join(work, "th_c")},
	}
	if len(ws.Folders) != len(want) {
		t.Fatalf("folders = %v", ws.Folders)
	}
	for i := range want {
		if ws.Folders[i] != want[i] {
			t.Errorf("folder %d = %v, want %v", i, ws.Folders[i], want[i])
		}
	}
	ro, _ := ws.Settings["files.readonlyInclude"].(map[string]any)
	if len(ro) != 1 || ro[filepath.Join(work, "th_b")+"/**"] != true {
		t.Fatalf("read-only = %v, want only th_b's tree", ro)
	}
	if ws.Settings["chat.disableAIFeatures"] != true || ws.Settings["security.workspace.trust.banner"] != "never" || ws.Settings["security.workspace.trust.enabled"] != true {
		t.Fatalf("settings = %v", ws.Settings)
	}
}

func TestAWorkspaceWithNoTreeHereIsRefused(t *testing.T) {
	t.Parallel()
	s := New(Config{WorkDir: t.TempDir()})
	trees := []*pb.EditorTree{{Thread: "th_gone"}}
	if err := writeWorkspace(filepath.Join(t.TempDir(), workspaceName), trees, s.treeDirs(trees), nil); err == nil {
		t.Fatal("a workspace of no folder was written")
	}
}

func TestMachineSettingsKeepThePersonsOwnAndGoInTheServersDataFolder(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	p := machineSettingsFile([]string{"code", "serve-web"}, data)
	if p != filepath.Join(data, "data", "Machine", "settings.json") {
		t.Fatalf("path %s", p)
	}
	if cs := machineSettingsFile([]string{"/opt/code-server"}, data); cs != filepath.Join(data, "User", "settings.json") {
		t.Fatalf("code-server path %s", cs)
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o700)
	_ = os.WriteFile(p, []byte(`{"editor.fontSize": 15, "chat.disableAIFeatures": false}`), 0o600)
	if err := writeMachineSettings([]string{"code", "serve-web"}, data); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	b, _ := os.ReadFile(p)
	_ = json.Unmarshal(b, &got)
	if got["editor.fontSize"] != float64(15) || got["chat.disableAIFeatures"] != true || got["workbench.startupEditor"] != "none" {
		t.Fatalf("settings = %v", got)
	}
}

func TestArgsGiveEachServerTheDaemonsDataFolder(t *testing.T) {
	t.Parallel()
	vs := New(Config{Cmd: []string{"code", "serve-web"}, DataDir: "/d"})
	args, _ := vs.args("/s", "/e/x")
	if !containsPair(args, "--server-data-dir", "/d") {
		t.Errorf("VS Code: %v", args)
	}
	cs := New(Config{Cmd: []string{"code-server"}, DataDir: "/d"})
	args, _ = cs.args("/s", "/e/x")
	if !containsPair(args, "--user-data-dir", "/d") {
		t.Errorf("code-server: %v", args)
	}
}

func containsPair(args []string, k, v string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == k && args[i+1] == v {
			return true
		}
	}
	return false
}
