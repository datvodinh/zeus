package files

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Files in the apps: you upload from the composer and send files with a message, the coordinator sees them and
// points at a file; the Files list, Recent, search, versions, moves, Recently Deleted, conflict copies, downloads
// with Range and thumbnails, and file.changed events for every change.
func TestFilesInTheApp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Shop")
	chat, files := "chat:"+pr.Id, "files:"+pr.Id
	app.Subscribe(files)
	c := b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","look at this"],"steps":[
	   {"mcp":"files_write","args":{"path":"notes/plan.md","text":"Ship on Monday"}},
	   {"mcp":"files_write","args":{"path":"notes/plan.md","text":"Ship on Friday\nfriday is final"}},
	   {"mcp":"files_write","args":{"path":"notes/a.md","text":"one"}},
	   {"mcp":"files_write","args":{"path":"notes/a.md","text":"two","if_version":0}},
	   {"mcp":"post_message","args":{"text":"Plan","files":["notes/plan.md"]}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)

	upload := func(name string, body []byte) map[string]any {
		req, _ := http.NewRequest(http.MethodPost, b.URL+"/v1/files/"+pr.Id+"/upload?name="+url.QueryEscape(name), bytes.NewReader(body))
		req.Header.Set("Origin", b.URL)
		res, err := br.HTTP.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("upload %s: %d %v", name, res.StatusCode, out)
		}
		return out
	}
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for x := range 400 {
		for y := range 200 {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 90, 255})
		}
	}
	var pngb bytes.Buffer
	_ = png.Encode(&pngb, img)
	up := upload("shot.png", pngb.Bytes())
	again := upload("shot.png", pngb.Bytes())
	day := time.Now().UTC().Format("2006-01-02")
	if up["path"] != "uploads/"+day+"/shot.png" || again["path"] != "uploads/"+day+"/shot 2.png" || up["mime"] != "image/png" {
		t.Fatalf("uploads %v %v", up, again)
	}

	// A message with an upload and a file already in the project.
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "look at this", Attachments: []*pb.ChatAttachment{
		{Ref: &pb.ChatAttachment_UploadId{UploadId: up["upload_id"].(string)}}, {Ref: &pb.ChatAttachment_Path{Path: again["path"].(string)}},
	}}})
	if _, err := app.Try(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Attachments: []*pb.ChatAttachment{{Ref: &pb.ChatAttachment_Path{Path: "nope.txt"}}}}}); err == nil {
		t.Fatal("attachment of a missing file accepted")
	}
	mine := app.Wait(chat, 10*time.Second, "your message", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "human"
	}).GetChatMessage()
	if len(mine.Files) != 2 || mine.Files[0].Mime != "image/png" || mine.Files[0].Size != int64(pngb.Len()) {
		t.Fatalf("message files %v", mine.Files)
	}
	plan := app.Wait(chat, 30*time.Second, "coordinator's file card", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Text == "Plan"
	}).GetChatMessage()
	if len(plan.Files) != 1 || plan.Files[0].Path != "notes/plan.md" || plan.Files[0].Mime != "text/markdown" {
		t.Fatalf("card %v", plan.Files)
	}
	var prompt string
	for _, tr := range kit.Calls(c.Calls(), "turn") {
		if p, _ := tr["prompt"].(string); strings.Contains(p, "look at this") {
			prompt = p
		}
	}
	if !strings.Contains(prompt, "Attached, in the project's files: uploads/"+day+"/shot.png, uploads/"+day+"/shot 2.png") {
		t.Fatalf("coordinator was not told: %s", prompt)
	}

	// The folder at the root, and Recent.
	list := func(req *pb.FilesList) map[string]*pb.FileEntry {
		req.Project = pr.Id
		out := map[string]*pb.FileEntry{}
		for _, e := range app.Do(&pb.Request_FilesList{FilesList: req}).GetFiles().GetFiles() {
			out[e.Path] = e
		}
		return out
	}
	root := list(&pb.FilesList{})
	if root["uploads"].GetKind() != "dir" || root["uploads"].ChildCount != 2 || !root["memory"].GetReadOnly() || root["README.md"] == nil || root["notes"].GetChildCount() != 3 {
		t.Fatalf("root %v", root)
	}
	recent := app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: pr.Id, Recursive: true, Order: "modified_desc", Limit: 4}}).GetFiles().GetFiles()
	if len(recent) != 4 || !strings.HasPrefix(recent[0].Path, "notes/") {
		t.Fatalf("recent %v", recent)
	}
	notes := list(&pb.FilesList{Prefix: "notes"})
	cp := notes["notes/a (conflict from coordinator).md"]
	if cp == nil || cp.ConflictOf != "notes/a.md" || notes["notes/plan.md"].GetVersion() != 2 || notes["notes/plan.md"].By.GetKind() != "coordinator" {
		t.Fatalf("notes %v", notes)
	}

	// Downloads with Range, earlier versions, thumbnails.
	get := func(p string, hdr ...string) (int, string, []byte) {
		req, _ := http.NewRequest(http.MethodGet, b.URL+p, nil)
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		res, err := br.HTTP.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, res.Header.Get("Content-Type"), body
	}
	if st, _, body := get("/v1/files/"+pr.Id+"/raw?path=notes/plan.md", "Range", "bytes=0-3"); st != 206 || string(body) != "Ship" {
		t.Fatalf("range %d %q", st, body)
	}
	// A note is text, so it is kept in git, which holds its history; the bucket keeps no earlier version of it.
	stack.Eventually(t, 15*time.Second, "the note on the integration branch", func() bool {
		got, ok := b.GitHub.File(pr.Repository, "zeus/integration", ".zeus/files/notes/plan.md")
		return ok && got == "Ship on Friday\nfriday is final"
	})
	vs := app.Do(&pb.Request_FileVersions{FileVersions: &pb.FileVersions{Project: pr.Id, Path: "notes/plan.md"}}).GetFileVersions().GetVersions()
	if len(vs) != 1 || vs[0].Version != 2 {
		t.Fatalf("versions %v", vs)
	}
	st, ct, body := get("/v1/files/" + pr.Id + "/thumb?path=" + url.QueryEscape(up["path"].(string)) + "&v=1")
	th, err := jpeg.Decode(bytes.NewReader(body))
	if st != 200 || ct != "image/jpeg" || err != nil || th.Bounds().Dx() != 132 || th.Bounds().Dy() != 66 {
		t.Fatalf("thumb %d %s %v", st, ct, err)
	}
	if st, _ := b.NewBrowser().Get("/v1/files/" + pr.Id + "/raw?path=notes/plan.md"); st != 401 {
		t.Fatalf("signed out download: %d", st)
	}
	// A page someone wrote opens sandboxed, never as the app.
	page := upload("page.html", []byte("<script>fetch('/v1/ws')</script>"))
	if res, err := br.HTTP.Get(b.URL + "/v1/files/" + pr.Id + "/raw?path=" + url.QueryEscape(page["path"].(string))); err != nil ||
		!strings.HasPrefix(res.Header.Get("Content-Security-Policy"), "sandbox") || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("page served without a sandbox: %v %v", err, res)
	} else {
		_ = res.Body.Close()
	}

	// Search: names, and lines with the matches marked, at most 3 per file.
	res := app.Do(&pb.Request_FilesSearch{FilesSearch: &pb.FilesSearch{Project: pr.Id, Query: "FRIDAY"}}).GetFileSearch()
	if len(res.Lines) != 2 || res.Lines[1].Line != 2 || len(res.Lines[1].Ranges) != 1 || res.Lines[1].Ranges[0].Start != 0 || res.Lines[1].Ranges[0].End != 6 {
		t.Fatalf("search lines %v", res.Lines)
	}
	if all := app.Do(&pb.Request_FilesSearch{FilesSearch: &pb.FilesSearch{Query: "shot"}}).GetFileSearch(); len(all.Names) != 2 || all.Names[0].Project != pr.Id {
		t.Fatalf("search names %v", all.Names)
	}

	// Move, delete to Recently Deleted, restore; a note in git moves on the branch.
	app.Do(&pb.Request_FileMove{FileMove: &pb.FileMove{Project: pr.Id, From: "notes/plan.md", To: "notes/roadmap.md"}})
	if _, err := app.Try(&pb.Request_FileMove{FileMove: &pb.FileMove{Project: pr.Id, From: "notes/roadmap.md", To: "memory/x.md"}}); err == nil {
		t.Fatal("moved into memory/")
	}
	app.Do(&pb.Request_FileDelete{FileDelete: &pb.FileDelete{Project: pr.Id, Path: "notes/roadmap.md"}})
	if tr := list(&pb.FilesList{})[".trash"]; tr == nil || tr.ChildCount != 1 {
		t.Fatalf("Recently Deleted %v", tr)
	}
	if d := list(&pb.FilesList{Prefix: ".trash/notes"})[".trash/notes/roadmap.md"]; d == nil || d.DeletedMs == 0 {
		t.Fatalf("deleted %v", d)
	}
	back := app.Do(&pb.Request_FileRestore{FileRestore: &pb.FileRestore{Project: pr.Id, Path: ".trash/notes/roadmap.md"}}).GetFile()
	if back.Path != "notes/roadmap.md" {
		t.Fatalf("restored %v", back)
	}
	stack.Eventually(t, 15*time.Second, "the restored note back on the integration branch", func() bool {
		_, ok := b.GitHub.File(pr.Repository, "zeus/integration", ".zeus/files/notes/roadmap.md")
		return ok
	})

	// The conflict copy becomes the file.
	kept := app.Do(&pb.Request_ConflictResolve{ConflictResolve: &pb.ConflictResolve{Project: pr.Id, CopyPath: cp.Path, Keep: "copy"}}).GetFile()
	if st, _, body := get("/v1/files/" + pr.Id + "/raw?path=notes/a.md"); kept.Path != "notes/a.md" || st != 200 || string(body) != "two" {
		t.Fatalf("kept the copy: %v %q", kept, body)
	}
	if list(&pb.FilesList{Prefix: "notes"})[cp.Path] != nil {
		t.Fatal("copy still listed")
	}

	// Every change was an event on files:<project>.
	changes := map[string]bool{}
	for _, ev := range app.Events(files) {
		if fc := ev.GetFileChanged(); fc != nil {
			changes[fc.Change+" "+fc.File.Path] = true
		}
	}
	for _, want := range []string{
		"created uploads/" + day + "/shot.png", "updated notes/plan.md", "moved notes/roadmap.md", "deleted .trash/notes/roadmap.md",
		"restored notes/roadmap.md", "created " + cp.Path, "updated notes/a.md",
	} {
		if !changes[want] {
			t.Fatalf("no file.changed %q in %v", want, changes)
		}
	}
}
