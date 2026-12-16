package artifacts

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"example.com/app/shared/common/artifact"
)

// put writes files under dir, making their folders.
func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func paths(files []artifact.File) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.Path)
	}
	slices.Sort(out)
	return out
}

func TestCollectReadsAFolderWithoutItsHiddenFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"artifacts/q4/index.md": "# Q4", "artifacts/q4/img/chart.svg": "<svg/>", "artifacts/q4/.draft.md": "x",
		"artifacts/q4/.git/config": "x", "notes.md": "# Notes",
	})
	folder, files, err := Collect(dir, "artifacts/q4")
	if err != nil || folder != "artifacts/q4" || !slices.Equal(paths(files), []string{"img/chart.svg", "index.md"}) {
		t.Fatalf("folder %q files %v err %v", folder, paths(files), err)
	}
	folder, files, err = Collect(dir, " notes.md ")
	if err != nil || folder != "" || len(files) != 1 || files[0].Path != "notes.md" || string(files[0].Data) != "# Notes" {
		t.Fatalf("one file: folder %q files %v err %v", folder, files, err)
	}
	if _, files, err := Collect(dir, filepath.Join(dir, "artifacts", "q4")); err != nil || len(files) != 2 {
		t.Fatalf("the folder by its absolute path: %v, %v", paths(files), err)
	}
}

func TestCollectRefusesWhatMustNotLeaveTheComputer(t *testing.T) {
	t.Parallel()
	dir, outside := t.TempDir(), t.TempDir()
	put(t, dir, map[string]string{"a/index.md": "# A", "empty/.keep": "", "linked/index.md": "# L"})
	put(t, outside, map[string]string{"secret.md": "# no"})
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(dir, "linked", "out.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "away")); err != nil {
		t.Fatal(err)
	}
	many := map[string]string{}
	for i := range artifact.MaxFiles + 1 {
		many["many/f"+strconv.Itoa(i)+".md"] = "x"
	}
	put(t, dir, many)
	for rel, says := range map[string]string{
		"":                                  "path is a folder",
		"../" + filepath.Base(outside):      "outside your working folder",
		filepath.Join(outside, "secret.md"): "outside your working folder",
		"away":                              "outside your working folder",
		"linked":                            "is a link",
		"missing":                           "nothing at missing",
		"empty":                             "has no files",
		"many":                              "at most 200 files",
	} {
		if _, _, err := Collect(dir, rel); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q: %v, want %q", rel, err, says)
		}
	}
}

func TestWriteMakesTheFolderTheVersionAsItIs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, map[string]string{"artifacts/q4/old.md": "old", "keep.md": "mine"})
	if err := Write(dir, "artifacts/q4", []artifact.File{{Path: "index.md", Data: []byte("# v2")}, {Path: "img/a.svg", Data: []byte("<svg/>")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "artifacts", "q4", "old.md")); !os.IsNotExist(err) {
		t.Fatal("a file the version does not have is still in its folder")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "artifacts", "q4", "img", "a.svg")); string(b) != "<svg/>" {
		t.Fatalf("img/a.svg = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "keep.md")); string(b) != "mine" {
		t.Fatal("a file outside the folder changed")
	}
	for folder, files := range map[string][]artifact.File{
		"..":           {{Path: "a.md", Data: []byte("x")}},
		".":            {{Path: "a.md", Data: []byte("x")}},
		"artifacts/q5": {{Path: "../escape.md", Data: []byte("x")}},
	} {
		if err := Write(dir, folder, files); err == nil {
			t.Errorf("wrote %v into %q", paths(files), folder)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "artifacts", "escape.md")); !os.IsNotExist(err) {
		t.Fatal("a file escaped its folder")
	}
}
