// Package web serves the web app at /: the broker passes each request to the web server beside it.
package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// retryAfter is how long the page shown while the web server is away waits before it loads again, in seconds.
const retryAfter = 5

// away is that page. It names no product: the web app has not loaded, so nothing of it can be shown.
const away = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta http-equiv="refresh" content="%d">` +
	`<meta name="viewport" content="width=device-width,initial-scale=1"><title>Updating</title>` +
	`<style>html,body{margin:0;height:100%%;font-family:system-ui,-apple-system,"Segoe UI",sans-serif}` +
	`@media(prefers-color-scheme:dark){html{background:#111;color:#eee}}` +
	`main{height:100%%;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px;` +
	`text-align:center;padding:0 24px}h1{margin:0;font-size:20px}p{margin:0;opacity:.7;font-size:14px}</style></head>` +
	`<body><main><h1>The app is updating</h1><p>This page loads again in a few seconds.</p></main></body></html>`

// Proxy serves the web app from the web server at rawURL (http://host:port), the broker staying the one origin the
// apps talk to. The web server gets no cookie and can set none: it serves files, and the session is the broker's.
func Proxy(rawURL string) (http.Handler, error) {
	target, err := url.Parse(strings.TrimSuffix(rawURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("web server address: %w", err)
	}
	if (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" || target.Path != "" || target.RawQuery != "" {
		return nil, errors.New("web server address: want http://host:port and nothing after it")
	}
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		ResponseHeaderTimeout: 15 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConnsPerHost:   32,
		// The web server compresses and the browser unpacks: the broker passes the bytes as they are.
		DisableCompression: true,
	}
	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Header.Del("Cookie")
			r.Out.Header.Del("Authorization")
		},
		ModifyResponse: func(res *http.Response) error {
			res.Header.Del("Set-Cookie")
			// The broker sets these on every answer; a second copy from the web server would be a second opinion.
			for _, name := range []string{"X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options"} {
				res.Header.Del(name)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Warn("the web server did not answer", "path", r.URL.Path, "err", err)
			if !pageLoad(r) {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			h := w.Header()
			h.Set("Content-Type", "text/html; charset=utf-8")
			h.Set("Cache-Control", "no-store")
			h.Set("Retry-After", strconv.Itoa(retryAfter))
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintf(w, away, retryAfter)
		},
	}, nil
}

// pageLoad says the browser is opening a page, not fetching a file for one: only then can a page be the answer.
func pageLoad(r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	if mode := r.Header.Get("Sec-Fetch-Mode"); mode != "" {
		return mode == "navigate"
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}
