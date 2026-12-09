//go:build darwin || linux

package hardware

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// tool puts a shell script named name first on the PATH.
func tool(t *testing.T, name, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRunIsACommandsTrimmedOutputOrEmptyWhenItFails(t *testing.T) {
	tool(t, "hw-test-ok", `printf '  two words \n\n'`)
	tool(t, "hw-test-fails", `echo partial; exit 3`)
	tool(t, "hw-test-args", `echo "$2-$1"`)
	if got := run("hw-test-ok"); got != "two words" {
		t.Errorf("run = %q, want the output trimmed", got)
	}
	if got := run("hw-test-fails"); got != "" {
		t.Errorf("a command that failed gave %q", got)
	}
	if got := run("hw-test-args", "a", "b"); got != "b-a" {
		t.Errorf("run with arguments = %q", got)
	}
	if got := run("hw-test-not-installed"); got != "" {
		t.Errorf("a command that is not installed gave %q", got)
	}
}

func TestLoadShareIsTheLoadAverageOverTheCores(t *testing.T) {
	t.Parallel()
	n := float64(runtime.NumCPU())
	for _, c := range []struct {
		in   string
		want float64
	}{{"0", 0}, {"0.00", 0}, {"1.50", 1.5 / n}, {"64", 64 / n}, {"", -1}, {"n/a", -1}, {"1,5", -1}, {"1.5 2.0", -1}} {
		if got := loadShare(c.in); got != c.want {
			t.Errorf("loadShare(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDiskOfAFolderThatIsNotThereIsZero(t *testing.T) {
	t.Parallel()
	if total, free := disk(filepath.Join(t.TempDir(), "missing")); total != 0 || free != 0 {
		t.Fatalf("disk of a missing folder = %d, %d", total, free)
	}
	total, free := disk(t.TempDir())
	if total <= 0 || free < 0 || free > total {
		t.Fatalf("disk of the temp folder = %d total, %d free", total, free)
	}
}
