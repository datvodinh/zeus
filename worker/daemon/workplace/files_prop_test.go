package workplace

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

// Bug: changed files went up at turn end with no Content-Type, which proto/openapi/daemon.yaml (runFilePut) refuses.
// Property: any file goes up as a PUT of exactly its bytes, named application/octet-stream, on its path and with the
// version the agent had.
func TestFilePutSaysWhatItSends(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := rapid.StringMatching(`r_[a-z0-9]{4,16}`).Draw(t, "run")
		rel := rapid.StringMatching(`[a-zA-Z0-9 _./&?=%+-]{1,40}`).Draw(t, "path")
		base := rapid.Int32Range(0, 1<<20).Draw(t, "base")
		body := rapid.SliceOfN(rapid.Byte(), 0, 512).Draw(t, "body")
		p := &Place{id: id}
		req := filePut(context.Background(), p.filesURL("https://broker.test", rel), base, bytes.NewReader(body))
		if req.Method != http.MethodPut || req.Header.Get("Content-Type") != "application/octet-stream" {
			t.Fatalf("method %s, content type %q", req.Method, req.Header.Get("Content-Type"))
		}
		q := req.URL.Query()
		if req.URL.Path != "/v1/files/"+id+"/raw" || q.Get("path") != rel || q.Get("base") != strconv.Itoa(int(base)) {
			t.Fatalf("url %s: path %q base %q", req.URL, q.Get("path"), q.Get("base"))
		}
		got, _ := io.ReadAll(req.Body)
		if !bytes.Equal(got, body) {
			t.Fatalf("body %d bytes, sent %d", len(got), len(body))
		}
	})
}
