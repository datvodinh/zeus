package files

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const integration = "zeus/integration"

// Text is kept in git: the coordinator's note and an uploaded document are files on the project's integration branch
// under .zeus/files/, while a picture and a document holding a secret stay in the bucket. A file added on the branch
// outside the app shows in the apps' Files once you keep it, and a removal you keep takes it out.
func TestTextFilesAreKeptInGit(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Env: []string{"BROKER_PULL_POLL=1s"}})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Docs")
	repo := pr.Repository
	b.StartCoordinator(`{"rules":[
	 {"match":["chat.message","note it"],"steps":[
	   {"mcp":"files_write","args":{"path":"notes/plan.md","text":"# Plan\nShip on Friday\n"}}]},
	 {"match":["New event"],"steps":[{"sleep_ms":1}]}
	]}`)
	upload := func(name string, body []byte) string {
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
		p, _ := out["path"].(string)
		return p
	}
	onBranch := func(p string) (string, bool) { return b.GitHub.File(repo, integration, ".zeus/files/"+p) }
	listed := func() []string {
		var out []string
		for _, e := range app.Do(&pb.Request_FilesList{FilesList: &pb.FilesList{Project: pr.Id, Recursive: true}}).GetFiles().GetFiles() {
			out = append(out, e.Path)
		}
		return out
	}

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "note it"}})
	stack.Eventually(t, 20*time.Second, "the coordinator's note on the integration branch", func() bool {
		got, ok := onBranch("notes/plan.md")
		return ok && got == "# Plan\nShip on Friday\n"
	})

	doc := upload("brief.md", []byte("# Brief\nThe deploy key is in the connection \"prod\".\n"))
	pic := upload("shot.png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"))
	secret := upload("keys.md", []byte("aws AKIAIOSFODNN7EXAMPLE\n"))
	stack.Eventually(t, 20*time.Second, "the uploaded document on the integration branch", func() bool {
		_, ok := onBranch(doc)
		return ok
	})
	time.Sleep(2 * time.Second)
	for _, p := range []string{pic, secret} {
		if _, ok := onBranch(p); ok {
			t.Fatalf("%s reached git", p)
		}
		if !slices.Contains(listed(), p) {
			t.Fatalf("%s is not in the project's files: %v", p, listed())
		}
	}

	const survey = ".zeus/files/research/survey.md"
	b.GitHub.PutFile(repo, integration, survey, "# Survey\nadded by hand\n", "Add a survey")
	added := kit.HeldChange(t, app, survey)
	if slices.Contains(listed(), "research/survey.md") {
		t.Fatal("a file nobody kept is in Files")
	}
	kit.Keep(t, app, added, true)
	stack.Eventually(t, 30*time.Second, "the kept file in Files", func() bool { return slices.Contains(listed(), "research/survey.md") })
	b.GitHub.RemoveFile(repo, integration, survey, "Remove the survey")
	kit.Keep(t, app, kit.HeldChange(t, app, survey, added.Id), true)
	stack.Eventually(t, 30*time.Second, "the removed file gone from Files", func() bool { return !slices.Contains(listed(), "research/survey.md") })
}
