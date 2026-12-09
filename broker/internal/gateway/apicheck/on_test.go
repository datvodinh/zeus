//go:build apicheck

package apicheck

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

const spec = `openapi: 3.0.3
info:
  title: test
  version: "1"
paths:
  /v1/things:
    get:
      operationId: listThings
      parameters:
        - name: limit
          in: query
          required: true
          schema:
            type: integer
      responses:
        "200":
          description: The things
          content:
            application/json:
              schema:
                type: object
                required: [things]
                properties:
                  things:
                    type: array
                    items:
                      type: string
        "400":
          description: An error
          content:
            text/plain:
              schema:
                type: string
    post:
      operationId: makeThing
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties:
                name:
                  type: string
      responses:
        "204":
          description: Made
  /v1/socket:
    get:
      operationId: socket
      responses:
        "101":
          description: The connection becomes a WebSocket
  /.well-known/thing:
    get:
      operationId: wellKnown
      responses:
        "200":
          description: A file
          content:
            application/octet-stream:
              schema:
                type: string
                format: binary
`

// check makes a checker on the test spec and returns it with a function that reads its report so far.
func check(t *testing.T) (*checker, func() []Line) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "app.yaml")
	if err := os.WriteFile(path, []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "report.jsonl")
	c, err := newChecker("app", path, out)
	if err != nil {
		t.Fatal(err)
	}
	return c, func() []Line { return lines(t, out) }
}

func lines(t *testing.T, path string) []Line {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []Line
	for row := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		if row == "" {
			continue
		}
		var l Line
		if err := json.Unmarshal([]byte(row), &l); err != nil {
			t.Fatalf("report line %q: %v", row, err)
		}
		out = append(out, l)
	}
	return out
}

func answer(status int, contentType, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
}

func do(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	var rd io.Reader = http.NoBody
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, target, rd)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestTrafficIsCheckedAgainstTheSpec(t *testing.T) {
	const good = `{"things":["a"]}`
	cases := []struct {
		name           string
		method, target string
		body           string
		h              http.Handler
		op             string
		status         int
		// wantErr is a part of the report's error; "" means the line reports none.
		wantErr string
	}{
		{"a request and answer the spec states", "GET", "/v1/things?limit=2", "", answer(200, "application/json", good), "listThings", 200, ""},
		{"a stated error answer", "GET", "/v1/things?limit=2", "", answer(400, "text/plain; charset=utf-8", "no"), "listThings", 400, ""},
		{"a request without a required parameter", "GET", "/v1/things", "", answer(200, "application/json", good), "listThings", 200, "request: "},
		{"a parameter of the wrong type", "GET", "/v1/things?limit=many", "", answer(200, "application/json", good), "listThings", 200, "request: "},
		{"a status the spec does not state", "GET", "/v1/things?limit=2", "", answer(500, "text/plain", "boom"), "listThings", 500, "response: "},
		{"a body that breaks the schema", "GET", "/v1/things?limit=2", "", answer(200, "application/json", `{"things":"a"}`), "listThings", 200, "response: "},
		{"a body without a required field", "GET", "/v1/things?limit=2", "", answer(200, "application/json", `{}`), "listThings", 200, "response: "},
		{"a body that is not JSON", "GET", "/v1/things?limit=2", "", answer(200, "application/json", `{"things":[`), "listThings", 200, "response: "},
		{"a content type the spec does not state", "GET", "/v1/things?limit=2", "", answer(200, "text/html", good), "listThings", 200, "response: "},
		{"a request body the spec states", "POST", "/v1/things", `{"name":"x"}`, answer(204, "", ""), "makeThing", 204, ""},
		{"a request body without a required field", "POST", "/v1/things", `{}`, answer(204, "", ""), "makeThing", 204, "request: "},
		{"a truncated request body", "POST", "/v1/things", `{"name":`, answer(204, "", ""), "makeThing", 204, "request: "},
		{"a route the spec lacks, answered", "GET", "/v1/unknown", "", answer(200, "text/plain", "hi"), "", 200, "no operation in the spec"},
		{"a method the spec lacks, answered", "DELETE", "/v1/things", "", answer(204, "", ""), "", 204, "no operation in the spec"},
		{"a route the spec lacks, refused", "GET", "/v1/unknown", "", answer(404, "text/plain", "no"), "", 404, ""},
		{"a method the spec lacks, refused", "DELETE", "/v1/things", "", answer(405, "text/plain", "no"), "", 405, ""},
		{"a well-known file", "GET", "/.well-known/thing", "", answer(200, "application/octet-stream", "\x00\x01"), "wellKnown", 200, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ck, report := check(t)
			w := do(ck.wrap(c.h), c.method, c.target, c.body)
			if w.Code != c.status {
				t.Errorf("the client got %d, want the handler's %d", w.Code, c.status)
			}
			got := report()
			if len(got) != 1 {
				t.Fatalf("%d report lines, want 1: %+v", len(got), got)
			}
			l := got[0]
			path, _, _ := strings.Cut(c.target, "?")
			if l.Listener != "app" || l.Method != c.method || l.Path != path || l.Op != c.op || l.Status != c.status {
				t.Errorf("line = %+v", l)
			}
			if c.wantErr == "" && l.Error != "" {
				t.Errorf("error = %q, want none", l.Error)
			}
			if c.wantErr != "" && !strings.Contains(l.Error, c.wantErr) {
				t.Errorf("error = %q, want it to say %q", l.Error, c.wantErr)
			}
			if strings.ContainsAny(l.Error, "\n\t") {
				t.Errorf("error is not one line: %q", l.Error)
			}
		})
	}
}

func TestBothSidesOfABrokenExchangeAreReported(t *testing.T) {
	ck, report := check(t)
	do(ck.wrap(answer(200, "application/json", `{}`)), "GET", "/v1/things", "")
	l := report()[0]
	if !strings.Contains(l.Error, "request: ") || !strings.Contains(l.Error, "; response: ") {
		t.Errorf("error = %q, want the request's and the response's", l.Error)
	}
}

func TestPathsOutsideTheAPIAreNotChecked(t *testing.T) {
	ck, report := check(t)
	h := ck.wrap(answer(200, "text/html", "<html>"))
	for _, target := range []string{"/", "/index.html", "/assets/app.js", "/v1", "/v2/things", "/well-known/thing"} {
		if w := do(h, "GET", target, ""); w.Code != 200 || w.Body.String() != "<html>" {
			t.Errorf("%s: answer = %d %q", target, w.Code, w.Body.String())
		}
	}
	if got := report(); len(got) != 0 {
		t.Errorf("report = %+v, want nothing for the web app's files", got)
	}
}

func TestChecked(t *testing.T) {
	for path, want := range map[string]bool{
		"/v1/x": true, "/v1/": true, "/.well-known/apple-app-site-association": true,
		"/v1": false, "/": false, "": false, "/assets/v1/x": false, "/V1/x": false, "/.well-known": false,
	} {
		if got := checked(path); got != want {
			t.Errorf("checked(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestTheAnswerReachesTheClientUnchanged(t *testing.T) {
	ck, _ := check(t)
	h := ck.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("X-Seen", string(got))
		w.WriteHeader(http.StatusBadGateway)
		// A second WriteHeader is the handler's mistake; the first one stands for the client and the report.
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "part one, ")
		_, _ = io.WriteString(w, "part two")
	}))
	w := do(h, "POST", "/v1/things", `{"name":"x"}`)
	if w.Code != http.StatusBadGateway || w.Body.String() != "part one, part two" {
		t.Errorf("answer = %d %q", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Seen"); got != `{"name":"x"}` {
		t.Errorf("the handler read %q, want the request body the checker read first", got)
	}
}

func TestAnAnswerWithoutAStatusIsOK(t *testing.T) {
	ck, report := check(t)
	silent := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	do(ck.wrap(silent), "GET", "/v1/unknown", "")
	if l := report()[0]; l.Status != 200 || !strings.Contains(l.Error, "no operation in the spec") {
		t.Errorf("line = %+v, want a 200 the spec lacks", l)
	}
}

func TestAnAnswerWithNoContentTypeIsCheckedAsTheClientSeesIt(t *testing.T) {
	ck, report := check(t)
	do(ck.wrap(answer(200, "", `{"things":[]}`)), "GET", "/v1/things?limit=1", "")
	if l := report()[0]; !strings.Contains(l.Error, "response: ") {
		t.Errorf("line = %+v, want the sniffed text/plain refused where the spec states JSON", l)
	}
	ck, report = check(t)
	do(ck.wrap(answer(400, "", "plain words")), "GET", "/v1/things?limit=1", "")
	if l := report()[0]; l.Error != "" {
		t.Errorf("error = %q, want none: plain words sniff as the text/plain the spec states", l.Error)
	}
}

func TestAnAnswerOverTheCapIsCheckedWithoutItsBody(t *testing.T) {
	ck, report := check(t)
	huge := strings.Repeat("x", bodyCap+1)
	w := do(ck.wrap(answer(200, "application/json", huge)), "GET", "/v1/things?limit=1", "")
	if w.Body.Len() != len(huge) {
		t.Errorf("the client got %d bytes of %d", w.Body.Len(), len(huge))
	}
	if l := report()[0]; l.Error != "" || l.Status != 200 {
		t.Errorf("line = %+v, want the status and type checked and the body left out", l)
	}
	ck, report = check(t)
	do(ck.wrap(answer(200, "application/json", strings.Repeat("x", bodyCap))), "GET", "/v1/things?limit=1", "")
	if l := report()[0]; !strings.Contains(l.Error, "response: ") {
		t.Errorf("line = %+v, want a body at the cap still checked", l)
	}
}

func TestACopiedBodyIsChecked(t *testing.T) {
	ck, report := check(t)
	h := ck.wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, strings.NewReader(`{"things":7}`))
	}))
	if w := do(h, "GET", "/v1/things?limit=1", ""); w.Body.String() != `{"things":7}` {
		t.Errorf("body = %q", w.Body.String())
	}
	if l := report()[0]; !strings.Contains(l.Error, "response: ") {
		t.Errorf("line = %+v, want the copied body checked against the schema", l)
	}
}

func TestAnUpgradeIsCheckedByItsRequestAlone(t *testing.T) {
	ck, report := check(t)
	done := make(chan struct{})
	srv := httptest.NewServer(ck.wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		defer close(done)
		conn, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: test\r\n\r\n")
		_ = conn.Close()
	})))
	defer srv.Close()
	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_, _ = io.WriteString(conn, "GET /v1/socket HTTP/1.1\r\nHost: x\r\n\r\n")
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("status = %d", res.StatusCode)
	}
	<-done
	srv.Close()
	got := report()
	if len(got) != 1 || got[0].Op != "socket" || got[0].Status != 101 || got[0].Error != "" {
		t.Errorf("report = %+v, want one clean 101 line", got)
	}
}

func TestRecorderOnAWriterThatCannotBeHijackedOrFlushed(t *testing.T) {
	type plain struct{ http.ResponseWriter }
	r := &recorder{ResponseWriter: plain{httptest.NewRecorder()}}
	if _, _, err := r.Hijack(); err == nil {
		t.Error("Hijack on a writer that cannot be hijacked returned no error")
	}
	if r.hijacked {
		t.Error("a refused hijack was counted as one")
	}
	r.Flush()
	if r.status() != http.StatusOK {
		t.Errorf("status = %d before anything was written, want 200", r.status())
	}
}

func TestRecorderFlushReachesTheClient(t *testing.T) {
	under := httptest.NewRecorder()
	r := &recorder{ResponseWriter: under}
	_, _ = r.Write([]byte("x"))
	r.Flush()
	if !under.Flushed {
		t.Error("the flush did not reach the writer underneath")
	}
	if r.Unwrap() != http.ResponseWriter(under) {
		t.Error("Unwrap is not the writer underneath")
	}
}

func TestOneLine(t *testing.T) {
	if got := oneLine(errors.New("a\n  b\t c ")); got != "a b c" {
		t.Errorf("oneLine = %q", got)
	}
	multi := openapi3.MultiError{errors.New("first\nline"), openapi3.MultiError{errors.New("second"), errors.New("third")}}
	if got := oneLine(multi); got != "first line | second | third" {
		t.Errorf("oneLine = %q", got)
	}
}

func TestASpecThatDoesNotLoadIsAnError(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "report.jsonl")
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cases := map[string]string{
		"a file that is not there": filepath.Join(dir, "missing.yaml"),
		"not YAML":                 write("garbage.yaml", "{{{ not yaml"),
		"an empty file":            write("empty.yaml", ""),
		"a truncated spec":         write("cut.yaml", spec[:len(spec)/2]),
		"YAML that is not a spec":  write("other.yaml", "paths: 7\n"),
		"a spec with no info":      write("noinfo.yaml", "openapi: 3.0.3\npaths: {}\n"),
	}
	for name, path := range cases {
		if c, err := newChecker("app", path, out); err == nil || c != nil {
			t.Errorf("%s: newChecker returned (%v, %v), want an error", name, c, err)
		}
	}
	good := write("app.yaml", spec)
	if _, err := newChecker("app", good, filepath.Join(dir, "no-such-folder", "report.jsonl")); err == nil {
		t.Error("a report that cannot be opened is not an error")
	}
}

func TestTwoListenersShareOneReport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.yaml")
	if err := os.WriteFile(path, []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "report.jsonl")
	app, err := newChecker("app", path, out)
	if err != nil {
		t.Fatal(err)
	}
	daemon, err := newChecker("daemon", path, out)
	if err != nil {
		t.Fatal(err)
	}
	if app.report != daemon.report {
		t.Error("two checkers on one file do not share its lock")
	}
	ok := answer(204, "", "")
	do(app.wrap(ok), "POST", "/v1/things", `{"name":"a"}`)
	do(daemon.wrap(ok), "POST", "/v1/things", `{"name":"b"}`)
	do(app.wrap(ok), "POST", "/v1/things", `{"name":"c"}`)
	var who []string
	for _, l := range lines(t, out) {
		who = append(who, l.Listener)
	}
	if strings.Join(who, ",") != "app,daemon,app" {
		t.Errorf("listeners in the report = %v", who)
	}
}

func TestWrapChecksOnlyWhenToldWhere(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.yaml"), []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "report.jsonl")
	h := answer(200, "text/plain", "hi")

	t.Setenv("BROKER_APICHECK_DIR", "")
	t.Setenv("BROKER_APICHECK_REPORT", out)
	do(Wrap("app", h), "GET", "/v1/unknown", "")
	t.Setenv("BROKER_APICHECK_DIR", dir)
	t.Setenv("BROKER_APICHECK_REPORT", "")
	do(Wrap("app", h), "GET", "/v1/unknown", "")
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a report was written with half the settings (%v)", err)
	}

	t.Setenv("BROKER_APICHECK_REPORT", out)
	do(Wrap("app", h), "GET", "/v1/unknown", "")
	if got := lines(t, out); len(got) != 1 || got[0].Listener != "app" || got[0].Error == "" {
		t.Errorf("report = %+v, want the unknown route reported", got)
	}
}

func TestTheRepositorysSpecsLoad(t *testing.T) {
	for _, listener := range []string{"app", "daemon"} {
		path := filepath.Join("..", "..", "..", "..", "proto", "openapi", listener+".yaml")
		if _, err := newChecker(listener, path, filepath.Join(t.TempDir(), "report.jsonl")); err != nil {
			t.Errorf("%s: %v", listener, err)
		}
	}
}
