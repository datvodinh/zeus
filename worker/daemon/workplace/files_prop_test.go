package workplace

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/link/linktest"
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

// Bug: the project's files were brought through links that an agent had put in its copy.
// Property: whatever links are in the copy, of files and of folders, and whatever the project's files are meanwhile,
// nothing outside of the copy changes, and nothing of it goes up.
func TestALinkLeadsNowhereOutOfTheCopy(t *testing.T) {
	t.Parallel()
	s := &project{before: func() bool { return false }}
	places := newPlaces(t, &linktest.Broker{HTTP: s}, Config{})
	paths, n := []string{"a.md", "notes/c.md", "notes/deep/d", "notes/new/e"}, 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		out := t.TempDir()
		for i, rel := range paths[:3] {
			write(t, filepath.Join(out, rel), fmt.Sprintf("outside %d", i))
		}
		theirs := contents(t, out)
		folders := func() []string { all, _ := filepath.Glob(filepath.Join(out, "*", "*")); return all }
		was := folders()
		s.files, s.puts = map[string]*version{}, nil
		a := assigned("r1", "codex")
		a.Thread.Id, a.Thread.Project = "mine", fmt.Sprintf("prj_%d", n)
		p := places.Open(a, Stream{})
		p.files = p.copyOfFiles()
		agent, err := p.files.open() // which is all that the agent can change
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = agent.Close() }()
		for range rapid.IntRange(1, 3).Draw(rt, "rounds") {
			for _, rel := range paths {
				switch rapid.SampledFrom([]string{"", "new", "as outside", "gone"}).Draw(rt, rel) {
				case "new":
					s.set(rel, fmt.Sprint("p", s.n))
				case "as outside":
					s.set(rel, theirs[rel])
				case "gone":
					delete(s.files, rel)
				}
			}
			if at := rapid.SampledFrom([]string{"", "a.md", "notes", "notes/c.md", "notes/deep", "notes/deep/d"}).Draw(rt, "link"); at != "" {
				to := filepath.Join(out, at)
				if rapid.Bool().Draw(rt, "relative") {
					to, _ = filepath.Rel(filepath.Dir(filepath.Join(agent.Name(), at)), to)
				}
				_, _ = agent.MkdirAll(filepath.Dir(at), 0o700), agent.RemoveAll(at)
				_ = agent.Symlink(to, at)
			}
			p.SyncDown(t.Context(), time.Now())
			p.sendFiles(t.Context())
			if now := contents(t, out); !maps.Equal(now, theirs) || !slices.Equal(folders(), was) {
				rt.Fatalf("outside of the copy there is now %v, %v, and there was %v, %v", now, folders(), theirs, was)
			}
			if slices.ContainsFunc(s.puts, func(body string) bool { return strings.HasPrefix(body, "outside") }) {
				rt.Fatalf("what is outside of the copy goes up: %q", s.puts)
			}
		}
	})
}
