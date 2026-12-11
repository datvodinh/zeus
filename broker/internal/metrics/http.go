package metrics

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"
)

// groups are the first path segments under /v1 the broker serves; any other is "other", so a path made up by a
// client never becomes a series of its own.
var groups = map[string]bool{
	"auth": true, "backups": true, "checkpoints": true, "daemon": true, "download": true, "editor": true, "files": true,
	"github": true, "health": true, "install": true, "pair": true, "threads": true, "via": true, "ws": true,
}

// Group is the route group of a path: its first segment under /v1, "other" for one the broker has no route for, and
// "web" outside /v1 (the web app).
func Group(path string) string {
	rest, ok := strings.CutPrefix(path, "/v1/")
	if !ok {
		return "web"
	}
	seg, _, _ := strings.Cut(rest, "/")
	if groups[seg] {
		return seg
	}
	return "other"
}

// HTTP counts what h answers on listener ("app" or "daemon").
func HTTP(listener string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &status{ResponseWriter: w}
		h.ServeHTTP(rec, r)
		code := rec.code
		if code == 0 {
			code = http.StatusOK
		}
		HTTPRequests.WithLabelValues(listener, Group(r.URL.Path), string(rune('0'+code/100))+"xx").Inc()
	})
}

// status keeps the status a handler sent, and still lets a WebSocket take the connection.
type status struct {
	http.ResponseWriter
	code int
}

func (s *status) WriteHeader(code int) {
	if s.code == 0 {
		s.code = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *status) Write(b []byte) (int, error) {
	if s.code == 0 {
		s.code = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *status) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *status) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := s.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("the response cannot be taken over")
	}
	if s.code == 0 {
		s.code = http.StatusSwitchingProtocols
	}
	return hj.Hijack()
}

// Unwrap lets http.ResponseController reach the connection.
func (s *status) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Calls counts and times the calls made through next (http.DefaultTransport when nil) to target ("openbao" or
// "bucket"), by result.
func Calls(target string, next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	return roundTrip(func(r *http.Request) (*http.Response, error) {
		start := time.Now()
		res, err := next.RoundTrip(r)
		callSeconds.WithLabelValues(target).Observe(time.Since(start).Seconds())
		result := "error"
		switch {
		case err != nil:
		case res.StatusCode >= 500:
			result = "server_error"
		case res.StatusCode >= 400:
			result = "client_error"
		default:
			result = "ok"
		}
		CallsTotal.WithLabelValues(target, result).Inc()
		return res, err
	})
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
