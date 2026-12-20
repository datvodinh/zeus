package codehost_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The owner makes the broker's GitHub App from the app, not the terminal: the broker's link goes to GitHub, the
// callback makes the App, keeps its id and key in OpenBao's secret/broker and sends the browser on to install it,
// and the broker starts over with the App. Nothing secret reaches the browser or a log.
func TestGitHubAppFromTheApp(t *testing.T) {
	gh := codehost.Start(t, stack.RepoOwner, "web")
	b := stack.StartBroker(t, stack.Options{Env: githubEnv(gh)})
	br, _ := b.Owner()

	st, body := br.Get("/v1/github/app")
	if st != http.StatusOK || !strings.Contains(string(body), `"configured":false`) {
		t.Fatalf("status before: %d %s", st, body)
	}
	st, body = br.Post("/v1/github/app/begin", map[string]string{"org": stack.RepoOwner, "name": "zeus-app"})
	if st == http.StatusPreconditionRequired {
		br.StepUp()
		st, body = br.Post("/v1/github/app/begin", map[string]string{"org": stack.RepoOwner, "name": "zeus-app"})
	}
	if st != http.StatusOK {
		t.Fatalf("begin: %d %s", st, body)
	}
	link := jsonField(t, body, "url")
	if st, _ := br.Post("/v1/github/app/begin", map[string]string{}); st != http.StatusConflict {
		t.Fatalf("a second link while one waits: %d", st)
	}

	if st, page := browse(t, link); st != http.StatusOK || !strings.Contains(page, "Install the App") {
		t.Fatalf("back from GitHub, on to the install page: %d %s", st, page)
	}
	stack.Eventually(t, 60*time.Second, "the broker restarts with the App", func() bool {
		res, err := br.HTTP.Get(b.URL + "/v1/github/app")
		if err != nil {
			return false
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode == http.StatusOK && strings.Contains(string(body), `"configured":true`) &&
			strings.Contains(string(body), gh.Web()+"/apps/"+gh.Apps.Slug+"/installations/new")
	})

	if got := kit.BaoSecret(t, "broker"); got["BROKER_GITHUB_APP_ID"] != gh.AppID() || got["BROKER_GITHUB_APP_KEY_B64"] == "" {
		t.Fatalf("OpenBao's secret/broker holds %d settings, id %q", len(got), got["BROKER_GITHUB_APP_ID"])
	}
	app := br.Open()
	list := app.Do(&pb.Request_RepositoryList{RepositoryList: &pb.RepositoryList{}}).GetRepositories()
	names := []string{}
	for _, r := range list.GetRepositories() {
		names = append(names, r.Name)
	}
	if !list.GetApp() || !strings.Contains(strings.Join(names, " "), stack.RepoOwner+"/web") {
		t.Fatalf("repositories through the new App: %+v", list)
	}
	if st, _ := br.Post("/v1/github/app/begin", map[string]string{}); st != http.StatusConflict {
		t.Fatalf("begin once the broker has an App: %d", st)
	}
	seen := b.Proc.Output()
	for _, secret := range append([]string{"PRIVATE KEY", "manifest-code-1"}, codehost.Secrets...) {
		if strings.Contains(seen, secret) {
			t.Fatalf("%s was logged", secret)
		}
	}
}

func jsonField(t *testing.T, body []byte, key string) string {
	t.Helper()
	var m map[string]string
	if err := json.Unmarshal(body, &m); err != nil || m[key] == "" {
		t.Fatalf("no %s in %s", key, body)
	}
	return m[key]
}
