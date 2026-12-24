package workplace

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
	at := t.TempDir()
	write(t, filepath.Join(at, "a.txt"), "hello")
	write(t, filepath.Join(at, "sub", "empty"), "")
	dir, err := os.OpenRoot(at)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	for rel, want := range map[string]string{"a.txt": sha("hello"), "sub/empty": sha(""), "missing": "", "sub": "", ".": ""} {
		if got := fileSha(dir, rel); got != want {
			t.Errorf("fileSha of %s = %q", rel, got)
		}
	}
}

func TestProjectFilesAreForAgentsInAProject(t *testing.T) {
	t.Parallel()
	work := filepath.Join(string(filepath.Separator), "work")
	d := &Places{cfg: Config{WorkDir: work}}
	a := assigned("r1", "codex")
	if d.Open(a, Stream{}).projectFiles() != nil {
		t.Error("a thread with no project has project files")
	}
	a.Thread.Project = "prj_1"
	p := d.Open(a, Stream{}).projectFiles()
	if p == nil || p.dir != filepath.Join(work, "projects", "prj_1", "th_r1") || p.state != filepath.Join(work, "projects", "prj_1", "th_r1.sync.json") {
		t.Errorf("project files = %+v", p)
	}
	s := assigned("r2", "script")
	s.Thread.Project = "prj_1"
	if d.Open(s, Stream{}).projectFiles() != nil {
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
