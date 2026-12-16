package pushgate

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"pgregory.net/rapid"
)

// Whatever ref updates a push carries, it reaches GitHub only when its permit names every one of them, and then
// byte for byte as the computer sent it.
func TestAPushReachesGitHubOnlyWhenThePermitNamesEveryRefProp(t *testing.T) {
	var mu sync.Mutex
	var got []byte
	var reached bool
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got, reached = b, true
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
	}))
	defer up.Close()
	s := &Service{
		Machine: func(*http.Request) (string, int, string) { return "m1", 0, "" },
		Token:   func(context.Context, string) (string, error) { return writeToken, nil },
		Web:     func() string { return up.URL },
	}
	mux := http.NewServeMux()
	for pattern, h := range s.Routes() {
		mux.HandleFunc(pattern, h)
	}
	gate := httptest.NewServer(mux)
	defer gate.Close()
	refs := []string{"refs/heads/thread/t1", "refs/heads/thread/t2", "refs/heads/main", "refs/heads/zeus/integration", "refs/tags/v1"}
	rapid.Check(t, func(rt *rapid.T) {
		permitted := rapid.SliceOfNDistinct(rapid.SampledFrom(refs), 1, 2, rapid.ID[string]).Draw(rt, "permitted")
		pushed := rapid.SliceOfNDistinct(rapid.SampledFrom(refs), 1, 4, rapid.ID[string]).Draw(rt, "pushed")
		var lines []string
		for _, ref := range pushed {
			lines = append(lines, oldID+" "+newID+" "+ref)
		}
		in := body("report-status side-band-64k", lines, "PACK"+rapid.StringN(0, 64, -1).Draw(rt, "pack"))
		permit := s.Issue("m1", "acme/web", permitted)
		mu.Lock()
		got, reached = nil, false
		mu.Unlock()
		req, _ := http.NewRequest(http.MethodPost, gate.URL+"/v1/push/acme/web/git-receive-pack", bytes.NewReader(in))
		req.Header.Set("Authorization", "Bearer "+permit)
		req.Header.Set("Content-Type", "application/x-git-receive-pack-request")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			rt.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		all := true
		for _, ref := range pushed {
			all = all && slices.Contains(permitted, ref)
		}
		mu.Lock()
		defer mu.Unlock()
		if reached != all {
			rt.Fatalf("pushed %v with a permit for %v: reached GitHub %v", pushed, permitted, reached)
		}
		if reached && !bytes.Equal(got, in) {
			rt.Fatalf("GitHub got %q, the computer sent %q", got, in)
		}
	})
}
