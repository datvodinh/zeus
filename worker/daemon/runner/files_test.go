package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func TestGeneratedFilesAreTheReadmeAndTheMemoryFolder(t *testing.T) {
	t.Parallel()
	for rel, want := range map[string]bool{
		"README.md": true, "memory/facts.md": true, "memory/": true, "docs/README.md": false, "readme.md": false,
		"memory": false, "memory.md": false, "uploads/memory/x": false, "": false,
	} {
		if generatedRel(rel) != want {
			t.Errorf("generatedRel(%q) = %v, want %v", rel, !want, want)
		}
	}
}

func TestInsideDirRefusesPathsThatLeaveTheFolder(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(string(filepath.Separator), "work", "p")
	for p, want := range map[string]bool{
		filepath.Join(dir, "a.txt"):           true,
		filepath.Join(dir, "sub", "a.txt"):    true,
		dir:                                   true,
		filepath.Join(dir, "..", "p", "a"):    true,
		filepath.Join(dir, "..", "q", "a"):    false,
		filepath.Join(dir, ".."):              false,
		filepath.Join(dir, "..", "..", "etc"): false,
		filepath.Join(dir, "..name"):          true,
		filepath.Join(dir+"-other", "a"):      false,
		"relative":                            false,
	} {
		if insideDir(dir, p) != want {
			t.Errorf("insideDir(%q) = %v, want %v", p, !want, want)
		}
	}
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

func TestTheSyncStateSurvivesAFileThatIsNotReadable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := &projFiles{dir: filepath.Join(dir, "th"), state: filepath.Join(dir, "th.sync.json")}
	if got := p.load(); got == nil || len(got) != 0 {
		t.Fatalf("with no state file load = %v", got)
	}
	want := map[string]syncEntry{"a.txt": {Version: 3, Sha: sha("a")}, "docs/b.md": {Version: 1, Sha: sha("b")}}
	p.save(want)
	if got := p.load(); !maps.Equal(got, want) {
		t.Fatalf("load = %v, want %v", got, want)
	}
	full := read(t, p.state)
	for name, body := range map[string]string{
		"truncated": full[:len(full)/2], "not JSON": "hello", "an array": "[1,2]", "empty": "", "oversized": strings.Repeat("{", 1<<20),
	} {
		write(t, p.state, body)
		if got := p.load(); got == nil {
			t.Errorf("a state file that is %s gave a nil map: the next save would panic", name)
		}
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

func TestCarryClaudeSessionCopiesASessionToWhereThisRunLooks(t *testing.T) {
	t.Parallel()
	to, old, cwd := t.TempDir(), t.TempDir(), t.TempDir()
	resolved, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(to, "projects", notWord.ReplaceAllString(resolved, "-"), "sess-1.jsonl")
	write(t, filepath.Join(old, "projects", "-other-folder", "sess-1.jsonl"), "history")
	carryClaudeSession(to, []string{"", old}, cwd, "sess-1")
	if got := read(t, dst); got != "history" {
		t.Fatalf("the session where this run looks holds %q", got)
	}
	write(t, filepath.Join(old, "projects", "-other-folder", "sess-1.jsonl"), "newer elsewhere")
	carryClaudeSession(to, []string{old}, cwd, "sess-1")
	if got := read(t, dst); got != "history" {
		t.Fatalf("a session already here was replaced with %q", got)
	}
	for _, id := range []string{"", "../sess-1", "a/b", "missing"} {
		carryClaudeSession(to, []string{old}, cwd, id)
	}
	carryClaudeSession("", []string{old}, cwd, "sess-1")
	ents, _ := os.ReadDir(filepath.Dir(dst))
	if len(ents) != 1 {
		t.Fatalf("%d sessions where one was carried", len(ents))
	}
}
