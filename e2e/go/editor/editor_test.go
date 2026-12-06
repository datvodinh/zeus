// Package editor drives the editor (VS Code's server on one of your computers, shown through the broker) with a
// stand-in for the server.
package editor

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// loopback reaches whatever host a URL names on this computer: the editor's origin is a name of its own
// (editor.localhost) that a browser resolves by itself and this computer's resolver may not.
var loopback = &http.Client{Transport: &http.Transport{
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		_, port, _ := net.SplitHostPort(addr)
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", port))
	},
}}

func machine(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

func open(t *testing.T, app *stack.App, id string) *pb.EditorSession {
	t.Helper()
	return app.Do(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: id}}).GetEditorSession()
}

func get(t *testing.T, method, url, body string, header map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := loopback.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

// base is the editor's address without the folder it opens.
func base(s *pb.EditorSession) string {
	u, _, _ := strings.Cut(s.Url, "?")
	return u
}

type echo struct{ Method, Path, Host, Body, Cookie, Cwd string }

func echoed(t *testing.T, s *pb.EditorSession, body string) echo {
	t.Helper()
	res, raw := get(t, http.MethodPost, base(s)+"echo", body, nil)
	var e echo
	if res.StatusCode != http.StatusOK || json.Unmarshal([]byte(raw), &e) != nil {
		t.Fatalf("echo: %d %s", res.StatusCode, raw)
	}
	return e
}

// An editor opens on a computer whose daemon was given one, on the editor's own origin: its page, its requests and
// its sockets go through the broker to the server on that computer. The address is the key to it; the app's origin
// serves no editor, the editor's origin serves nothing else, and the app takes no request from the editor's pages.
func TestAnEditorOpensOnAComputerThroughTheBroker(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	dev := b.Pair(app, stack.MachineOpts{Name: "dev-box", Args: []string{"-editor", stack.Bin(t, "openvscode-server")}})
	b.Pair(app, stack.MachineOpts{Name: "code-box", Args: []string{"-editor", stack.Bin(t, "code-server")}})
	b.Pair(app, stack.MachineOpts{Name: "plain-box"})
	if !machine(t, app, "dev-box").Editor || machine(t, app, "plain-box").Editor {
		t.Fatal("dev-box offers an editor and plain-box none")
	}

	s := open(t, app, machine(t, app, "dev-box").Id)
	if !strings.HasPrefix(s.Url, b.EditorURL+"/e/") || s.Folder != filepath.Join(dev.State, "work") || !strings.Contains(s.Url, "?folder=") {
		t.Fatalf("session %v, want it on %s and in the computer's work folder", s, b.EditorURL)
	}
	res, page := get(t, http.MethodGet, s.Url, "", nil)
	if res.StatusCode != http.StatusOK || !strings.Contains(page, "Fake editor (openvscode-server)") || !strings.Contains(page, s.Folder) {
		t.Fatalf("page: %d %s", res.StatusCode, page)
	}
	// Only the app may frame it (the server's own frame rule is gone), and its address goes to no other site.
	if csp := res.Header.Values("Content-Security-Policy"); len(csp) != 2 || csp[0] != "script-src 'self' 'unsafe-inline'" || csp[1] != "frame-ancestors "+b.URL {
		t.Fatalf("Content-Security-Policy %q", csp)
	}
	if res.Header.Get("X-Frame-Options") != "" || res.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("headers %v", res.Header)
	}
	// A server that is told its path gets the path as the browser sent it, with the body.
	e := echoed(t, s, "hello editor")
	if e.Method != http.MethodPost || !strings.HasPrefix(e.Path, "/e/") || !strings.HasSuffix(e.Path, "/echo") || e.Body != "hello editor" || e.Cwd != s.Folder {
		t.Fatalf("echo %+v", e)
	}
	if e.Host != strings.TrimPrefix(b.EditorURL, "http://") {
		t.Fatalf("the editor saw host %q", e.Host)
	}
	// A socket goes through, both ways.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(base(s), "http://", "ws://", 1)+"ws", &websocket.DialOptions{HTTPClient: loopback})
	if err != nil {
		t.Fatalf("socket: %v", err)
	}
	for _, msg := range []string{"one", "two"} {
		if err := ws.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
			t.Fatal(err)
		}
		if _, got, err := ws.Read(ctx); err != nil || string(got) != "echo: "+msg {
			t.Fatalf("socket answered %q, %v", got, err)
		}
	}
	_ = ws.Close(websocket.StatusNormalClosure, "")

	// The same person asking again gets the editor they have.
	if again := open(t, app, s.Machine); again.Id != s.Id || again.Url != s.Url {
		t.Fatalf("a second open made another editor: %v", again)
	}
	// code-server serves at its root: the broker takes the address's own part off.
	cs := open(t, app, machine(t, app, "code-box").Id)
	if _, p := get(t, http.MethodGet, cs.Url, "", nil); !strings.Contains(p, "Fake editor (code-server)") {
		t.Fatalf("code-server page: %s", p)
	}
	if e := echoed(t, cs, ""); e.Path != "/echo" {
		t.Fatalf("code-server saw path %q", e.Path)
	}

	// The two origins stay apart. The app's host serves no editor at the editor's address...
	path := strings.TrimPrefix(base(s), b.EditorURL)
	if res, body := get(t, http.MethodPost, b.URL+path+"echo", "", nil); strings.Contains(body, `"cwd"`) {
		t.Fatalf("the app's origin served the editor: %d %s", res.StatusCode, body)
	}
	// ...the editor's host serves nothing but editors, signed in or not...
	for _, p := range []string{"/v1/health", "/v1/auth/state", "/", "/e/not-a-token/"} {
		if res, body := get(t, http.MethodGet, b.EditorURL+p, "", map[string]string{"Cookie": br.Cookie()}); res.StatusCode != http.StatusNotFound {
			t.Fatalf("the editor's origin answered %s with %d %s", p, res.StatusCode, body)
		}
	}
	// ...and the app takes nothing a page of the editor asks of it, cookie or not.
	if res, body := get(t, http.MethodGet, b.URL+"/v1/auth/state", "", map[string]string{"Origin": b.EditorURL, "Cookie": br.Cookie()}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("the app answered the editor's origin: %d %s", res.StatusCode, body)
	}

	// Every open is in the audit log, with the computer (the second one handed back the same editor).
	if rows := b.Strings(`SELECT detail->>'name' FROM audit WHERE action = 'editor.open' ORDER BY id`); strings.Join(rows, ",") != "dev-box,dev-box,code-box" {
		t.Fatalf("audit has editor.open for %v", rows)
	}

	// Closing ends it: the address is dead. Another id closes nothing.
	if _, err := app.Try(&pb.Request_EditorClose{EditorClose: &pb.EditorClose{Id: "ed_nobody"}}); err == nil {
		t.Fatal("closing an editor that is not there worked")
	}
	app.Do(&pb.Request_EditorClose{EditorClose: &pb.EditorClose{Id: s.Id}})
	if res, _ := get(t, http.MethodGet, s.Url, "", nil); res.StatusCode != http.StatusNotFound {
		t.Fatalf("a closed editor answered %d", res.StatusCode)
	}
	reopened := open(t, app, s.Machine)
	if reopened.Id == s.Id || reopened.Url == s.Url {
		t.Fatal("opening after a close gave the old address")
	}
	// A computer that goes off takes its editors with it.
	dev.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "dev-box's editor gone", func() bool {
		res, _ := get(t, http.MethodGet, base(reopened)+"echo", "", nil)
		return res.StatusCode == http.StatusNotFound
	})
	// Signing out ends the editors you opened.
	if st, _ := br.Post("/v1/auth/logout", map[string]any{}); st != http.StatusOK {
		t.Fatalf("sign out: %d", st)
	}
	if res, _ := get(t, http.MethodGet, cs.Url, "", nil); res.StatusCode != http.StatusNotFound {
		t.Fatalf("an editor outlived its person's sign-out: %d", res.StatusCode)
	}
}

// An editor is refused wherever it would be a way around a rule: on a production computer, on a computer whose
// owner did not start its daemon with one, and on a broker with no origin of its own for editors.
func TestAnEditorIsRefusedWhereItIsNotAllowed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	ed := []string{"-editor", stack.Bin(t, "openvscode-server")}
	b.Pair(app, stack.MachineOpts{Name: "prod-box", Args: ed})
	b.Pair(app, stack.MachineOpts{Name: "plain-box"})
	b.Pair(app, stack.MachineOpts{Name: "broken-box", Args: []string{"-editor", stack.Bin(t, "openvscode-server") + " --fail"}})
	refused := func(name, want string) {
		t.Helper()
		_, err := app.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: machine(t, app, name).Id}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v, want a refusal with %q", name, err, want)
		}
	}
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine(t, app, "prod-box").Id, Decision: "update", Env: "prod"}})
	refused("prod-box", "production")
	refused("plain-box", "offers no editor")
	// A server that stops says why, in its own words.
	refused("broken-box", "told to fail")
	if _, err := app.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: "m_nobody"}}); err == nil {
		t.Fatal("an editor opened on no computer")
	}
	if rows := b.Strings(`SELECT detail->>'name' FROM audit WHERE action = 'editor.refused' ORDER BY id`); strings.Join(rows, ",") != "prod-box,plain-box,broken-box" {
		t.Fatalf("audit has editor.refused for %v", rows)
	}

	// Without an origin for editors the broker offers none, whatever the computer has.
	plain := stack.StartBroker(t, stack.Options{})
	_, app2 := plain.Owner()
	app2.Subscribe("fleet", "inbox")
	plain.Pair(app2, stack.MachineOpts{Name: "dev-box", Args: ed})
	m := machine(t, app2, "dev-box")
	if m.Editor {
		t.Fatal("a broker with no editor origin says a computer offers an editor")
	}
	if _, err := app2.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: m.Id}}); err == nil || !strings.Contains(err.Error(), "editor-url") {
		t.Fatalf("open on a broker with no editor origin: %v", err)
	}
}
