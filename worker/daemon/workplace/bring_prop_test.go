package workplace

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/worker/daemon/link/linktest"
)

// project is the broker's side of one project's files while others change them. What the project has begins with p, and
// what an agent wrote with a.
type project struct {
	mu    sync.Mutex
	files map[string]*version
	n     int32
	// before is called for each request that is about one file, and says whether that comes to nothing.
	before func() (fails bool)
	puts   []string // the contents that came
	gone   []string // the paths that were deleted
}

type version struct {
	body string
	n    int32
}

func (s *project) set(rel, body string) {
	s.n++
	s.files[rel] = &version{body, s.n}
}

func (s *project) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rel := r.URL.Query().Get("path")
	if rel == "" {
		var list []remoteFile
		for path, v := range s.files {
			list = append(list, remoteFile{Path: path, Sha256: sha(v.body), Size: int64(len(v.body)), Version: v.n, ReadOnly: generatedRel(path)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"files": list})
		return
	}
	if s.before() {
		http.Error(w, "not now", http.StatusBadGateway)
		return
	}
	now := s.files[rel]
	base, _ := strconv.Atoi(r.URL.Query().Get("base"))
	switch r.Method {
	case http.MethodGet:
		if now == nil {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, now.body)
	case http.MethodPut:
		b, _ := io.ReadAll(r.Body)
		s.puts = append(s.puts, string(b))
		clash := now != nil && int(now.n) != base
		if clash {
			rel = fmt.Sprintf("%s (conflict from a thread %d)", rel, s.n)
		}
		s.set(rel, string(b))
		_ = json.NewEncoder(w).Encode(map[string]any{"path": rel, "version": s.files[rel].n, "sha256": sha(string(b)), "conflict": clash})
	case http.MethodDelete:
		s.gone = append(s.gone, rel)
		if now != nil && int(now.n) == base {
			delete(s.files, rel)
		}
	}
}

// contents are those of the files under dir, by their paths.
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		all[filepath.ToSlash(rel)] = read(t, path)
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return all
}

// Bug: a file that changed while it was fetched went up at the end of the turn as a change of the agent's, one that could
// not be fetched as deleted, and a version of the agent's was lost when its file clashed twice. Property: whatever changes or
// fails meanwhile, only what the agent changed goes up, none of it is lost, and it ends with the files the project has.
func TestTheCopyIsTheProjectsButForWhatTheAgentChanged(t *testing.T) {
	t.Parallel()
	s := &project{}
	places := newPlaces(t, &linktest.Broker{HTTP: s}, Config{})
	paths := []string{"a.md", "b.txt", "notes/c.md", "notes/d", "README.md"}
	threads, texts := 0, 0
	rapid.Check(t, func(rt *rapid.T) {
		one := func(of string, n int) int { return rapid.IntRange(0, n-1).Draw(rt, of) }
		path := func() string { return paths[one("path", len(paths))] }
		text := func(whose string) string { texts++; return fmt.Sprintf("%s%d", whose, texts) }
		s.files, s.puts, s.gone = map[string]*version{}, nil, nil
		project := func() {
			if rel := path(); one("project", 4) > 0 || generatedRel(rel) {
				s.set(rel, text("p"))
			} else {
				delete(s.files, rel)
			}
		}
		s.set("README.md", text("p"))
		at := func(thread string) *Place {
			a := assigned("r1", "codex")
			a.Thread.Id, a.Thread.Project = thread, fmt.Sprintf("prj_%d", threads)
			p := places.Open(a, Stream{})
			p.files = p.copyOfFiles()
			return p
		}
		threads++
		mine, others := at("mine"), []*Place{at("other"), at("another")}
		dir := mine.files.dir
		unsent, deleted := map[string]bool{}, map[string]bool{}
		wrote := func(rel, body string) {
			if was := read(t, filepath.Join(dir, rel)); strings.HasPrefix(was, "a") {
				delete(unsent, was) // the agent itself has no use for it any more
			}
			if body == "" {
				_ = os.Remove(filepath.Join(dir, rel))
				deleted[rel] = true
				return
			}
			_ = os.Chmod(filepath.Join(dir, rel), 0o600)
			write(t, filepath.Join(dir, rel), body)
			unsent[body] = !generatedRel(rel)
		}
		// Whoever serves a request holds the lock, and rapid has one goroutine at a time then.
		calm := false
		s.before = func() bool {
			if calm {
				return false
			}
			for range max(0, one("meanwhile", 5)-3) {
				project()
			}
			return one("fails", 8) == 0
		}
		locked := func(do func()) { s.mu.Lock(); defer s.mu.Unlock(); do() }
		for range 1 + one("rounds", 4) {
			for range one("changes of the project", 4) {
				locked(project)
			}
			if k := one("another copy", 3); k < len(others) {
				others[k].SyncDown(t.Context(), time.Now())
				write(t, filepath.Join(others[k].files.dir, "a.md"), text("o")) // one that differs
			}
			mine.SyncDown(t.Context(), time.Now())
			for range one("changes of the agent", 4) {
				rel, body := path(), ""
				if one("agent", 4) > 0 {
					body = text("a")
				}
				wrote(rel, body)
			}
			s.puts, s.gone = nil, nil
			mine.sendFiles(t.Context())
			for _, body := range s.puts {
				if !unsent[body] {
					rt.Fatalf("%q goes up, and the agent has not written that, or it went up before", body)
				}
				delete(unsent, body)
			}
			for _, rel := range s.gone {
				if !deleted[rel] {
					rt.Fatalf("%s is to be deleted, and the agent has not done that", rel)
				}
			}
			have := slices.Collect(maps.Values(contents(t, dir)))
			for body, counts := range unsent {
				if counts && !slices.Contains(have, body) {
					rt.Fatalf("%q is lost", body)
				}
			}
		}
		calm = true
		mine.sendFiles(t.Context())
		mine.SyncDown(t.Context(), time.Now())
		want := map[string]string{}
		for rel, v := range s.files {
			want[rel] = v.body
		}
		if have := contents(t, dir); !maps.Equal(have, want) {
			rt.Fatalf("the agent has\n%v\nand the project\n%v", have, want)
		}
		if left := contents(t, mine.files.parts()); len(left) > 0 {
			rt.Fatalf("parts are left: %v", left)
		}
	})
}
