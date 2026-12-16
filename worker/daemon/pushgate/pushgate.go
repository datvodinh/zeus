// Package pushgate takes this computer's git pushes to the broker's gate (broker/pkg/pushgate). git pushes to
// seam.PushGate instead of the git host, through a run's egress proxy or an editor session's own proxy, with the
// permit its credential helper got from the broker; the gate passes only the branches that permit names.
package pushgate

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"example.com/app/shared/seam"
)

// Forwarder answers git's requests to the gate's host and sends them on to the broker.
type Forwarder struct {
	// Broker is a client that reaches the broker's daemon port with this computer's certificate, and its base URL.
	Broker func() (*http.Client, string, error)
}

// GitConfig is the git configuration that sends a push over HTTP to the gate: every http and https URL a push
// names is rewritten to the gate's host, with the git host first in its path. Fetches keep their URL.
func GitConfig() [][2]string {
	key := "url.http://" + seam.PushGate + "/.pushInsteadOf"
	return [][2]string{{key, "https://"}, {key, "http://"}}
}

// ProxyConfig has git reach the gate's host through proxy, a listener of this daemon (Serve).
func ProxyConfig(proxy string) [2]string {
	return [2]string{"http.http://" + seam.PushGate + "/.proxy", proxy}
}

// name is an owner or a repository as GitHub allows them.
var name = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// split reads /<host>/<owner>/<name>[.git]/<rest> into the repository and the git endpoint.
func split(p string) (owner, repo, rest string, ok bool) {
	parts := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 4)
	if len(parts) != 4 {
		return "", "", "", false
	}
	owner, repo, rest = parts[1], strings.TrimSuffix(parts[2], ".git"), parts[3]
	for _, s := range []string{owner, repo} {
		if !name.MatchString(s) || strings.Trim(s, ".") == "" {
			return "", "", "", false
		}
	}
	return owner, repo, rest, true
}

func (f *Forwarder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	owner, repo, rest, ok := split(r.URL.Path)
	if !ok {
		http.Error(w, "push to a repository: http://"+seam.PushGate+"/<host>/<owner>/<name>.git", http.StatusNotFound)
		return
	}
	method, query := http.MethodPost, ""
	switch {
	case r.Method == http.MethodGet && rest == "info/refs" && r.URL.Query().Get("service") == "git-receive-pack":
		method, query = http.MethodGet, "?service=git-receive-pack"
	case r.Method == http.MethodPost && rest == "git-receive-pack":
	default:
		http.Error(w, "the gate only takes pushes: fetch from the repository itself", http.StatusForbidden)
		return
	}
	_, permit, _ := r.BasicAuth()
	if permit == "" {
		w.Header().Set("WWW-Authenticate", `Basic realm="push gate"`)
		http.Error(w, "a push needs a permit", http.StatusUnauthorized)
		return
	}
	c, base, err := f.Broker()
	if err != nil {
		http.Error(w, "the broker cannot be reached: "+err.Error(), http.StatusBadGateway)
		return
	}
	target, err := url.JoinPath(base, "v1", "push", owner, repo, rest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	var body io.Reader
	if method == http.MethodPost {
		body = r.Body
	}
	out, err := http.NewRequestWithContext(r.Context(), method, target+query, body) //nolint:gosec // G704: the broker's own host
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if body != nil {
		out.ContentLength = r.ContentLength
	}
	for _, h := range []string{"Content-Type", "Content-Encoding", "Accept", "Git-Protocol", "User-Agent"} {
		if v := r.Header.Get(h); v != "" {
			out.Header.Set(h, v)
		}
	}
	out.Header.Set("Authorization", "Bearer "+permit)
	// A proxy follows no redirect, and lasts as long as git's own request rather than the client's timeout.
	rt := c.Transport
	if rt == nil {
		rt = http.DefaultTransport
	}
	res, err := rt.RoundTrip(out)
	if err != nil {
		http.Error(w, "the broker cannot be reached: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = res.Body.Close() }()
	for _, h := range []string{"Content-Type", "Cache-Control", "Expires", "Pragma"} {
		if v := res.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	flush := http.NewResponseController(w)
	buf := make([]byte, 32<<10)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			_ = flush.Flush()
		}
		if err != nil {
			return
		}
	}
}

// Serve answers git's requests to the gate's host on a free localhost port, for a git that has no egress proxy:
// git sends them here as to a proxy (ProxyConfig). It returns the proxy's URL and how to stop it.
func Serve(f *Forwarder) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{ReadHeaderTimeout: 30 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.URL.Hostname(), seam.PushGate) {
			http.Error(w, "this proxy only reaches "+seam.PushGate, http.StatusForbidden)
			return
		}
		f.ServeHTTP(w, r)
	})}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String(), func() { _ = srv.Close() }, nil
}
