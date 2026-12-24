package workplace

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

func TestDiffReportsWhatAThreadsWorktreeChanges(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t)
	b := &linktest.Broker{}
	d := newPlaces(t, b, Config{Repos: fixed(map[string]string{"web": repo})})
	a := assigned("r1", "codex")
	a.Thread.Needs = &pb.Needs{Repo: "web"}
	dir, err := d.Open(a, Stream{}).workdir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "new.go"), "package x\n")
	write(t, filepath.Join(dir, ".env"), "TOKEN=1\n")
	write(t, filepath.Join(d.cfg.WorkDir, "plain", "a.txt"), "not git")
	report := func(id, thread string) *pb.DiffReport {
		d.Diff(t.Context(), &pb.DiffGet{Id: id, Thread: thread})
		return b.Await(t, "the diff report "+id, func(r *pb.Request) bool { return r.GetDiffReport().GetId() == id }).GetDiffReport()
	}
	rep := report("d1", "th_r1")
	if !rep.GetFound() || rep.GetError() != "" {
		t.Fatalf("report = %v", rep)
	}
	var paths []string
	for _, f := range rep.GetChanges().GetFiles() {
		paths = append(paths, f.GetPath()+":"+f.GetStatus())
	}
	if !slices.Contains(paths, "new.go:added") {
		t.Errorf("changes = %v, want new.go added", paths)
	}
	for _, f := range rep.GetChanges().GetFiles() {
		if strings.Contains(f.String(), "TOKEN=1") {
			t.Errorf("the report holds the contents of a file named as a secret: %v", f)
		}
	}
	for id, thread := range map[string]string{"d2": "th_unknown", "d3": "plain", "d4": "../th_r1", "d5": filepath.Join(d.cfg.WorkDir, "th_r1"), "d6": ""} {
		if rep := report(id, thread); rep.GetFound() || rep.GetChanges() != nil {
			t.Errorf("thread %q: report = %v, want not found", thread, rep)
		}
	}
}
