//go:build integration

package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/seam"
)

// single-writer: .zeus/ changes only through the project's writer, so a pull request that touches it, a rename out
// of it included, is never the coordinator's to merge.
func TestCoordinatorMergeRefusesAPullRequestThatChangesProjectState(t *testing.T) {
	for name, files := range map[string][]seam.File{
		"edit":   {{Path: "README.md"}, {Path: ".zeus/memory/decisions.md", Status: "modified"}},
		"rename": {{Path: "notes/decisions.md", OldPath: ".zeus/memory/decisions.md", Status: "renamed"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			p := open(7, "abc")
			p.Base.Ref = stategit.IntegrationBranch
			w.pull("acme/app", p)
			r := w.gh.repo("acme/app")
			r.files = map[int][]seam.File{7: files}
			got := answer(t, w.s.CoordinatorMerge(context.Background(), "p1", `{"number":7}`))
			if got["ok"] != false || len(r.merged) != 0 {
				t.Fatalf("answer %v, merged %v", got, r.merged)
			}
			if fmt.Sprint(got["state_files"]) != "[.zeus/memory/decisions.md]" || !strings.Contains(got["error"].(string), "memory_propose") {
				t.Errorf("answer %v", got)
			}
			if !slices.Contains(w.h.actions(), "pr.merge_refused") {
				t.Errorf("audited %v", w.h.actions())
			}
		})
	}
}

func TestCoordinatorMergeOfAPullRequestThatLeavesProjectStateAloneMerges(t *testing.T) {
	w := newWorld(t)
	p := open(7, "abc")
	p.Base.Ref = stategit.IntegrationBranch
	w.pull("acme/app", p)
	r := w.gh.repo("acme/app")
	r.files = map[int][]seam.File{7: {{Path: "README.md"}, {Path: "docs/.zeus-notes.md"}}}
	if got := answer(t, w.s.CoordinatorMerge(context.Background(), "p1", `{"number":7}`)); got["ok"] != true || !slices.Equal(r.merged, []string{"abc"}) {
		t.Fatalf("answer %v, merged %v", got, r.merged)
	}
}

// pull_request_files is how the coordinator reads what it merges: every file, its patch cut short, the state it
// would touch named.
func TestPullRequestFilesShowsWhatAPullRequestChanges(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.pull("acme/app", open(7, "abc"))
	long := strings.Repeat("+a line\n", 1000)
	files := []seam.File{
		{Path: "main.go", Status: "modified", Additions: 2, Deletions: 1, Patch: "@@ -1 +1,2 @@\n-a\n+b\n+c\n"},
		{Path: ".zeus/policy.yaml", Status: "added", Additions: 1000, Patch: long},
	}
	for i := range 20 {
		files = append(files, seam.File{Path: fmt.Sprintf("gen/%02d.txt", i), Status: "added", Patch: long})
	}
	w.gh.repo("acme/app").files = map[int][]seam.File{7: files}
	out, err := w.s.CoordinatorFiles(ctx, "p1", `{"number":7}`)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Files []struct {
			Path   string `json:"path"`
			Status string `json:"status"`
			Patch  string `json:"patch"`
			Cut    bool   `json:"patch_cut"`
			State  bool   `json:"project_state"`
		} `json:"files"`
		NextPage int    `json:"next_page"`
		Note     string `json:"note"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != len(files) || got.NextPage != 0 {
		t.Fatalf("%d files, next page %d", len(got.Files), got.NextPage)
	}
	if f := got.Files[0]; f.Path != "main.go" || f.Status != "modified" || f.Patch != files[0].Patch || f.Cut || f.State {
		t.Errorf("first file %+v", f)
	}
	if f := got.Files[1]; !f.State || !f.Cut || len(f.Patch) != coordinatorPatch {
		t.Errorf("the policy file: state %v, cut %v, patch %d bytes", f.State, f.Cut, len(f.Patch))
	}
	total := 0
	for _, f := range got.Files {
		total += len(f.Patch)
	}
	if last := got.Files[len(got.Files)-1]; total > coordinatorPatches || last.Patch != "" || !last.Cut {
		t.Errorf("patches %d bytes in all, last %+v", total, last)
	}
	if !strings.Contains(got.Note, "propose") {
		t.Errorf("note %q", got.Note)
	}
	if _, err := w.s.CoordinatorFiles(ctx, "p1", `{"number":8,"repo":"someone/else"}`); err == nil {
		t.Error("a pull request of another repository was read")
	}
}
