package egress

import (
	"io"
	"net/http"
	"net/url"
	"testing"
)

// A host the daemon answers itself (the push gate) never reaches the network or the allowlist, and is not tunnelled.
func TestAPassedHostIsAnsweredByItsHandler(t *testing.T) {
	t.Parallel()
	d := &decider{}
	p := startProxy(t, d)
	var path string
	p.Pass("Push.Gate.Invalid", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = io.WriteString(w, "gate")
	}))
	c := clientVia(t, p, nil)
	res, err := c.Get("http://push.gate.invalid/github.com/acme/web.git/info/refs?service=git-receive-pack")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if string(body) != "gate" || path != "/github.com/acme/web.git/info/refs" || d.count() != 0 {
		t.Fatalf("got %q at %q, asked %v", body, path, d.asked)
	}
	u, _ := url.Parse(p.URL)
	tr := &http.Transport{Proxy: http.ProxyURL(u)}
	t.Cleanup(tr.CloseIdleConnections)
	if _, err := (&http.Client{Transport: tr}).Get("https://push.gate.invalid/x"); err == nil || d.count() != 0 {
		t.Fatalf("a tunnel to the gate's host: %v, asked %v", err, d.asked)
	}
}
