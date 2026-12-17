package runenv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestARunsFileReadsBackAndOnlyItsUserMayReadIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.env")
	want := map[string]string{"DEPLOY_TOKEN": "tok-1", "QUOTED": "it's 'here'", "LINES": "a\nb\n", "EMPTY": ""}
	if err := WriteFile(path, want); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0o400 {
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
	// Written again, whole, over a file nobody may write.
	if err := WriteFile(path, map[string]string{"ONE": "1"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ReadFile(path); len(got) != 1 || got["ONE"] != "1" {
		t.Fatalf("rewritten: %v", got)
	}
	if err := WriteFile(path, map[string]string{"NOT A NAME": "x"}); err == nil {
		t.Fatal("a name that is not a variable was written")
	}
	_ = os.Remove(path)
	if got, err := ReadFile(path); err != nil || len(got) != 0 {
		t.Fatalf("a deleted file holds %v, %v", got, err)
	}
}
