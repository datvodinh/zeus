package checkpoint

import (
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

// touching is an archive that has something happen in the folder each time some of it is written.
type touching struct {
	io.Writer
	next []func()
}

func (w *touching) Write(b []byte) (int, error) {
	if len(w.next) > 0 {
		w.next[0]()
		w.next = w.next[1:]
	}
	return w.Writer.Write(b)
}

// Bug: a file that grew while the folder was saved, as a log does, or one that was gone by then, left all work unsaved.
// Property: whatever is added to files, made and removed meanwhile, the folder is saved, with each file as it was at some
// time since then.
func TestAFolderIsSavedWhileItChanges(t *testing.T) {
	t.Parallel()
	noise := make([]byte, 300_000)
	src := rand.New(rand.NewPCG(1, 2))
	for i := range noise {
		noise[i] = byte(src.Uint32())
	}
	root, n := t.TempDir(), 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		dir, out := filepath.Join(root, strconv.Itoa(n), "in"), filepath.Join(root, strconv.Itoa(n), "out")
		name := rapid.SampledFrom([]string{"a", "b", "sub/c", "sub/d", "sub/deep/e"})
		had, gone := map[string]int{}, map[string]bool{}
		for f := range rapid.MapOfN(name, rapid.Just(true), 1, 5).Draw(rt, "files") {
			had[f] = rapid.IntRange(0, len(noise)/2).Draw(rt, "size")
			write(t, dir, f, string(noise[:had[f]]))
		}
		var steps []func()
		for range rapid.IntRange(0, 12).Draw(rt, "steps") {
			f, more := name.Draw(rt, "file"), rapid.IntRange(1, 10_000).Draw(rt, "more")
			p := filepath.Join(dir, filepath.FromSlash(f))
			steps = append(steps, rapid.SampledFrom([]func(){
				func() {},
				func() { gone[f] = true; _ = os.Remove(p) },
				func() { gone["sub"] = true; _ = os.RemoveAll(filepath.Join(dir, "sub")) },
				func() {
					if at, err := os.ReadFile(p); err == nil {
						_ = os.WriteFile(p, noise[:len(at)+more], 0o600)
					}
				},
			}).Draw(rt, "what"))
		}
		var buf bytes.Buffer
		if _, err := Save(dir, "t1", "", 7, Scanner{}, &touching{&buf, steps}); err != nil {
			rt.Fatalf("it is not saved: %v", err)
		}
		if _, err := Restore(bytes.NewReader(buf.Bytes()), out, "", "t1", "ck_1"); err != nil {
			rt.Fatal(err)
		}
		for f, size := range had {
			got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(f)))
			if err != nil && (gone[f] || gone["sub"] && f[:min(4, len(f))] == "sub/") {
				continue
			}
			if err != nil || len(got) < size || !bytes.Equal(got, noise[:len(got)]) {
				rt.Errorf("%s had %d bytes, and is saved with %d (%v)", f, size, len(got), err)
			}
		}
	})
}

// The same of folders that come and go while it looks for files.
func TestAFolderIsSavedWhileFoldersInItComeAndGo(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("there nothing reads a folder that another program removes at that moment, and the next save has the work")
	}
	dir := t.TempDir()
	write(t, dir, "a", "work")
	over, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-over:
				return
			default:
				_ = os.MkdirAll(filepath.Join(dir, "tmp", "deep"), 0o700)
				_ = os.RemoveAll(filepath.Join(dir, "tmp"))
			}
		}
	}()
	for range 300 {
		if _, err := Save(dir, "t1", "", 7, Scanner{}, io.Discard); err != nil {
			t.Errorf("it is not saved: %v", err)
			break
		}
	}
	close(over)
	<-done
}
