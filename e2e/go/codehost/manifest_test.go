package codehost_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/codehost"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// appCmd is `broker -cmd github-app` running against the test broker's data folder, as configure runs it in the
// broker's container.
type appCmd struct {
	cmd    *exec.Cmd
	out    bytes.Buffer
	lines  chan string
	stderr strings.Builder
	done   chan error
}

func startAppCmd(t *testing.T, b *stack.Broker, env []string, args ...string) *appCmd {
	t.Helper()
	c := &appCmd{lines: make(chan string, 64), done: make(chan error, 1)}
	all := append([]string{"-data", b.DataDir, "-db", b.DB, "-public-url", b.URL, "-cmd", "github-app"}, args...)
	c.cmd = exec.Command(stack.Bin(t, "broker"), all...)
	c.cmd.Env = append(os.Environ(), env...)
	c.cmd.Stdout = &c.out
	pipe, err := c.cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.cmd.Process.Kill() })
	go func() {
		sc := bufio.NewScanner(pipe)
		for sc.Scan() {
			c.stderr.WriteString(sc.Text() + "\n")
			c.lines <- sc.Text()
		}
		close(c.lines)
		c.done <- c.cmd.Wait()
	}()
	return c
}

var linkRE = regexp.MustCompile(`(https?://\S+/v1/github/app/new\?state=\S+)`)

// link is the one-use link the command printed.
func (c *appCmd) link(t *testing.T) string {
	t.Helper()
	timeout := time.After(30 * time.Second)
	for {
		select {
		case l, ok := <-c.lines:
			if !ok {
				t.Fatalf("the command ended without a link:\n%s", c.stderr.String())
			}
			if m := linkRE.FindStringSubmatch(l); m != nil {
				return m[1]
			}
		case <-timeout:
			t.Fatal("no link from the command")
		}
	}
}

func (c *appCmd) wait(t *testing.T) error {
	t.Helper()
	for range c.lines {
	}
	select {
	case err := <-c.done:
		return err
	case <-time.After(30 * time.Second):
		t.Fatal("the command did not end")
		return nil
	}
}

var formRE = regexp.MustCompile(`action="([^"]+)"[^>]*><input type="hidden" name="manifest" value="([^"]+)"`)

// browse is the operator's browser: the link, the page's form posted to GitHub, and GitHub's redirect back.
func browse(t *testing.T, link string) (int, string) {
	t.Helper()
	res, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, string(page)
	}
	m := formRE.FindStringSubmatch(string(page))
	if m == nil {
		t.Fatalf("no form on the link's page:\n%s", page)
	}
	res, err = http.PostForm(html.UnescapeString(m[1]), url.Values{"manifest": {html.UnescapeString(m[2])}})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	return res.StatusCode, string(body)
}

func githubEnv(gh *codehost.Host) []string {
	return []string{"BROKER_GITHUB_API_URL=" + gh.Srv.URL, "BROKER_GITHUB_WEB_URL=" + gh.Web()}
}

// The command's link and one press on GitHub make the App; the command writes its key only to the data folder and
// prints no secret. With the id and key in the broker's settings (what configure puts in OpenBao before restarting
// it), the App lists its repositories.
func TestGitHubAppManifestFlow(t *testing.T) {
	gh := codehost.Start(t, stack.RepoOwner, "web")
	env := githubEnv(gh)
	b := stack.StartBroker(t, stack.Options{Env: env})
	cmd := startAppCmd(t, b, env, "-github-org", stack.RepoOwner, "-github-app-name", "zeus-acme")
	link := cmd.link(t)

	st, body := browse(t, link)
	if st != http.StatusOK || !strings.Contains(body, "Go back to the terminal") {
		t.Fatalf("back from GitHub: %d %s", st, body)
	}
	if err := cmd.wait(t); err != nil {
		t.Fatalf("command: %v\n%s", err, cmd.stderr.String())
	}

	gh.Apps.Mu.Lock()
	if len(gh.Apps.Manifests) != 1 {
		t.Fatalf("manifests %+v", gh.Apps.Manifests)
	}
	m := gh.Apps.Manifests[0]
	gh.Apps.Mu.Unlock()
	perms, _ := json.Marshal(m.Body["default_permissions"])
	hook, _ := m.Body["hook_attributes"].(map[string]any)
	if m.Org != stack.RepoOwner || m.State == "" || !strings.Contains(link, url.QueryEscape(m.State)) ||
		m.Body["name"] != "zeus-acme" || m.Body["url"] != b.URL || m.Body["redirect_url"] != b.URL+"/v1/github/app/callback" ||
		m.Body["public"] != false || hook["active"] != false ||
		string(perms) != `{"administration":"write","checks":"read","contents":"write","metadata":"read","pull_requests":"write","statuses":"read"}` {
		t.Fatalf("manifest %+v", m)
	}

	if got := cmd.out.String(); got != "id="+gh.AppID()+"\nslug="+gh.Apps.Slug+"\n" {
		t.Fatalf("stdout %q", got)
	}
	if !strings.Contains(cmd.stderr.String(), gh.Web()+"/apps/"+gh.Apps.Slug+"/installations/new") || !strings.Contains(cmd.stderr.String(), "Only select repositories") {
		t.Fatalf("no install link:\n%s", cmd.stderr.String())
	}
	keyFile := filepath.Join(b.DataDir, "github-app.pem")
	key, err := os.ReadFile(keyFile)
	if err != nil || !bytes.Equal(key, gh.KeyPEM()) {
		t.Fatalf("key file: %v", err)
	}
	if fi, _ := os.Stat(keyFile); fi.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v", fi.Mode())
	}
	seen := cmd.out.String() + cmd.stderr.String() + b.Proc.Output() + body
	for _, secret := range append([]string{"PRIVATE KEY", "manifest-code-1"}, codehost.Secrets...) {
		if strings.Contains(seen, secret) {
			t.Fatalf("%s was printed, logged or shown in the browser", secret)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(b.DataDir, "github-app-*")); len(left) != 0 {
		t.Fatalf("left in the data folder: %v", left)
	}

	// configure: the key into the stack's key files, the id and the key's path into secret/broker, a restart.
	secrets := t.TempDir()
	if err := os.Rename(keyFile, filepath.Join(secrets, "github-app.pem")); err != nil {
		t.Fatal(err)
	}
	b.RestartWithEnv("BROKER_GITHUB_APP_ID="+strings.TrimPrefix(strings.Split(cmd.out.String(), "\n")[0], "id="),
		"BROKER_GITHUB_APP_KEY_FILE="+filepath.Join(secrets, "github-app.pem"))
	_, app := b.Owner()
	list := app.Do(&pb.Request_RepositoryList{RepositoryList: &pb.RepositoryList{}}).GetRepositories()
	names := []string{}
	for _, r := range list.GetRepositories() {
		names = append(names, r.Name)
	}
	if !list.GetApp() || !slices.Contains(names, stack.RepoOwner+"/web") {
		t.Fatalf("repositories through the new App: %+v", list)
	}
}

// Refused: a state that is not the link's, one used already, one expired; and anything at all once the broker has
// an App. A refusal hands no code on and writes no key.
func TestGitHubAppManifestRefusals(t *testing.T) {
	gh := codehost.Start(t, stack.RepoOwner, "web")
	env := githubEnv(gh)
	b := stack.StartBroker(t, stack.Options{Env: env})
	br := b.NewBrowser()
	keyFile := filepath.Join(b.DataDir, "github-app.pem")

	cmd := startAppCmd(t, b, env)
	link := cmd.link(t)
	state := strings.SplitN(link, "state=", 2)[1]
	for _, path := range []string{
		"/v1/github/app/new?state=wrong",
		"/v1/github/app/callback?code=x&state=wrong",
		"/v1/github/app/callback?code=x&state=" + state + "x",
	} {
		if st, body := br.Get(path); st != http.StatusForbidden {
			t.Fatalf("%s: %d %s", path, st, body)
		}
	}
	if st, body := browse(t, link); st != http.StatusOK {
		t.Fatalf("the right state: %d %s", st, body)
	}
	if err := cmd.wait(t); err != nil {
		t.Fatalf("command: %v\n%s", err, cmd.stderr.String())
	}
	// GitHub's code again, with the used state: someone who saw the address afterwards.
	if st, body := br.Get("/v1/github/app/callback?code=manifest-code-1&state=" + state); st != http.StatusForbidden || !strings.Contains(string(body), "used") {
		t.Fatalf("a used state: %d %s", st, body)
	}
	if st, _ := br.Get("/v1/github/app/new?state=" + state); st != http.StatusForbidden {
		t.Fatalf("the link once used: %d", st)
	}
	if err := os.Remove(keyFile); err != nil {
		t.Fatal(err)
	}

	// Ten minutes pass: the link's expiry in the data folder stands in for the clock.
	cmd = startAppCmd(t, b, env)
	link = cmd.link(t)
	linkFile := filepath.Join(b.DataDir, "github-app-link.json")
	raw, err := os.ReadFile(linkFile)
	if err != nil {
		t.Fatal(err)
	}
	var l map[string]any
	_ = json.Unmarshal(raw, &l)
	l["expires"] = time.Now().Add(-time.Second).UTC().Format(time.RFC3339Nano)
	raw, _ = json.Marshal(l)
	if err := os.WriteFile(linkFile, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if st, body := browse(t, link); st != http.StatusForbidden {
		t.Fatalf("an expired link: %d %s", st, body)
	}
	if err := cmd.wait(t); err == nil || !strings.Contains(cmd.stderr.String(), "expired") {
		t.Fatalf("command after expiry: %v\n%s", err, cmd.stderr.String())
	}
	if _, err := os.Stat(keyFile); !os.IsNotExist(err) {
		t.Fatal("a key was written for an expired link")
	}

	// A broker with an App makes no other: the command refuses, and so do both routes.
	withApp := stack.StartBroker(t, stack.Options{})
	// As configure runs it: in the broker's environment, which names the App.
	c := exec.Command(stack.Bin(t, "broker"), "-data", withApp.DataDir, "-public-url", withApp.URL, "-cmd", "github-app")
	c.Env = append(os.Environ(), withApp.GitHub.Env()...)
	if out, err := c.CombinedOutput(); err == nil || linkRE.Match(out) || !strings.Contains(string(out), "already") {
		t.Fatalf("command with an App set: %v\n%s", err, out)
	}
	wb := withApp.NewBrowser()
	for _, path := range []string{"/v1/github/app/new?state=" + state, "/v1/github/app/callback?code=c&state=" + state} {
		if st, body := wb.Get(path); st != http.StatusConflict {
			t.Fatalf("%s with an App set: %d %s", path, st, body)
		}
	}
}
