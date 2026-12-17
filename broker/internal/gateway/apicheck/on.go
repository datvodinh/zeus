//go:build apicheck

// Package apicheck checks every plain HTTP request the broker gets, and every answer it gives, against the OpenAPI
// specs in proto/openapi: app.yaml for the app listener, daemon.yaml for the daemon listener. It is in e2e builds
// only (go build -tags apicheck). BROKER_APICHECK_DIR names the folder of the specs and BROKER_APICHECK_REPORT the
// file that gets one JSON line per request: the operation, the status, and what broke the spec, if anything.
// It never changes an answer: the e2e stack reads the report and fails the test.
package apicheck

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
)

// bodyCap is how much of an answer's body is kept to check it; a longer one is checked without its body. Bodies
// with a schema (JSON) are small; files and binaries have none.
const bodyCap = 1 << 20

// Line is one request in the report.
type Line struct {
	Listener string `json:"listener"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Op       string `json:"op,omitempty"`
	Status   int    `json:"status"`
	Error    string `json:"error,omitempty"`
}

type checker struct {
	listener string
	router   routers.Router
	report   *report
}

type report struct {
	mu sync.Mutex
	f  *os.File
}

var (
	reports   = map[string]*report{}
	reportsMu sync.Mutex
)

func openReport(path string) (*report, error) {
	reportsMu.Lock()
	defer reportsMu.Unlock()
	if r := reports[path]; r != nil {
		return r, nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	r := &report{f: f}
	reports[path] = r
	return r, nil
}

func (r *report) write(l Line) {
	b, _ := json.Marshal(l)
	r.mu.Lock()
	defer r.mu.Unlock()
	_, _ = r.f.Write(append(b, '\n'))
}

// Wrap checks h's traffic against the spec of listener ("app" or "daemon") when BROKER_APICHECK_DIR is set. A spec
// that does not load stops the broker: a test must not pass on a check that never ran.
func Wrap(listener string, h http.Handler) http.Handler {
	dir, out := os.Getenv("BROKER_APICHECK_DIR"), os.Getenv("BROKER_APICHECK_REPORT")
	if dir == "" || out == "" {
		return h
	}
	spec := filepath.Join(dir, listener+".yaml")
	c, err := newChecker(listener, spec, out)
	if err != nil {
		slog.Error("apicheck: the spec does not load", "err", err)
		os.Exit(1)
	}
	slog.Info("apicheck: checking HTTP against the spec", "listener", listener, "spec", spec)
	return c.wrap(h)
}

func newChecker(listener, spec, out string) (*checker, error) {
	ctx := context.Background()
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(spec)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", spec, err)
	}
	if err := doc.Validate(ctx); err != nil {
		return nil, fmt.Errorf("%s is not a valid spec: %w", spec, err)
	}
	router, err := legacy.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("route %s: %w", spec, err)
	}
	rep, err := openReport(out)
	if err != nil {
		return nil, err
	}
	return &checker{listener: listener, router: router, report: rep}, nil
}

// checked says whether a path is in the spec's scope: the API under /v1/ and /.well-known/, not the web app's files.
func checked(path string) bool {
	return strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/.well-known/")
}

func (c *checker) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !checked(r.URL.Path) {
			h.ServeHTTP(w, r)
			return
		}
		line := Line{Listener: c.listener, Method: r.Method, Path: r.URL.Path}
		route, params, routeErr := c.router.FindRoute(r)
		var reqIn *openapi3filter.RequestValidationInput
		var problems []string
		sent := &sentBody{ReadCloser: r.Body}
		if routeErr == nil {
			line.Op = route.Operation.OperationID
			r.Body = sent
			reqIn = &openapi3filter.RequestValidationInput{
				Request: r, PathParams: params, Route: route,
				Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc, MultiError: true},
			}
			// ValidateRequest reads the body and puts it back for the handler. A body that stopped before its end is a
			// client that left while sending it (a daemon stopped mid-upload), not a request that breaks the spec.
			if err := openapi3filter.ValidateRequest(r.Context(), reqIn); err != nil && sent.err == nil {
				problems = append(problems, "request: "+oneLine(err))
			}
		}
		rec := &recorder{ResponseWriter: w}
		h.ServeHTTP(rec, r)
		line.Status = rec.status()
		switch {
		case routeErr != nil && line.Status < 400:
			// The broker answers a route the spec does not have.
			problems = append(problems, "no operation in the spec: "+oneLine(routeErr))
		case routeErr == nil && !rec.hijacked && sent.err == nil && r.Context().Err() == nil:
			// A client that went away (a computer turned off mid-request) got no answer: only one that did is checked.
			resIn := &openapi3filter.ResponseValidationInput{
				RequestValidationInput: reqIn, Status: line.Status, Header: rec.header(),
				Options: &openapi3filter.Options{IncludeResponseStatus: true, MultiError: true, ExcludeResponseBody: rec.over},
			}
			resIn.SetBodyBytes(rec.body.Bytes())
			if err := openapi3filter.ValidateResponse(r.Context(), resIn); err != nil {
				problems = append(problems, "response: "+oneLine(err))
			}
		}
		line.Error = strings.Join(problems, "; ")
		c.report.write(line)
	})
}

// sentBody is a request's body that remembers when reading it failed.
type sentBody struct {
	io.ReadCloser
	err error
}

func (b *sentBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		b.err = err
	}
	return n, err
}

func oneLine(err error) string {
	if me, ok := errors.AsType[openapi3.MultiError](err); ok {
		parts := make([]string, 0, len(me))
		for _, e := range me {
			parts = append(parts, oneLine(e))
		}
		return strings.Join(parts, " | ")
	}
	return strings.Join(strings.Fields(err.Error()), " ")
}

// recorder passes the answer through and keeps its status and the start of its body.
type recorder struct {
	http.ResponseWriter
	code     int
	body     bytes.Buffer
	over     bool
	hijacked bool
	sniffed  string
}

// header is the answer's header as the client gets it.
func (r *recorder) header() http.Header {
	h := r.Header().Clone()
	if h.Get("Content-Type") == "" && r.sniffed != "" {
		h.Set("Content-Type", r.sniffed)
	}
	return h
}

func (r *recorder) WriteHeader(code int) {
	if r.code == 0 {
		r.code = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.code = http.StatusOK
	}
	if r.sniffed == "" && len(b) > 0 && r.Header().Get("Content-Type") == "" && r.Header().Get("Content-Encoding") == "" {
		// net/http puts this on the wire without adding it to Header(): check what the client gets.
		r.sniffed = http.DetectContentType(b)
	}
	if !r.over {
		if r.body.Len()+len(b) > bodyCap {
			r.over = true
			r.body.Reset()
		} else {
			r.body.Write(b)
		}
	}
	return r.ResponseWriter.Write(b)
}

func (r *recorder) ReadFrom(src io.Reader) (int64, error) {
	return io.Copy(writerOnly{r}, src)
}

// writerOnly hides ReadFrom so io.Copy goes through Write.
type writerOnly struct{ io.Writer }

func (r *recorder) status() int {
	if r.code == 0 {
		return http.StatusOK
	}
	return r.code
}

func (r *recorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack hands the connection to a WebSocket; its answer was the upgrade, checked by the request alone.
func (r *recorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("apicheck: the connection cannot be hijacked")
	}
	r.hijacked = true
	if r.code == 0 {
		r.code = http.StatusSwitchingProtocols
	}
	return hj.Hijack()
}

// Unwrap lets http.ResponseController reach the connection.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
