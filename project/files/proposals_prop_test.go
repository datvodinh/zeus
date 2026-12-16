//go:build integration

package files

import (
	"context"
	"maps"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
)

type held struct {
	version int32
	sha     string
}

// files is each live path of the project and what it holds; Recently Deleted is left out.
func (w *world) files(project string) map[string]held {
	fs, err := w.q.ListFiles(context.Background(), project)
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[string]held{}
	for _, f := range fs {
		if !strings.HasPrefix(f.Path, trashDir) {
			out[f.Path] = held{f.Version, f.Sha256}
		}
	}
	return out
}

// Bug (single-writer H5): a run's turn-end sync wrote its copy over the project's files, replacing others' work unseen.
// Property: whatever order people write and delete and threads' offers are decided, an offer changes nothing, and an
// accepted one changes only its own file, and only while that file has the content the offer was made from.
func TestAProposalLandsOnlyOnWhatItWasMadeFromProp(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	threads := map[string][]*runner{
		"p1": {w.runnerIn("p1", "thr_a"), w.runnerIn("p1", "thr_b")},
		"pg": {w.runnerIn("pg", "thr_c"), w.runnerIn("pg", "thr_d")},
	}
	rapid.Check(t, func(rt *rapid.T) {
		w.exec(`DELETE FROM file_proposals`)
		w.exec(`DELETE FROM project_file_versions`)
		w.exec(`DELETE FROM project_files`)
		w.git = newFakeGit()
		w.s.git, w.s.cache = w.git, gitCache{}
		project := rapid.SampledFrom([]string{"p1", "pg"}).Draw(rt, "project")
		for range rapid.IntRange(1, 60).Draw(rt, "steps") {
			p := rapid.SampledFrom([]string{"a.md", "a.md", "a.md", "b.md"}).Draw(rt, "path")
			body := rapid.SampledFrom([]string{"x\n", "y\n", "z\n"}).Draw(rt, "body")
			before := w.files(project)
			switch op := rapid.SampledFrom([]string{"write", "delete", "propose", "propose delete", "accept", "reject"}).Draw(rt, "op"); op {
			case "write":
				if _, _, err := w.s.putFile(ctx, project, p, -1, strings.NewReader(body), "human", "", "you"); err != nil {
					rt.Fatal(err)
				}
			case "delete":
				_ = w.s.trashFile(ctx, project, p, -1)
			case "propose", "propose delete":
				r := rapid.SampledFrom(threads[project]).Draw(rt, "thread")
				f, _ := r.lists(p)
				if _, err := w.s.propose(ctx, r.run, r.th, p, f.Version, strings.NewReader(body), op == "propose delete"); err != nil {
					rt.Fatal(err)
				}
				if after := w.files(project); !maps.Equal(before, after) {
					rt.Fatalf("an offer changed the files: %v -> %v", before, after)
				}
			case "accept", "reject":
				open, _ := w.q.FileProposals(ctx, project)
				if len(open) == 0 {
					continue
				}
				fp := rapid.SampledFrom(open).Draw(rt, "proposal")
				if _, err := w.s.Tool(ctx, project, "files_review", map[string]any{"action": op, "ids": fp.ID}); err != nil {
					rt.Fatal(err)
				}
				after := w.files(project)
				for q := range keys(before, after) {
					if q == fp.Path && op == "accept" {
						continue
					}
					if before[q] != after[q] {
						rt.Fatalf("%s %s changed %s: %v -> %v", op, fp.Path, q, before[q], after[q])
					}
				}
				b, had := before[fp.Path]
				if a, has := after[fp.Path]; a != b || had != has {
					if !onItsBase(fp, store.ProjectFile{Version: b.version, Sha256: b.sha}, had) {
						rt.Fatalf("accepted %+v over %v, which it was not made from", fp, b)
					}
					if fp.Deleted == has || (has && a.sha != fp.Sha256) {
						rt.Fatalf("accepted %+v, the file is %v (%v)", fp, a, has)
					}
				}
			}
		}
	})
}

func keys(ms ...map[string]held) map[string]bool {
	out := map[string]bool{}
	for _, m := range ms {
		for k := range m {
			out[k] = true
		}
	}
	return out
}
