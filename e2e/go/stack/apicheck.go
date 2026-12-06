package stack

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The broker the tests run is built with -tags apicheck: it checks every plain HTTP request it gets and every answer
// it gives against proto/openapi/app.yaml and daemon.yaml, and writes one line per request to a report. A test
// fails when its broker answered or was asked anything the spec does not allow, whoever asked: the web app, a daemon,
// or the test itself (docs/engineering/openapi.md).

// APILine is one request in the broker's report.
type APILine struct {
	Listener string `json:"listener"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Op       string `json:"op,omitempty"`
	Status   int    `json:"status"`
	Error    string `json:"error,omitempty"`
}

// apiReport is the report of one broker, across restarts.
type apiReport struct {
	path     string
	mu       sync.Mutex
	accepted int // violations a test asked for and took (TakeAPIViolations)
}

func (b *Broker) apiCheckEnv(t testing.TB) []string {
	b.api = &apiReport{path: filepath.Join(t.TempDir(), "apicheck.jsonl")}
	t.Cleanup(func() { b.api.fail(t) })
	return []string{"BROKER_APICHECK_DIR=" + filepath.Join(Root, "proto", "openapi"), "BROKER_APICHECK_REPORT=" + b.api.path}
}

// APILines is every request the broker's report has so far.
func (b *Broker) APILines() []APILine {
	if b.api == nil {
		b.t.Fatal("this broker runs without the API check")
	}
	return b.api.lines(b.t)
}

// TakeAPIViolations returns the violations so far and accepts them: a test that sends what the spec refuses on
// purpose takes them, so the check does not fail it.
func (b *Broker) TakeAPIViolations() []APILine {
	if b.api == nil {
		b.t.Fatal("this broker runs without the API check")
	}
	b.api.mu.Lock()
	defer b.api.mu.Unlock()
	var bad []APILine
	for _, l := range b.api.lines(b.t) {
		if l.Error != "" {
			bad = append(bad, l)
		}
	}
	b.api.accepted = len(bad)
	return bad
}

func (r *apiReport) lines(t testing.TB) []APILine {
	f, err := os.Open(r.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("api report: %v", err)
	}
	defer func() { _ = f.Close() }()
	var out []APILine
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var l APILine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatalf("api report line %q: %v", sc.Text(), err)
		}
		out = append(out, l)
	}
	return out
}

// fail runs when the test ends, after the broker stopped: every violation not taken fails the test, and with
// E2E_OPENAPI_COVER the report is kept there for the coverage check (mise run e2e:openapi).
func (r *apiReport) fail(t testing.TB) {
	r.mu.Lock()
	skip := r.accepted
	r.mu.Unlock()
	// The violations a test took are left out of both the failure and the coverage report.
	var kept []APILine
	var bad []string
	for _, l := range r.lines(t) {
		if l.Error != "" && skip > 0 {
			skip--
			continue
		}
		kept = append(kept, l)
		if l.Error != "" {
			bad = append(bad, fmt.Sprintf("%s %s %s (%s) -> %d: %s", l.Listener, l.Method, l.Path, l.Op, l.Status, l.Error))
		}
	}
	if dir := os.Getenv("E2E_OPENAPI_COVER"); dir != "" && len(kept) > 0 {
		keep(t, dir, kept)
	}
	if len(bad) == 0 {
		return
	}
	if len(bad) > 20 {
		bad = append(bad[:20], fmt.Sprintf("and %d more", len(bad)-20))
	}
	t.Errorf("the broker's HTTP broke the OpenAPI spec (proto/openapi):\n  %s", strings.Join(bad, "\n  "))
}

// keep writes a report's lines into the coverage folder under a name of its own.
func keep(t testing.TB, dir string, lines []APILine) {
	var b []byte
	for _, l := range lines {
		j, _ := json.Marshal(l)
		b = append(append(b, j...), '\n')
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Errorf("api cover: %v", err)
		return
	}
	f, err := os.CreateTemp(dir, "report-*.jsonl")
	if err != nil {
		t.Errorf("api cover: %v", err)
		return
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write(b); err != nil {
		t.Errorf("api cover: %v", err)
	}
}
