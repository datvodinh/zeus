package artifacts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
)

const csvWorker = `{"rules":[
 {"match":["start: sheet"],"steps":[
   {"tool":"Bash","input":{"command":"mkdir -p artifacts/sheet && printf '<!doctype html><title>Sheet</title><script src=\"/lib/papaparse@5.7.2/papaparse.min.js\"></script><p id=n></p>\\n' > artifacts/sheet/index.html","description":"Draft"}},
   {"mcp":"artifact_publish","args":{"path":"artifacts/sheet","kind":"html","title":"Sheet"}},
   {"text":"Published the sheet."}]}
]}`

// T2.7: a page loads libraries only from /lib/ on its content host. Bytes that are not the pinned ones are 503 and
// never kept, and a file that is not pinned is 404 without asking the source. The pinned bytes served are TestLib* in
// the content package, since a test has no copy of a real library.
func TestAPageLoadsOnlyPinnedLibraries(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		_, _ = w.Write([]byte("window.Papa = 'not the pinned bytes';\n"))
	}))
	t.Cleanup(source.Close)
	askedFor := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), asked...)
	}

	b := stack.StartBroker(t, stack.Options{Content: true, Env: []string{"BROKER_LIB_SOURCE=" + source.URL}})
	br, app := b.Owner()
	b.StartCoordinator(plainCoord)
	pr := kit.NewProject(t, app, "Ledger")
	b.Pair(app, stack.MachineOpts{Name: "worker", Role: "code", Scenario: csvWorker})
	th := kit.StartThread(t, app, pr.Id, "start: sheet")
	kit.WaitIdle(t, app, pr.Id, th.Id)

	_, _, body := get(t, br, b.URL+"/v1/artifacts/"+pr.Id+"/sheet/open?version=1")
	var addr struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(body), &addr); err != nil || addr.URL == "" {
		t.Fatalf("open: %q %v", body, err)
	}
	st, h, page := fetch(t, loopback, addr.URL)
	if st != http.StatusOK || !strings.Contains(page, `src="/lib/papaparse@5.7.2/papaparse.min.js"`) {
		t.Fatalf("the page: %d %q", st, page)
	}
	lib := b.ContentURL + "/lib/"
	csp := h.Get("Content-Security-Policy")
	for _, part := range []string{"script-src " + addr.URL + " " + lib, "style-src " + addr.URL + " " + lib, "font-src " + addr.URL + " " + lib} {
		if !strings.Contains(csp, part) {
			t.Errorf("the page's policy has no %q: %s", part, csp)
		}
	}

	pinned := lib + "papaparse@5.7.2/papaparse.min.js"
	for range 2 {
		if st, _, _ := fetch(t, loopback, pinned); st != http.StatusServiceUnavailable {
			t.Fatalf("a pinned file whose source changed its bytes: %d, want 503", st)
		}
	}
	if got := askedFor(); len(got) != 2 || got[0] != "/papaparse@5.7.2/papaparse.min.js" || got[1] != got[0] {
		t.Fatalf("the source was asked for %v, want the pinned file twice: bytes that are not the pinned ones are never kept", got)
	}
	if st, _, _ := fetch(t, loopback, lib+"left-pad@1.3.0/index.js"); st != http.StatusNotFound {
		t.Fatalf("a file that is not pinned: %d, want 404", st)
	}
	if got := askedFor(); len(got) != 2 {
		t.Fatalf("the source was asked for a file that is not pinned: %v", got)
	}
}
