package openapi

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"example.com/app/e2e/stack"
)

// Every operation in proto/openapi was answered with success at least once across the suite, and no request broke
// the spec. It reads the reports every broker kept in E2E_OPENAPI_COVER while the suite ran, so it runs only as the
// last step of mise run e2e:openapi (E2E_OPENAPI_CHECK=1); the web tests' brokers are in it too.
func TestEverySpecOperationIsDriven(t *testing.T) {
	dir := os.Getenv("E2E_OPENAPI_COVER")
	if os.Getenv("E2E_OPENAPI_CHECK") == "" || dir == "" {
		t.Skip("runs at the end of mise run e2e:openapi")
	}
	driven := map[string]bool{}
	var bad []string
	files, _ := filepath.Glob(filepath.Join(dir, "report-*.jsonl"))
	if len(files) == 0 {
		t.Fatalf("no reports in %s: did the suite run with E2E_OPENAPI_COVER?", dir)
	}
	for _, f := range files {
		for _, l := range readReport(t, f) {
			if l.Error != "" {
				bad = append(bad, l.Listener+" "+l.Method+" "+l.Path+": "+l.Error)
			}
			if l.Op != "" && l.Error == "" && l.Status < 400 {
				driven[l.Listener+" "+l.Op] = true
			}
		}
	}
	if len(bad) > 0 {
		t.Errorf("%d requests broke the spec, for example:\n  %s", len(bad), strings.Join(first(bad, 20), "\n  "))
	}
	var missing []string
	for _, listener := range []string{"app", "daemon"} {
		for _, op := range operations(t, listener) {
			if !driven[listener+" "+op] {
				missing = append(missing, listener+" "+op)
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("no e2e test drives these operations to success; add one that does:\n  %s", strings.Join(missing, "\n  "))
	}
}

func readReport(t *testing.T, path string) []stack.APILine {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var out []stack.APILine
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var l stack.APILine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		out = append(out, l)
	}
	return out
}

// operations lists the operationIds of one listener's spec.
func operations(t *testing.T, listener string) []string {
	b, err := os.ReadFile(filepath.Join(stack.Root, "proto", "openapi", listener+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			OperationID string `yaml:"operationId"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%s.yaml: %v", listener, err)
	}
	var ops []string
	for path, methods := range doc.Paths {
		for method, op := range methods {
			if op.OperationID == "" {
				t.Errorf("%s.yaml: %s %s has no operationId", listener, method, path)
				continue
			}
			ops = append(ops, op.OperationID)
		}
	}
	return ops
}

func first(s []string, n int) []string {
	if len(s) > n {
		return append(s[:n:n], "…")
	}
	return s
}
