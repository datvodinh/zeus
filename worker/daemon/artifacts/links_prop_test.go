package artifacts

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/artifact"
)

// Bug: an artifact was written through links that an agent had put in its working folder.
// Property: whatever folder it is taken into, and wherever links on the way there lead, nothing outside of the working
// folder changes; what is taken is exactly the version, or it is an error.
func TestAnArtifactIsWrittenOnlyInTheWorkingFolder(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		out, dir := t.TempDir(), t.TempDir()
		theirs := filepath.Join(out, "drafts", "q4", "index.md")
		if err := errors.Join(os.MkdirAll(filepath.Dir(theirs), 0o700), os.WriteFile(theirs, []byte("theirs"), 0o600)); err != nil {
			rt.Fatal(err)
		}
		folder := rapid.SampledFrom([]string{"drafts", "drafts/q4", "drafts/q4/v2"}).Draw(rt, "folder")
		linked := rapid.SampledFrom([]string{"", "drafts", "drafts/q4", "drafts/q4/index.md"}).Draw(rt, "link")
		if linked != "" {
			to := filepath.Join(out, linked)
			if rapid.Bool().Draw(rt, "relative") {
				to, _ = filepath.Rel(filepath.Dir(filepath.Join(dir, linked)), to)
			}
			if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(dir, linked)), 0o700), os.Symlink(to, filepath.Join(dir, linked))); err != nil {
				rt.Fatal(err)
			}
		}
		err := Write(dir, folder, []artifact.File{{Path: "index.md", Data: []byte("mine")}})
		if b, _ := os.ReadFile(theirs); string(b) != "theirs" {
			rt.Fatalf("into %s, with a link at %q: the file outside is now %q", folder, linked, b)
		}
		var files int
		_ = filepath.WalkDir(out, func(_ string, d fs.DirEntry, _ error) error {
			if !d.IsDir() {
				files++
			}
			return nil
		})
		if files != 1 {
			rt.Fatalf("into %s, with a link at %q: %d files outside", folder, linked, files)
		}
		if got, _ := os.ReadFile(filepath.Join(dir, folder, "index.md")); err == nil && string(got) != "mine" {
			rt.Fatalf("into %s, with a link at %q: %q, and no error", folder, linked, got)
		}
	})
}
