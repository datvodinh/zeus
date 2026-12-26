package runenv

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestARunsFileReadsBackAndOnlyItsUserMayReadIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.env")
	want := map[string]string{"DEPLOY_TOKEN": "tok-1", "QUOTED": "it's 'here'", "LINES": "a\nb\n", "EMPTY": ""}
	if err := WriteFile(path, want); err != nil {
		t.Fatal(err)
	}
	mode := os.FileMode(0o400)
	if runtime.GOOS == "windows" {
		mode = 0o444 // it knows only whether a file may be written to
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != mode {
		t.Fatalf("mode %v, %v", st.Mode().Perm(), err)
	}
	got, err := ReadFile(path)
	if err != nil || len(got) != len(want) {
		t.Fatalf("read %v, %v", got, err)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s = %q, want %q", k, got[k], v)
		}
	}
	// Written again, whole, over a file that nobody may write to and that a command reads right now.
	read := func() {
		reads, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		time.AfterFunc(50*time.Millisecond, func() { _ = reads.Close() })
	}
	read()
	if err := WriteFile(path, map[string]string{"ONE": "1"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ReadFile(path); len(got) != 1 || got["ONE"] != "1" {
		t.Fatalf("rewritten: %v", got)
	}
	if err := WriteFile(path, map[string]string{"NOT A NAME": "x"}); err == nil {
		t.Fatal("a name that is not a variable was written")
	}
	read()
	RemoveFile(path)
	if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 0 {
		t.Fatalf("there is still %v", left)
	}
	if got, err := ReadFile(path); err != nil || len(got) != 0 {
		t.Fatalf("a file that is gone holds %v, %v", got, err)
	}
}
