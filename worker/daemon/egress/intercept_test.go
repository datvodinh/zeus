package egress

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	standIn = "sk_test_standin0123456789abcdef"
	secret  = "sk_test_REALVALUE-9f8e7d6c5b4a"
)

// seen is what the real host received.
type seen struct {
	uri, host, auth, basic, body, encoding string
}

// swapSetup starts a TLS host that records what it gets and answers with answer, and a proxy bound to it.
func swapSetup(t *testing.T, roots func(*httptest.Server) *x509.CertPool, answer http.HandlerFunc) (*http.Client, *httptest.Server, *seen) {
	t.Helper()
	got := &seen{}
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, pass, _ := r.BasicAuth()
		*got = seen{r.URL.RequestURI(), r.Host, r.Header.Get("X-Api-Key"), pass, string(body), r.Header.Get("Accept-Encoding")}
		answer(w, r)
	}))
	t.Cleanup(up.Close)
	p := startProxy(t, allowLoopback())
	dir := filepath.Join(t.TempDir(), "trust")
	env, err := p.Swap([]Connector{{Hosts: []string{"127.0.0.1"}, Values: map[string]string{standIn: secret, "SHORT-STAND": "abc"}}}, roots(up), dir)
	if err != nil {
		t.Fatal(err)
	}
	caPEM, err := os.ReadFile(env["NODE_EXTRA_CA_CERTS"])
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caPEM)
	// The client trusts only the run's CA: the host's own certificate would fail, so an answer came through the swap.
	return clientVia(t, p, pool), up, got
}

func TestABoundHostGetsTheValueAndTheRunGetsTheStandInBack(t *testing.T) {
	t.Parallel()
	c, up, got := swapSetup(t, serverRoots, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Echo", "key="+secret)
		_, _ = io.WriteString(w, `{"key":"`+secret+`","short":"abc"}`)
	})
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, up.URL+"/v1/"+standIn+"?k="+standIn, strings.NewReader("body "+standIn+" SHORT-STAND"))
	req.Header.Set("X-Api-Key", standIn)
	req.Header.Set("Accept-Encoding", "br")
	req.SetBasicAuth("user", standIn)
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if want := "/v1/" + secret + "?k=" + secret; got.uri != want {
		t.Errorf("the host saw %q, want %q", got.uri, want)
	}
	if got.auth != secret || got.basic != secret {
		t.Errorf("the host saw header %q and basic password %q, want the value", got.auth, got.basic)
	}
	if got.body != "body "+secret+" abc" {
		t.Errorf("the host saw body %q", got.body)
	}
	if got.host != "127.0.0.1:"+portOf(t, up.URL) {
		t.Errorf("the host saw Host %q", got.host)
	}
	if strings.Contains(got.encoding, "br") {
		t.Errorf("the run's Accept-Encoding %q went on: the answer could come back unreadable to swap", got.encoding)
	}
	if want := `{"key":"` + standIn + `","short":"abc"}`; string(body) != want {
		t.Errorf("the run got %q, want %q", body, want)
	}
	if res.Header.Get("X-Echo") != "key="+standIn {
		t.Errorf("the run got header %q with the value in it", res.Header.Get("X-Echo"))
	}
}

func TestABodyOfUnknownLengthIsSwappedAsItStreams(t *testing.T) {
	t.Parallel()
	c, up, got := swapSetup(t, serverRoots, func(w http.ResponseWriter, _ *http.Request) {
		f := w.(http.Flusher)
		for _, part := range []string{"data: " + secret[:10], secret[10:] + "\n\n", "data: done\n\n"} {
			_, _ = io.WriteString(w, part)
			f.Flush()
		}
	})
	pr, pw := io.Pipe()
	go func() {
		_, _ = io.WriteString(pw, "first "+standIn[:7])
		_, _ = io.WriteString(pw, standIn[7:]+" last")
		_ = pw.Close()
	}()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, up.URL+"/stream", pr)
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if got.body != "first "+secret+" last" {
		t.Errorf("the host saw body %q", got.body)
	}
	if want := "data: " + standIn + "\n\ndata: done\n\n"; string(body) != want {
		t.Errorf("the run got %q, want %q", body, want)
	}
}

func TestARequestWithoutABodyToABoundHostPassesItsStatusOn(t *testing.T) {
	t.Parallel()
	c, up, got := swapSetup(t, serverRoots, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	res, err := c.Get(up.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound || got.uri != "/missing" || got.body != "" {
		t.Fatalf("status %d, host saw %q with body %q", res.StatusCode, got.uri, got.body)
	}
}

func TestABoundHostWhoseCertificateIsNotTrustedGetsNothing(t *testing.T) {
	t.Parallel()
	reached := false
	noRoots := func(*httptest.Server) *x509.CertPool { return x509.NewCertPool() }
	c, up, _ := swapSetup(t, noRoots, func(http.ResponseWriter, *http.Request) { reached = true })
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, up.URL, http.NoBody)
	req.Header.Set("X-Api-Key", standIn)
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", res.StatusCode)
	}
	if reached || strings.Contains(string(body), secret) {
		t.Fatalf("the value left the proxy: reached=%v body=%q", reached, body)
	}
}

func TestAHostNoConnectorNamesStaysATunnelAndKeepsTheStandIn(t *testing.T) {
	t.Parallel()
	var key string
	up := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { key = r.Header.Get("X-Api-Key") }))
	t.Cleanup(up.Close)
	p := startProxy(t, allowLoopback())
	if _, err := p.Swap([]Connector{{Hosts: []string{"api.example.com"}, Values: map[string]string{standIn: secret}}}, serverRoots(up), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, up.URL, http.NoBody)
	req.Header.Set("X-Api-Key", standIn)
	res, err := clientVia(t, p, serverRoots(up)).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if key != standIn {
		t.Fatalf("an unbound host got %q, want the stand-in untouched", key)
	}
}

func TestSwapHeaderOpensABasicAuthorizationAndLeavesABrokenOneAlone(t *testing.T) {
	t.Parallel()
	sw := &replacer{}
	sw.add("STAND", "value")
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	cases := []struct{ key, in, want string }{
		{"Authorization", "Basic " + enc("user:STAND"), "Basic " + enc("user:value")},
		{"authorization", "Basic  " + enc("STAND:x") + " ", "Basic " + enc("value:x")},
		{"Authorization", "Bearer STAND", "Bearer value"},
		{"Authorization", "Basic not-base64-STAND!", "Basic not-base64-value!"},
		{"X-Other", "Basic " + enc("user:STAND"), "Basic " + enc("user:STAND")},
		{"X-Api-Key", "STAND", "value"},
	}
	for _, c := range cases {
		if got := swapHeader(c.key, c.in, sw); got != c.want {
			t.Errorf("swapHeader(%q, %q) = %q, want %q", c.key, c.in, got, c.want)
		}
	}
}

func TestSkipHeaderDropsHopHeadersAndKeepsConnectionOnlyForAnUpgrade(t *testing.T) {
	t.Parallel()
	plain := &http.Request{Header: http.Header{}}
	upgrading := &http.Request{Header: http.Header{"Upgrade": {"websocket"}}}
	cases := []struct {
		key  string
		r    *http.Request
		want bool
	}{
		{"Proxy-Authorization", plain, true},
		{"proxy-connection", plain, true},
		{"Accept-Encoding", upgrading, true},
		{"Connection", plain, true},
		{"Upgrade", plain, true},
		{"Connection", upgrading, false},
		{"Upgrade", upgrading, false},
		{"Authorization", plain, false},
		{"Content-Type", plain, false},
	}
	for _, c := range cases {
		if got := skipHeader(c.key, c.r); got != c.want {
			t.Errorf("skipHeader(%q, upgrade=%v) = %v, want %v", c.key, c.r == upgrading, got, c.want)
		}
	}
}

func TestSwapFailsWhenItsTrustFolderCannotBeMade(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p := startProxy(t, allowLoopback())
	if _, err := p.Swap(nil, x509.NewCertPool(), filepath.Join(file, "trust")); err == nil {
		t.Fatal("no error")
	}
	if p.bound("127.0.0.1") {
		t.Fatal("a failed Swap left the proxy ending TLS")
	}
}
