package runner

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
)

// store is the broker's side of a project's files: what it holds, and what the run asked of it.
type store struct {
	mu       sync.Mutex
	files    map[string]remoteFile
	bodies   map[string]string
	puts     []string
	deletes  []string
	conflict map[string]string
	listCode int
	badList  bool
}

func newStore() *store {
	return &store{files: map[string]remoteFile{}, bodies: map[string]string{}, conflict: map[string]string{}, listCode: http.StatusOK}
}

func (s *store) put(path, body string, version int32, readOnly bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = remoteFile{Path: path, Sha256: sha(body), Size: int64(len(body)), Version: version, ReadOnly: readOnly}
	s.bodies[path] = body
}

func (s *store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rel := r.URL.Query().Get("path")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/files/r1":
		w.WriteHeader(s.listCode)
		if s.badList {
			_, _ = io.WriteString(w, `{"files":[{"path":`)
			return
		}
		list := []remoteFile{}
		for _, f := range s.files {
			list = append(list, f)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"files": list})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/files/r1/raw":
		body, ok := s.bodies[rel]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, body)
	case r.Method == http.MethodPut && r.URL.Path == "/v1/files/r1/raw":
		b, _ := io.ReadAll(r.Body)
		s.puts = append(s.puts, rel+"@"+r.URL.Query().Get("base")+"="+string(b))
		if strings.HasPrefix(rel, "refused/") {
			http.Error(w, `{"error":"no"}`, http.StatusForbidden)
			return
		}
		out := map[string]any{"path": rel, "version": 7, "sha256": sha(string(b))}
		if to := s.conflict[rel]; to != "" {
			out["path"], out["conflict"] = to, true
		}
		_ = json.NewEncoder(w).Encode(out)
	case r.Method == http.MethodDelete && r.URL.Path == "/v1/files/r1/raw":
		s.deletes = append(s.deletes, rel+"@"+r.URL.Query().Get("base"))
	default:
		http.NotFound(w, r)
	}
}

func (s *store) sent() (puts, deletes []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	puts, deletes = slices.Clone(s.puts), slices.Clone(s.deletes)
	sort.Strings(puts)
	sort.Strings(deletes)
	return puts, deletes
}

// syncer is a run with project files, synced against s.
func syncer(t *testing.T, s *store) *run {
	t.Helper()
	a := assigned("r1", "codex")
	a.Thread.Project = "prj_1"
	r := newRun(newRunner(t, &broker{http: s}, Config{}), a)
	r.files = r.projectFiles()
	return r
}

func TestSyncDownBringsTheProjectsFilesAndRemembersTheirVersions(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("notes/plan.md", "the plan", 3, false)
	s.put("README.md", "map", 9, true)
	s.put("../escape.txt", "out", 1, false)
	r := syncer(t, s)
	r.syncDown(t.Context())
	dir := r.files.dir
	if read(t, filepath.Join(dir, "notes", "plan.md")) != "the plan" || read(t, filepath.Join(dir, "README.md")) != "map" {
		t.Fatalf("the files were not brought down: %q", read(t, filepath.Join(dir, "notes", "plan.md")))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape.txt")); err == nil {
		t.Fatal("a path that leaves the project folder was written")
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(filepath.Join(dir, "README.md")); st.Mode().Perm() != 0o400 {
			t.Errorf("a file the broker renders has mode %v, want read-only", st.Mode().Perm())
		}
	}
	state := r.files.load()
	if len(state) != 1 || state["notes/plan.md"] != (syncEntry{Version: 3, Sha: sha("the plan")}) {
		t.Fatalf("remembered %v: only what this run may change is tracked", state)
	}
	s.put("README.md", "a newer map", 10, true)
	s.put("notes/plan.md", "the plan, revised", 4, false)
	r.syncDown(t.Context())
	if read(t, filepath.Join(dir, "README.md")) != "a newer map" || read(t, filepath.Join(dir, "notes", "plan.md")) != "the plan, revised" {
		t.Fatal("newer files from the broker did not replace the unchanged ones")
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, "notes")); len(ents) != 1 {
		t.Fatalf("an unchanged file left a conflict copy or a part file: %v", ents)
	}
}

func TestSyncDownKeepsWhatThisRunChanged(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("a.md", "v1", 1, false)
	s.put("b.md", "v1", 1, false)
	s.put("gone.md", "v1", 1, false)
	s.put("gone-edited.md", "v1", 1, false)
	r := syncer(t, s)
	r.syncDown(t.Context())
	dir := r.files.dir
	write(t, filepath.Join(dir, "a.md"), "mine")
	write(t, filepath.Join(dir, "b.md"), "mine too")
	write(t, filepath.Join(dir, "gone-edited.md"), "mine as well")
	write(t, filepath.Join(dir, "new-here.md"), "a file the broker has under another content")
	s.put("b.md", "theirs", 2, false)
	s.put("new-here.md", "theirs", 1, false)
	s.mu.Lock()
	for _, p := range []string{"gone.md", "gone-edited.md"} {
		delete(s.files, p)
		delete(s.bodies, p)
	}
	s.mu.Unlock()
	r.syncDown(t.Context())
	if got := read(t, filepath.Join(dir, "a.md")); got != "mine" {
		t.Errorf("a file changed only here became %q", got)
	}
	if read(t, filepath.Join(dir, "b.md")) != "theirs" || read(t, filepath.Join(dir, "b (conflict, this computer).md")) != "mine too" {
		t.Errorf("a file changed here and there: %q and %q", read(t, filepath.Join(dir, "b.md")), read(t, filepath.Join(dir, "b (conflict, this computer).md")))
	}
	if read(t, filepath.Join(dir, "new-here.md")) != "theirs" || !strings.HasPrefix(read(t, filepath.Join(dir, "new-here (conflict, this computer).md")), "a file the broker") {
		t.Error("a file made here that the broker also has did not keep both")
	}
	if _, err := os.Stat(filepath.Join(dir, "gone.md")); err == nil {
		t.Error("a file deleted on the broker and unchanged here is still here")
	}
	if got := read(t, filepath.Join(dir, "gone-edited.md")); got != "mine as well" {
		t.Errorf("a file deleted on the broker but changed here became %q", got)
	}
	state := r.files.load()
	if _, tracked := state["gone-edited.md"]; tracked || state["b.md"].Version != 2 || state["a.md"].Version != 1 {
		t.Errorf("remembered %v", state)
	}
}

func TestSyncDownLeavesTheFolderAloneWhenTheListCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*store){
		"the broker refuses":    func(s *store) { s.listCode = http.StatusForbidden },
		"the list is cut short": func(s *store) { s.badList = true },
		"a file cannot be fetched": func(s *store) {
			delete(s.bodies, "a.md")
			f := s.files["a.md"]
			f.Version, f.Sha256 = 2, sha("v2")
			s.files["a.md"] = f
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStore()
			s.put("a.md", "v1", 1, false)
			r := syncer(t, s)
			r.syncDown(t.Context())
			s.mu.Lock()
			breakIt(s)
			s.mu.Unlock()
			r.syncDown(t.Context())
			if got := read(t, filepath.Join(r.files.dir, "a.md")); got != "v1" {
				t.Fatalf("the file became %q", got)
			}
			if st := r.files.load()["a.md"]; st.Version != 1 {
				t.Fatalf("remembered %v for a file that was not fetched", st)
			}
			if ents, _ := os.ReadDir(r.files.dir); len(ents) != 1 {
				t.Fatalf("the folder holds %v", ents)
			}
		})
	}
}

func TestSyncUpSendsWhatTheTurnChangedAndLeavesSecretsHere(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("kept.md", "same", 2, false)
	s.put("edited.md", "v1", 4, false)
	s.put("removed.md", "v1", 5, false)
	s.put("README.md", "map", 9, true)
	r := syncer(t, s)
	r.known = [][]byte{[]byte("leased-value-0123")}
	r.syncDown(t.Context())
	dir := r.files.dir
	write(t, filepath.Join(dir, "edited.md"), "v2")
	write(t, filepath.Join(dir, "outputs", "new.txt"), "made here")
	write(t, filepath.Join(dir, ".env"), "TOKEN=1")
	write(t, filepath.Join(dir, "dump.txt"), "holds leased-value-0123")
	write(t, filepath.Join(dir, "memory", "mine.md"), "not the run's to write")
	write(t, filepath.Join(dir, "half.bin.part"), "a download in flight")
	write(t, filepath.Join(dir, ".git", "config"), "[core]")
	write(t, filepath.Join(dir, "node_modules", "x", "index.js"), "module")
	write(t, filepath.Join(dir, "refused", "x.txt"), "the broker says no")
	if err := os.Remove(filepath.Join(dir, "removed.md")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("/etc/hosts", filepath.Join(dir, "link")); err != nil {
			t.Fatal(err)
		}
	}
	left := r.syncUp(t.Context())
	sort.Strings(left)
	if !slices.Equal(left, []string{".env", "dump.txt"}) {
		t.Errorf("left here: %v, want the secrets only", left)
	}
	puts, deletes := s.sent()
	wantPuts := []string{"edited.md@4=v2", "outputs/new.txt@0=made here", "refused/x.txt@0=the broker says no"}
	if !slices.Equal(puts, wantPuts) {
		t.Errorf("uploads = %q, want %q", puts, wantPuts)
	}
	if !slices.Equal(deletes, []string{"removed.md@5"}) {
		t.Errorf("deletions = %v", deletes)
	}
	state := r.files.load()
	if state["edited.md"] != (syncEntry{Version: 7, Sha: sha("v2")}) || state["outputs/new.txt"].Version != 7 {
		t.Errorf("remembered %v", state)
	}
	if _, has := state["removed.md"]; has {
		t.Error("a deleted file is still tracked")
	}
	if _, has := state["refused/x.txt"]; has {
		t.Error("a refused upload counts as sent")
	}
	again := r.syncUp(t.Context())
	puts2, deletes2 := s.sent()
	if len(puts2) != len(puts)+1 || len(deletes2) != len(deletes) || len(again) != 2 {
		t.Errorf("a second sync with nothing new sent %v and %v: only the refused file is tried again", puts2, deletes2)
	}
}

func TestSyncUpMirrorsAConflictCopyTheBrokerMade(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("plan.md", "v1", 1, false)
	r := syncer(t, s)
	r.syncDown(t.Context())
	write(t, filepath.Join(r.files.dir, "plan.md"), "mine")
	s.mu.Lock()
	s.conflict["plan.md"] = "plan (conflict).md"
	s.mu.Unlock()
	r.syncUp(t.Context())
	if got := read(t, filepath.Join(r.files.dir, "plan (conflict).md")); got != "mine" {
		t.Fatalf("this run's version was not moved to the conflict copy: %q", got)
	}
	state := r.files.load()
	if _, has := state["plan.md"]; has || state["plan (conflict).md"].Sha != sha("mine") {
		t.Fatalf("remembered %v", state)
	}
	if _, deletes := s.sent(); len(deletes) != 0 {
		t.Fatalf("the broker's own version was deleted: %v", deletes)
	}
}

func TestARunWithoutProjectFilesSyncsNothing(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("a.md", "v1", 1, false)
	d := newRunner(t, &broker{http: s}, Config{})
	r := newRun(d, assigned("r1", "script"))
	r.syncDown(t.Context())
	if left := r.syncUp(t.Context()); left != nil {
		t.Fatalf("left = %v", left)
	}
	if ents, _ := os.ReadDir(d.cfg.WorkDir); len(ents) != 0 {
		t.Fatalf("a run with no project files made %v", ents)
	}
}
