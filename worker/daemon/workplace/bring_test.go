package workplace

import (
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"example.com/app/worker/daemon/link/linktest"
)

// together waits until so many have come to it, and then for the next ones.
func together(t *testing.T, n int) (wait func()) {
	var mu sync.Mutex
	in, all := 0, make(chan struct{})
	return func() {
		mu.Lock()
		now := all
		if in++; in == n {
			close(all)
			in, all = 0, make(chan struct{})
		}
		mu.Unlock()
		select {
		case <-now:
		case <-time.After(30 * time.Second):
			t.Error("the others did not come")
		}
	}
}

// watched is a store that says what is asked for: "" is the list.
func watched(s *store, ask func(rel string)) *linktest.Broker {
	return &linktest.Broker{HTTP: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			ask(r.URL.Query().Get("path"))
		}
		s.ServeHTTP(w, r)
	})}
}

// inProject is the place of a run on a thread of one project, with its copy of that project's files.
func inProject(places *Places, thread string) *Place {
	a := assigned("r1", "codex")
	a.Thread.Id, a.Thread.Project = thread, "prj_1"
	p := places.Open(a, Stream{})
	p.files = p.projectFiles()
	return p
}

func TestTheProjectsFilesComeAtTheSameTime(t *testing.T) {
	t.Parallel()
	s, wait := newStore(), together(t, atOnce)
	want := map[string]string{}
	for n := range 2 * atOnce {
		rel := fmt.Sprintf("notes/%d.md", n)
		want[rel] = "note " + rel
		s.put(rel, want[rel], 1, false)
	}
	p := inProject(newPlaces(t, watched(s, func(rel string) {
		if rel != "" {
			wait()
		}
	}), Config{}), "th_1")
	p.SyncDown(t.Context(), time.Now())
	if have := contents(t, p.files.dir); !maps.Equal(have, want) {
		t.Fatalf("the agent has %d files of %d", len(have), len(want))
	}
}

// A file that has the same path and the same content in the copy of another agent here is not asked for.
func TestAFileThatAnotherAgentHereHasIsTakenFromIt(t *testing.T) {
	t.Parallel()
	s := newStore()
	for _, rel := range []string{"same.md", "changed.md", "deleted.md", "notes/newer.md", "README.md"} {
		s.put(rel, "v1 of "+rel, 1, rel == "README.md")
	}
	var mu sync.Mutex
	var asked []string
	places := newPlaces(t, watched(s, func(rel string) {
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, rel)
	}), Config{})
	first := inProject(places, "th_1")
	first.SyncDown(t.Context(), time.Now())
	write(t, filepath.Join(first.files.dir, "changed.md"), "v2 of changed.md")
	if err := os.Remove(filepath.Join(first.files.dir, "deleted.md")); err != nil {
		t.Fatal(err)
	}
	s.put("notes/newer.md", "v2 of notes/newer.md", 2, false)
	asked = nil
	second := inProject(places, "th_2")
	second.SyncDown(t.Context(), time.Now())
	if slices.Sort(asked); !slices.Equal(asked, []string{"", "changed.md", "deleted.md", "notes/newer.md"}) {
		t.Fatalf("asked for %q", asked)
	}
	if have := contents(t, second.files.dir); !maps.Equal(have, s.bodies) {
		t.Fatalf("the agent has %q", have)
	}
}

func TestWhatWasJustAskedForIsNotAskedForAgain(t *testing.T) {
	t.Parallel()
	s, asked := newStore(), 0
	p := inProject(newPlaces(t, watched(s, func(string) { asked++ }), Config{}), "th_1")
	began := time.Now().Add(-time.Second)
	for _, c := range []struct {
		name  string
		since time.Time
		do    func()
		want  int
	}{
		{"the first time, the broker refuses", began, func() { s.listCode = http.StatusForbidden }, 1},
		{"it does not any more", began, func() { s.listCode = http.StatusOK }, 1},
		{"again", began, func() {}, 0},
		{"for whoever does not care", time.Time{}, func() {}, 0},
		{"something was said since", time.Now().Add(time.Hour), func() {}, 1},
		{"it is a while ago", began.Add(-time.Hour), func() { p.files.asked = time.Now().Add(-2 * recent) }, 1},
	} {
		asked = 0
		c.do()
		if p.SyncDown(t.Context(), c.since); asked != c.want {
			t.Errorf("%s: asked %d times, want %d", c.name, asked, c.want)
		}
	}
}

// A file that changes between the list and itself comes as it is by then, and one that changed while the list was made is
// asked for by whoever was told of it.
func TestAFileThatChangesWhileItComesIsTheNewOne(t *testing.T) {
	t.Parallel()
	s, news, during := newStore(), 1, time.Time{}
	s.put("a.md", "v1", 1, false)
	p := inProject(newPlaces(t, watched(s, func(rel string) {
		switch {
		case rel == "":
			time.Sleep(time.Millisecond)
			during = time.Now()
		case news < 2:
			news++
			s.put("a.md", "v2", 2, false)
		}
	}), Config{}), "th_1")
	p.SyncDown(t.Context(), time.Now())
	if have := contents(t, p.files.dir); have["a.md"] != "v2" {
		t.Errorf("the agent has %q", have)
	}
	s.put("a.md", "v3", 3, false)
	p.SyncDown(t.Context(), during)
	if have := contents(t, p.files.dir); have["a.md"] != "v3" {
		t.Errorf("then it has %q", have)
	}
}

func TestEachVersionOfTheAgentsIsKept(t *testing.T) {
	t.Parallel()
	s, want := newStore(), map[string]string{"a.md": "theirs 2", "a (conflict, this computer).md": "mine 1", "a (conflict, this computer 2).md": "mine 2"}
	s.put("a.md", "v1", 1, false)
	p := syncer(t, s)
	p.SyncDown(t.Context(), time.Now())
	for n := range 2 {
		write(t, filepath.Join(p.files.dir, "a.md"), fmt.Sprintf("mine %d", n+1))
		s.put("a.md", fmt.Sprintf("theirs %d", n+1), int32(n)+2, false)
		p.SyncDown(t.Context(), time.Now())
	}
	if have := contents(t, p.files.dir); !maps.Equal(have, want) {
		t.Errorf("the agent has %q", have)
	}
}

// A deletion that did not get through is proposed at the end of the next turn.
func TestADeletionIsSaidUntilItIsHeard(t *testing.T) {
	t.Parallel()
	s, said := newStore(), 0
	s.put("a.md", "v1", 1, false)
	a := assigned("r1", "codex")
	a.Thread.Project = "prj_1"
	p := newPlaces(t, &linktest.Broker{HTTP: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			if said++; said == 1 {
				http.Error(w, "not now", http.StatusBadGateway)
				return
			}
		}
		s.ServeHTTP(w, r)
	})}, Config{}).Open(a, Stream{})
	p.files = p.projectFiles()
	p.SyncDown(t.Context(), time.Now())
	if err := os.Remove(filepath.Join(p.files.dir, "a.md")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		p.SyncUp(t.Context())
	}
	if _, deletes := s.sent(); !slices.Equal(deletes, []string{"a.md@1"}) {
		t.Errorf("heard %q", deletes)
	}
}

// Bug: a file of the project whose name ends in .part was proposed for deletion at the end of the turn that it came with,
// and what the agent changed in it stayed here.
func TestAFileOfTheProjectCanBeNamedAsAPartOfOne(t *testing.T) {
	t.Parallel()
	s := newStore()
	s.put("video.part", "v1", 1, false)
	p := syncer(t, s)
	p.SyncDown(t.Context(), time.Now())
	write(t, filepath.Join(p.files.dir, "download.part"), "half of something")
	p.SyncUp(t.Context())
	if puts, deletes := s.sent(); len(puts)+len(deletes) > 0 {
		t.Fatalf("sent %q, deleted %q", puts, deletes)
	}
	write(t, filepath.Join(p.files.dir, "video.part"), "v2")
	p.SyncUp(t.Context())
	if puts, deletes := s.sent(); !slices.Equal(puts, []string{"video.part@1=v2"}) || len(deletes) > 0 {
		t.Fatalf("sent %q, deleted %q", puts, deletes)
	}
}
