package checkpoint

import (
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestStatusesReadsGitsNameStatusList(t *testing.T) {
	t.Parallel()
	got := statuses("M\x00a.go\x00A\x00dir/new file.go\x00D\x00gone.go\x00R087\x00old.go\x00new.go\x00T\x00link\x00")
	want := []struct{ path, old, status string }{
		{"a.go", "", "modified"},
		{"dir/new file.go", "", "added"},
		{"gone.go", "", "removed"},
		{"new.go", "old.go", "renamed"},
		{"link", "", "modified"},
	}
	if len(got) != len(want) {
		t.Fatalf("%d files, want %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Path != w.path || got[i].OldPath != w.old || got[i].Status != w.status {
			t.Errorf("file %d = %s (from %q) %s, want %s (from %q) %s", i, got[i].Path, got[i].OldPath, got[i].Status, w.path, w.old, w.status)
		}
	}
}

func TestStatusesStopsAtAListCutShort(t *testing.T) {
	t.Parallel()
	cases := map[string]int{
		"":                           0,
		"M":                          0,
		"M\x00a.go\x00A":             1,
		"M\x00a.go\x00R100\x00old":   1,
		"R100\x00old.go":             0,
		"M\x00a.go\x00D\x00b.go\x00": 2,
	}
	for in, want := range cases {
		if got := statuses(in); len(got) != want {
			t.Errorf("statuses(%q) gave %d files, want %d", in, len(got), want)
		}
	}
}

func TestCountsFillsLinesInOrderAndMarksBinaryFiles(t *testing.T) {
	t.Parallel()
	files := []*pb.ChangedFile{{Path: "a.go"}, {Path: "new.go"}, {Path: "logo.png"}, {Path: "z.go"}}
	counts("3\t1\ta.go\x0010\t2\t\x00old.go\x00new.go\x00-\t-\tlogo.png\x007\t0\tz.go\x00", files)
	want := []struct {
		add, del int32
		binary   bool
	}{{3, 1, false}, {10, 2, false}, {0, 0, true}, {7, 0, false}}
	for i, w := range want {
		if files[i].Additions != w.add || files[i].Deletions != w.del || files[i].Binary != w.binary {
			t.Errorf("%s: +%d -%d binary=%v, want +%d -%d binary=%v", files[i].Path, files[i].Additions, files[i].Deletions, files[i].Binary, w.add, w.del, w.binary)
		}
	}
}

func TestCountsLeavesFilesAloneWhenTheListIsShortOrBroken(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "3\t1", "garbage", "3\t1\ta.go", "x\ty\ta.go\x00\x00\x00"} {
		files := []*pb.ChangedFile{{Path: "a.go"}, {Path: "b.go"}}
		counts(in, files)
		if files[1].Additions != 0 || files[1].Deletions != 0 || files[1].Binary {
			t.Errorf("counts(%q) filled a file it has no line for: %v", in, files[1])
		}
	}
}

const twoPatches = "diff --git a/a.go b/a.go\nindex 1..2 100644\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-old\n+new\n" +
	"diff --git a/b.go b/b.go\nnew file mode 100644\n--- /dev/null\n+++ b/b.go\n@@ -0,0 +1,2 @@\n+one\n+two\n"

func TestPatchesGivesEachFileItsHunksWithoutTheFileHeader(t *testing.T) {
	t.Parallel()
	files := []*pb.ChangedFile{{Path: "a.go"}, {Path: "b.go"}}
	patches(twoPatches, files)
	if files[0].Patch != "@@ -1 +1 @@\n-old\n+new" {
		t.Errorf("a.go patch %q", files[0].Patch)
	}
	if files[1].Patch != "@@ -0,0 +1,2 @@\n+one\n+two" {
		t.Errorf("b.go patch %q", files[1].Patch)
	}
	if files[0].Truncated || files[1].Truncated {
		t.Error("a small patch is marked truncated")
	}
}

func TestPatchesSkipsBinaryFilesAndFilesWithoutHunks(t *testing.T) {
	t.Parallel()
	all := "diff --git a/logo.png b/logo.png\nBinary files a/logo.png and b/logo.png differ\n" +
		"diff --git a/run.sh b/run.sh\nold mode 100644\nnew mode 100755\n" + twoPatches
	files := []*pb.ChangedFile{{Path: "logo.png", Binary: true}, {Path: "run.sh"}, {Path: "a.go"}, {Path: "b.go"}}
	patches(all, files)
	if files[0].Patch != "" || files[1].Patch != "" {
		t.Errorf("patches for files without hunks: %q %q", files[0].Patch, files[1].Patch)
	}
	if !strings.HasPrefix(files[2].Patch, "@@ -1 +1 @@") || !strings.HasPrefix(files[3].Patch, "@@ -0,0 +1,2 @@") {
		t.Errorf("the files after them got the wrong patches: %q %q", files[2].Patch, files[3].Patch)
	}
}

func TestPatchesStopsWhenThePatchIsNotGits(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "garbage", "\ndiff --git a/a b/a\n@@ -1 +1 @@\n+x", "diff --git"} {
		files := []*pb.ChangedFile{{Path: "a.go"}, {Path: "b.go"}}
		patches(in, files)
		if files[0].Patch != "" || files[1].Patch != "" {
			t.Errorf("patches(%q) made up a patch: %q %q", in, files[0].Patch, files[1].Patch)
		}
	}
}

func TestPatchesCutsAnOversizedPatchAtALineAndSaysSo(t *testing.T) {
	t.Parallel()
	line := "+" + strings.Repeat("x", 99) + "\n"
	big := "diff --git a/big.txt b/big.txt\n--- a/big.txt\n+++ b/big.txt\n@@ -0,0 +1,5000 @@\n" + strings.Repeat(line, 5000)
	files := []*pb.ChangedFile{{Path: "big.txt"}, {Path: "a.go"}, {Path: "b.go"}}
	patches(big+twoPatches, files)
	f := files[0]
	if !f.Truncated {
		t.Fatal("a patch over the limit is not marked truncated")
	}
	if len(f.Patch) > maxPatch || len(f.Patch) < maxPatch-len(line) {
		t.Fatalf("the cut patch is %d bytes, want just under %d", len(f.Patch), maxPatch)
	}
	if !strings.HasSuffix(f.Patch, strings.Repeat("x", 99)) {
		t.Fatal("the patch is cut in the middle of a line")
	}
	if files[1].Patch == "" || files[1].Truncated {
		t.Fatal("the file after an oversized one lost its patch")
	}
}

func TestPatchesOfAllFilesTogetherStayUnderTheTotalLimit(t *testing.T) {
	t.Parallel()
	one := "@@ -0,0 +1,3000 @@\n" + strings.Repeat("+"+strings.Repeat("y", 99)+"\n", 3000)
	var all strings.Builder
	var files []*pb.ChangedFile
	for range 40 {
		all.WriteString("diff --git a/f b/f\n--- a/f\n+++ b/f\n" + one)
		files = append(files, &pb.ChangedFile{Path: "f"})
	}
	patches(all.String(), files)
	total, cut := 0, 0
	for _, f := range files {
		total += len(f.Patch)
		if f.Truncated {
			cut++
		}
	}
	if total > maxPatches {
		t.Fatalf("patches total %d bytes, over the limit of %d", total, maxPatches)
	}
	if cut == 0 || files[0].Truncated {
		t.Fatalf("%d files cut; the first fits and the last ones do not", cut)
	}
}
