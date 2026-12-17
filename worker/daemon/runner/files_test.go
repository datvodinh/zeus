package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "<" + filepath.Base(path) + " is missing>"
	}
	return string(b)
}

func TestFileShaIsTheFilesSha256OrEmptyWhenItCannotBeRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "hello")
	write(t, filepath.Join(dir, "empty"), "")
	if got := fileSha(filepath.Join(dir, "a.txt")); got != sha("hello") {
		t.Errorf("fileSha = %q", got)
	}
	if got := fileSha(filepath.Join(dir, "empty")); got != sha("") {
		t.Errorf("fileSha of an empty file = %q", got)
	}
	if got := fileSha(filepath.Join(dir, "missing")); got != "" {
		t.Errorf("fileSha of a missing file = %q", got)
	}
	if got := fileSha(dir); got != "" {
		t.Errorf("fileSha of a folder = %q", got)
	}
}

func TestProjectFilesAreForAgentsInAProject(t *testing.T) {
	t.Parallel()
	work := filepath.Join(string(filepath.Separator), "work")
	d := &Runner{runs: map[string]*run{}, cfg: Config{WorkDir: work}}
	a := assigned("r1", "codex")
	if newRun(d, a).projectFiles() != nil {
		t.Error("a thread with no project has project files")
	}
	a.Thread.Project = "prj_1"
	p := newRun(d, a).projectFiles()
	if p == nil || p.dir != filepath.Join(work, "projects", "prj_1", "th_r1") || p.state != filepath.Join(work, "projects", "prj_1", "th_r1.sync.json") {
		t.Errorf("project files = %+v", p)
	}
	s := assigned("r2", "script")
	s.Thread.Project = "prj_1"
	if newRun(d, s).projectFiles() != nil {
		t.Error("a script has project files")
	}
}

func TestMachineClaudeDirIsTheVariableOrDotClaudeAtHome(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "/custom/claude")
	if got := machineClaudeDir(); got != "/custom/claude" {
		t.Fatalf("machineClaudeDir = %q", got)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	}
	if got := machineClaudeDir(); got != filepath.Join(home, ".claude") {
		t.Fatalf("machineClaudeDir = %q", got)
	}
}
