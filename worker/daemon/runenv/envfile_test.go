package runenv

import (
	"errors"
	"os"
	"os/exec"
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

func TestEveryValueIsRedactedByItsName(t *testing.T) {
	r := NewRedactor(map[string]string{"TOKEN": "tok-abcdef", "LONG": "tok-abcdef-and-more", "SHORT": "ab"})
	got := r.String("x tok-abcdef-and-more y tok-abcdef ab")
	if want := "x [redacted LONG] y [redacted TOKEN] ab"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAWrappedCommandKeepsItsStatusAndLosesItsValues(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "run's.env")
	if err := WriteFile(file, map[string]string{"TOKEN": "tok-wrapped-1"}); err != nil {
		t.Fatal(err)
	}
	// A stand-in for the daemon's redact: the redactor in a shell script is not built here.
	self := filepath.Join(dir, "self")
	if err := os.WriteFile(self, []byte("#!/bin/sh\nsed 's/tok-wrapped-1/[redacted TOKEN]/g'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := Wrap("set -a; . "+quote(file)+"; set +a\necho \"$TOKEN\" >&2 # a comment\nexit 3", self, file)
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Fatalf("exit %v", err)
	}
	if string(out) != "[redacted TOKEN]\n" {
		t.Fatalf("output %q", out)
	}
}
