package artifacts

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const pageWorker = `{"rules":[
 {"match":["start: board"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/board && printf '<!doctype html><title>Board</title><p id=n>0</p><script src=\"app.js\"></script>\\n' > artifacts/board/index.html && printf 'document.getElementById(\"n\").textContent = 42\\n' > artifacts/board/app.js","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/board","kind":"html","title":"Release board"}},
   {"text":"Published the board."}]}
]}`

// loopback reaches the content host's name on this computer, which a browser resolves by itself and this
// computer's resolver may not. It sends no cookie, as a sandboxed page has none.
var loopback = &http.Client{Transport: &http.Transport{
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		_, port, _ := net.SplitHostPort(addr)
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", port))
	},
}}

func fetch(t *testing.T, c *http.Client, url string) (int, http.Header, string) {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, string(b)
}

// T1.8: an html page runs only on the content host: the app asks for an address of one version that opens for an
// hour; the host serves that version's files and nothing else, under headers that sandbox it, allow only the app
// to frame it and let it fetch only its own files; the app's host serves no page, and the content host no API.
func TestAnHTMLPageRunsOnlyInItsSandbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Content: true})
	br, app := b.Owner()
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Shop")
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: pageWorker})
	th := kit.StartThread(t, app, pr.Id, "start: board")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	rec := app.Latest("chat:"+pr.Id, func(ev *pb.StreamEvent) bool { return ev.GetArtifactChanged() != nil })["art:board"]
	if a := rec.GetArtifactChanged().GetArtifact(); a.GetKind() != "html" || a.GetVersion() != 1 || a.GetEntry() != "index.html" || a.GetExcerpt() != "" {
		t.Fatalf("the record is %v", rec)
	}

	open := b.URL + "/v1/artifacts/" + pr.Id + "/board/open?version=1"
	st, h, body := get(t, br, open)
	var addr struct {
		URL       string `json:"url"`
		ExpiresMs int64  `json:"expires_ms"`
	}
	if err := json.Unmarshal([]byte(body), &addr); st != http.StatusOK || err != nil || h.Get("Cache-Control") != "no-store" {
		t.Fatalf("open: %d %q %v", st, body, err)
	}
	if !strings.HasPrefix(addr.URL, b.ContentURL+"/c/") || !strings.HasSuffix(addr.URL, "/") || time.Until(time.UnixMilli(addr.ExpiresMs)) < 55*time.Minute {
		t.Fatalf("the address %q expires %d", addr.URL, addr.ExpiresMs)
	}
	if st, _ := b.NewBrowser().Get("/v1/artifacts/" + pr.Id + "/board/open?version=1"); st != http.StatusUnauthorized {
		t.Fatalf("a signed-out open: %d", st)
	}

	st, h, body = fetch(t, loopback, addr.URL)
	csp := h.Get("Content-Security-Policy")
	if st != http.StatusOK || !strings.HasPrefix(h.Get("Content-Type"), "text/html") || !strings.Contains(body, `<script src="app.js">`) {
		t.Fatalf("the page: %d %v %q", st, h, body)
	}
	for _, part := range []string{"sandbox allow-scripts allow-forms;", "default-src 'none'", "connect-src " + addr.URL, "script-src " + addr.URL, "frame-ancestors " + b.URL, "form-action 'none'"} {
		if !strings.Contains(csp, part) {
			t.Errorf("the page's policy has no %q: %s", part, csp)
		}
	}
	if h.Get("X-Frame-Options") != "" || h.Get("Set-Cookie") != "" || h.Get("X-Robots-Tag") != "none" || h.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("the page's headers: %v", h)
	}
	if st, h, body := fetch(t, loopback, addr.URL+"app.js"); st != http.StatusOK || !strings.HasPrefix(h.Get("Content-Type"), "text/javascript") || !strings.Contains(body, "42") {
		t.Fatalf("its script: %d %v %q", st, h, body)
	}

	token := strings.TrimSuffix(strings.TrimPrefix(addr.URL, b.ContentURL+"/c/"), "/")
	for name, url := range map[string]string{
		"a file the version does not have":  addr.URL + "secrets.txt",
		"a token changed by one letter":     b.ContentURL + "/c/" + flip(token) + "/",
		"no token":                          b.ContentURL + "/c/",
		"the app's API on the content host": b.ContentURL + "/v1/health",
		"a page on the app's host":          b.URL + "/c/" + token + "/",
	} {
		if st, _, _ := fetch(t, loopback, url); st != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", name, st)
		}
	}
}

// flip changes the token's last letter of its payload, so its signature no longer fits.
func flip(token string) string {
	p, mac, _ := strings.Cut(token, ".")
	last := p[len(p)-1]
	repl := byte('A')
	if last == 'A' {
		repl = 'B'
	}
	return p[:len(p)-1] + string(repl) + "." + mac
}
