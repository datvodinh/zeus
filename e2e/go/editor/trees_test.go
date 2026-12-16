package editor

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// workerScenario: "slow" holds its turn long enough to look at the editor while the agent works.
const workerScenario = `{"rules":[
 {"match":["start: slow"],"steps":[{"sleep_ms":15000},{"text":"done"}]},
 {"match":["start:"],"steps":[{"text":"done"}]}
]}`

// treesWorld is a project on the fake GitHub, its coordinator, and a code computer that offers an editor.
type treesWorld struct {
	b       *stack.Broker
	app     *stack.App
	gh      *codehost.Host
	project string
	box     *stack.Machine
	boxID   string
}

func newTreesWorld(t *testing.T) *treesWorld {
	t.Helper()
	gh := codehost.Start(t, "acme", "web", "billing")
	b := stack.StartBroker(t, stack.Options{Editor: true, Env: gh.Env()})
	_, app := b.Owner()
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: "acme/web", Name: "Web"}}).GetProject().GetProject()
	app.Subscribe("chat:"+pr.Id, "fleet", "inbox")
	b.StartCoordinator(kit.CoordRepo)
	box := b.Pair(app, stack.MachineOpts{
		Name: "box", Role: "code", Scenario: workerScenario, Repos: map[string]string{"acme/web": gh.Checkout("acme/web")},
		Args: []string{"-editor", stack.Bin(t, "openvscode-server")},
	})
	return &treesWorld{b: b, app: app, gh: gh, project: pr.Id, box: box, boxID: machine(t, app, "box").Id}
}

func (w *treesWorld) trees(t *testing.T) []*pb.EditorTree {
	t.Helper()
	return w.app.Do(&pb.Request_EditorTreesGet{EditorTreesGet: &pb.EditorTreesGet{Project: w.project}}).GetEditorTrees().GetTrees()
}

func (w *treesWorld) open(t *testing.T, req *pb.EditorOpen) (*pb.EditorSession, error) {
	t.Helper()
	req.Machine, req.Project = w.boxID, w.project
	res, err := w.app.Try(&pb.Request_EditorOpen{EditorOpen: req})
	return res.GetEditorSession(), err
}

func (w *treesWorld) tree(id string) string { return filepath.Join(w.box.State, "work", id) }

type workspace struct {
	Folders []struct {
		Name string `json:"name"`
		Path string `json:"path"`
	} `json:"folders"`
	Settings map[string]any `json:"settings"`
}

func readWorkspace(t *testing.T, s *pb.EditorSession) workspace {
	t.Helper()
	b, err := os.ReadFile(s.Folder)
	if err != nil {
		t.Fatalf("workspace file: %v", err)
	}
	var ws workspace
	if err := json.Unmarshal(b, &ws); err != nil {
		t.Fatalf("workspace %s: %v", b, err)
	}
	return ws
}

func readOnly(t *testing.T, s *pb.EditorSession) []string {
	t.Helper()
	ro, _ := readWorkspace(t, s).Settings["files.readonlyInclude"].(map[string]any)
	var out []string
	for k := range ro {
		out = append(out, k)
	}
	return out
}

// terminal runs git in the editor's terminal: in a folder, with the environment the daemon gave the server.
func terminal(t *testing.T, s *pb.EditorSession, dir string, args ...string) (string, bool) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"dir": dir, "args": args})
	res, raw := get(t, http.MethodPost, base(s)+"terminal", string(body), nil)
	var out struct {
		Out  string `json:"out"`
		Code int    `json:"code"`
	}
	if res.StatusCode != http.StatusOK || json.Unmarshal([]byte(raw), &out) != nil {
		t.Fatalf("terminal: %d %s", res.StatusCode, raw)
	}
	return out.Out, out.Code == 0
}

// The editor opens the agents' own git trees, one folder per thread named by its title, and never the synced copies
// of the project's files. editor.trees says which computer holds each tree; a tree that is not the project's is
// refused and written down; an older app that names one thread still gets that thread's tree.
func TestTheEditorOpensTheAgentsTrees(t *testing.T) {
	w := newTreesWorld(t)
	login := kit.StartThread(t, w.app, w.project, "start: fix login")
	docs := kit.StartThread(t, w.app, w.project, "start: docs")
	kit.WaitFinished(t, w.app, login.Id, 1)
	kit.WaitFinished(t, w.app, docs.Id, 1)

	trees := w.trees(t)
	for _, th := range []*pb.Thread{login, docs} {
		i := slices.IndexFunc(trees, func(x *pb.EditorTree) bool { return x.Thread == th.Id })
		if i < 0 {
			t.Fatalf("no tree for %s in %v", th.Title, trees)
		}
		if tr := trees[i]; tr.Title != th.Title || tr.Machine != w.boxID || tr.MachineName != "box" || tr.Branch != "thread/"+th.Id || tr.Active {
			t.Fatalf("tree %v", tr)
		}
	}
	if _, err := w.app.Try(&pb.Request_EditorTreesGet{EditorTreesGet: &pb.EditorTreesGet{Project: "p_nobody"}}); err == nil {
		t.Fatal("the trees of a project that does not exist")
	}

	// From the project: both trees, by title, nothing else.
	s, err := w.open(t, &pb.EditorOpen{Threads: []string{login.Id, docs.Id}})
	if err != nil {
		t.Fatal(err)
	}
	if !s.Workspace || !strings.Contains(s.Url, "&workspace=") || filepath.Base(s.Folder) != "trees.code-workspace" {
		t.Fatalf("session %v", s)
	}
	ws := readWorkspace(t, s)
	if len(ws.Folders) != 2 || ws.Folders[0].Name != login.Title || ws.Folders[0].Path != w.tree(login.Id) || ws.Folders[1].Name != docs.Title || ws.Folders[1].Path != w.tree(docs.Id) {
		t.Fatalf("folders %+v", ws.Folders)
	}
	if ws.Settings["chat.disableAIFeatures"] != true || ws.Settings["workbench.startupEditor"] != "none" || ws.Settings["security.workspace.trust.banner"] != "never" {
		t.Fatalf("settings %v", ws.Settings)
	}
	machineSettings := filepath.Join(w.box.State, "editor", "data", "Machine", "settings.json")
	if b, err := os.ReadFile(machineSettings); err != nil || !strings.Contains(string(b), `"chat.disableAIFeatures": true`) {
		t.Fatalf("the server's settings: %v %s", err, b)
	}
	if _, page := get(t, http.MethodGet, s.Url, "", nil); !strings.Contains(page, "Fake editor") {
		t.Fatalf("page %s", page)
	}

	// From a thread: its tree alone. An older app names the thread in thread: the same.
	one, err := w.open(t, &pb.EditorOpen{Threads: []string{docs.Id}})
	if err != nil || len(readWorkspace(t, one).Folders) != 1 || readWorkspace(t, one).Folders[0].Path != w.tree(docs.Id) {
		t.Fatalf("from a thread: %v %v", one, err)
	}
	old, err := w.open(t, &pb.EditorOpen{Thread: login.Id})
	if err != nil || !old.Workspace || readWorkspace(t, old).Folders[0].Path != w.tree(login.Id) {
		t.Fatalf("an older app's thread editor: %v %v", old, err)
	}

	// A thread that is not the project's is refused, and the refusal is in the audit log.
	_, err = w.open(t, &pb.EditorOpen{Threads: []string{login.Id, "th_nobody"}})
	var we *stack.RPCError
	if !errors.As(err, &we) || we.Code != "forbidden" || we.Reason != "tree" {
		t.Fatalf("err = %v, want forbidden with reason tree", err)
	}
	if rows := w.b.Strings(`SELECT detail->>'reason' FROM audit WHERE action = 'editor.refused'`); !slices.Contains(rows, "tree") {
		t.Fatalf("refusals %v", rows)
	}
}

// A tree is the agent's while it runs a turn: read-only in the editor, and git takes no commit in it. When the turn
// ends the tree is the person's to edit and commit.
func TestATreeIsReadOnlyWhileItsAgentRuns(t *testing.T) {
	w := newTreesWorld(t)
	slow := kit.StartThread(t, w.app, w.project, "start: slow")
	stack.Eventually(t, 60*time.Second, "the slow thread's tree", func() bool {
		st, err := os.Stat(filepath.Join(w.tree(slow.Id), ".git"))
		return err == nil && !st.IsDir()
	})
	s, err := w.open(t, &pb.EditorOpen{Threads: []string{slow.Id}})
	if err != nil {
		t.Fatal(err)
	}
	if ro := readOnly(t, s); !slices.Equal(ro, []string{w.tree(slow.Id) + "/**"}) {
		t.Fatalf("read-only %v while the agent works", ro)
	}
	commit := []string{"-c", "user.name=me", "-c", "user.email=me@example.com", "commit", "-q", "--allow-empty", "-m", "mine"}
	if out, ok := terminal(t, s, w.tree(slow.Id), commit...); ok || !strings.Contains(out, "is working in this folder") {
		t.Fatalf("a commit went in while the agent works: %s", out)
	}
	kit.WaitFinished(t, w.app, slow.Id, 1)
	stack.Eventually(t, 20*time.Second, "the tree editable again", func() bool { return len(readOnly(t, s)) == 0 })
	if out, ok := terminal(t, s, w.tree(slow.Id), commit...); !ok {
		t.Fatalf("commit after the turn: %s", out)
	}
}

// The editor pushes the thread's own branch through the broker's gate, with a permit for that branch written down
// with the person who opened it. main is the coordinator's: the push is refused before anything leaves. Another
// repository gets no permit, so its push never reaches GitHub.
func TestTheEditorPushesTheThreadsBranchOnly(t *testing.T) {
	w := newTreesWorld(t)
	th := kit.StartThread(t, w.app, w.project, "start: fix login")
	kit.WaitFinished(t, w.app, th.Id, 1)
	s, err := w.open(t, &pb.EditorOpen{Threads: []string{th.Id}})
	if err != nil {
		t.Fatal(err)
	}
	dir := w.tree(th.Id)
	if out, ok := terminal(t, s, dir, "-c", "user.name=me", "-c", "user.email=me@example.com", "commit", "-q", "--allow-empty", "-m", "Mine"); !ok {
		t.Fatalf("commit: %s", out)
	}
	if out, ok := terminal(t, s, dir, "push", "-q", "origin", "thread/"+th.Id); !ok {
		t.Fatalf("push: %s", out)
	}
	remote := filepath.Join(w.gh.Root, "acme", "web.git")
	if got := strings.TrimSpace(kit.GitOut(t, remote, "log", "-1", "--format=%s", "thread/"+th.Id)); got != "Mine" {
		t.Fatalf("the thread's branch on GitHub has %q", got)
	}
	mainBefore := kit.GitOut(t, remote, "rev-parse", "main")
	if out, ok := terminal(t, s, dir, "push", "-q", "origin", "HEAD:main"); ok || !strings.Contains(out, "push only to thread/"+th.Id) {
		t.Fatalf("a push to main: %s", out)
	}
	if kit.GitOut(t, remote, "rev-parse", "main") != mainBefore {
		t.Fatal("main moved")
	}
	if out, ok := terminal(t, s, dir, "push", "-q", w.gh.Web()+"/acme/billing.git", "HEAD:refs/heads/thread/"+th.Id); ok {
		t.Fatalf("a push to another repository went through: %s", out)
	}
	// GitHub saw the thread's branch pushed by the gate with an App token for acme/web alone, and nothing of billing.
	w.gh.Mu.Lock()
	asks, pushes, refused := slices.Clone(w.gh.TokenAsks), slices.Clone(w.gh.Pushes), slices.Clone(w.gh.Refused)
	w.gh.Mu.Unlock()
	for _, a := range asks {
		if !slices.Equal(a, []string{"acme/web"}) {
			t.Fatalf("a token reached past the thread's repository: %v", asks)
		}
	}
	billing := func(p string) bool { return strings.HasPrefix(p, "acme/billing") }
	if !slices.ContainsFunc(pushes, func(p string) bool { return strings.HasPrefix(p, "acme/web ghs_") }) ||
		slices.ContainsFunc(pushes, billing) || slices.ContainsFunc(refused, billing) {
		t.Fatalf("pushes %v refused %v", pushes, refused)
	}
}
