package artifacts

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// boardWorker publishes a page that keeps rows and writes its first row; on "count" a script of the run changes the
// rows with the daemon's command; another thread reads them, and its write is refused.
const boardWorker = `{"rules":[
 {"match":["count: board"],"steps":[
   {"tool":"Bash","input":{"command":"\"$DAEMON_BIN\" artifact rows board -set count=3 -delete ship","description":"Count"}},
   {"text":"Counted."}]},
 {"match":["start: poke"],"steps":[
   {"mcp":"artifact_rows","args":{"artifact":"board"}},
   {"mcp":"artifact_rows","args":{"artifact":"board","set":{"ship":"never"}}},
   {"text":"Tried."}]},
 {"match":["start: board"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/board && printf '<!doctype html><title>Board</title><script src=\"/lib/bridge.js\"></script>\\n' > artifacts/board/index.html","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/board","kind":"html","title":"Release board"}},
   {"mcp":"artifact_rows","args":{"artifact":"board","set":{"ship":{"done":false}}}},
   {"text":"Published the board."}]}
]}`

// T4.2: a live page's rows: the agent writes them with artifact_rows, the app reads and changes them as the page's
// bridge does and every app hears the record again, a script of the run changes them with "daemon artifact rows",
// another thread reads them and its write is refused, and the content host serves the bridge's script.
func TestALivePageKeepsRowsEveryoneChanges(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Content: true})
	_, app := b.Owner()
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Release")
	m := b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: boardWorker})
	th := kit.StartThread(t, app, pr.Id, "start: board")
	kit.WaitFinished(t, app, th.Id, 1)
	chat := "chat:" + pr.Id
	rowsMs := func() int64 {
		return app.Latest(chat, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })["art:board"].GetArtifactChanged().GetArtifact().GetRowsMs()
	}
	rows := func() map[string]*pb.ArtifactRow {
		out := map[string]*pb.ArtifactRow{}
		for _, r := range app.Do(&pb.Request_ArtifactRows{ArtifactRows: &pb.ArtifactRows{Project: pr.Id, Name: "board"}}).GetArtifactRows().GetRows() {
			out[r.Key] = r
		}
		return out
	}

	if w := mcpCalls(m, "artifact_rows"); len(w) != 1 || w[0]["is_error"] == true {
		t.Fatalf("the agent's artifact_rows: %v", w)
	}
	if r := rows()["ship"]; r.GetValueJson() != `{"done": false}` || r.GetBy() != th.Title {
		t.Fatalf("the agent's row reads %v", r)
	}
	first := rowsMs()
	if first == 0 {
		t.Fatal("the apps were not told the rows changed")
	}

	put := app.Do(&pb.Request_ArtifactRowPut{ArtifactRowPut: &pb.ArtifactRowPut{Project: pr.Id, Name: "board", Key: "ship", ValueJson: `{"done":true}`}}).GetArtifactRow().GetRow()
	if put.GetValueJson() != `{"done": true}` || put.GetBy() == th.Title || put.GetBy() == "" {
		t.Fatalf("your row came back as %v", put)
	}
	stack.Eventually(t, 10*time.Second, "every app told of your row", func() bool { return rowsMs() > first })
	if _, err := app.Try(&pb.Request_ArtifactRowPut{ArtifactRowPut: &pb.ArtifactRowPut{Project: pr.Id, Name: "board", Key: "ship", ValueJson: "ship it"}}); err == nil {
		t.Fatal("a value that is not JSON was kept")
	}

	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "count: board"}})
	kit.WaitFinished(t, app, th.Id, 2)
	if got := rows(); len(got) != 1 || got["count"].GetValueJson() != "3" || got["count"].GetBy() != th.Title {
		t.Fatalf("after the script the rows are %v", got)
	}
	if ex := kit.Calls(m.Calls(), "exec"); len(ex) != 2 || ex[1]["ok"] != true {
		t.Fatalf("the script ran %v", ex)
	}

	other := kit.StartThread(t, app, pr.Id, "start: poke")
	kit.WaitFinished(t, app, other.Id, 1)
	w := mcpCalls(m, "artifact_rows")
	if len(w) != 3 || w[1]["is_error"] == true || !strings.Contains(w[1]["result"].(string), "count") {
		t.Fatalf("another thread reads the rows: %v", w)
	}
	if w[2]["is_error"] != true || !strings.Contains(w[2]["result"].(string), "changed by the thread that made it") {
		t.Fatalf("another thread's write: %v", w[2])
	}

	st, h, js := fetch(t, loopback, b.ContentURL+"/lib/bridge.js")
	if st != http.StatusOK || !strings.HasPrefix(h.Get("Content-Type"), "text/javascript") || !strings.Contains(js, "window.bridge") {
		t.Fatalf("the bridge's script: %d %v", st, h)
	}
}

// T4.3: your edit of a doc in the app is its next version, which every app shows, in your name; the thread that made
// it keeps it, and an edit of a version that is no longer live is refused with what to do.
func TestYourEditIsTheNextVersion(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Notes")
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: notesWorker})
	th := kit.StartThread(t, app, pr.Id, "start: notes")
	kit.WaitFinished(t, app, th.Id, 1)

	edit := &pb.ArtifactEdit{Project: pr.Id, Name: "notes", Base: 1, Text: "# Notes\n\nShip on Tuesday.\n"}
	a := app.Do(&pb.Request_ArtifactEdit{ArtifactEdit: edit}).GetArtifactEdited().GetArtifact()
	if a.GetVersion() != 2 || a.GetThread() != th.Id || !strings.HasPrefix(a.GetNote(), "Edited by ") {
		t.Fatalf("the edit made %v", a)
	}
	chat := "chat:" + pr.Id
	app.Wait(chat, 10*time.Second, "every app shows v2", func(ev *pb.StreamEvent) bool {
		return ev.Id == "art:notes" && ev.GetArtifactChanged().GetArtifact().GetVersion() == 2
	})
	if st, _, body := get(t, br, b.URL+"/v1/artifacts/"+pr.Id+"/notes/raw"); st != http.StatusOK || body != edit.Text {
		t.Fatalf("the live version: %d %q", st, body)
	}
	if _, err := app.Try(&pb.Request_ArtifactEdit{ArtifactEdit: edit}); err == nil || !strings.Contains(err.Error(), "v2 of notes came in while you edited v1") {
		t.Fatalf("an edit of v1: %v", err)
	}
}

const notesWorker = `{"rules":[
 {"match":["start: notes"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/notes && printf '# Notes\\n\\nShip on Monday.\\n' > artifacts/notes/index.md","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/notes","kind":"doc","title":"Notes"}},
   {"text":"Published the notes."}]}
]}`
