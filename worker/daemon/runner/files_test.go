package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func TestCopyFileMakesTheFoldersAndReplacesWhatIsThere(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.bin"), filepath.Join(dir, "a", "b", "dst.bin")
	write(t, src, "short")
	write(t, dst, "something much longer that was here before")
	if err := copyFile(src, dst); err != nil || read(t, dst) != "short" {
		t.Fatalf("copyFile = %v, dst %q", err, read(t, dst))
	}
	if err := copyFile(filepath.Join(dir, "missing"), dst); err == nil || read(t, dst) != "short" {
		t.Fatalf("copying a missing file = %v, dst %q", err, read(t, dst))
	}
	if err := copyFile(src, filepath.Join(src, "under-a-file")); err == nil {
		t.Fatal("copying to a path under a file succeeded")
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

// reporter is a run with project files and a work folder, for reportArgs.
func reporter(t *testing.T) *run {
	t.Helper()
	dir := t.TempDir()
	a := assigned("r1", "codex")
	a.Thread.Project = "prj_1"
	r := newRun(&Runner{runs: map[string]*run{}, cfg: Config{WorkDir: filepath.Join(dir, "work")}}, a)
	r.cwd = filepath.Join(dir, "work", "th_r1")
	r.files = r.projectFiles()
	if err := os.MkdirAll(r.cwd, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(r.files.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return r
}

func reported(t *testing.T, r *run, args map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(r.reportArgs(raw), &out); err != nil {
		t.Fatal(err)
	}
	u, _ := out["url"].(string)
	return u
}

func TestAReportedFileIsCopiedIntoTheProjectsOutputs(t *testing.T) {
	t.Parallel()
	r := reporter(t)
	write(t, filepath.Join(r.cwd, "build", "report.pdf"), "pdf bytes")
	if got := reported(t, r, map[string]any{"kind": "file", "name": "Report", "url": "build/report.pdf"}); got != "project:outputs/report.pdf" {
		t.Fatalf("a relative path was reported as %q", got)
	}
	if got := read(t, filepath.Join(r.files.dir, "outputs", "report.pdf")); got != "pdf bytes" {
		t.Fatalf("the project's copy holds %q", got)
	}
	abs := filepath.Join(t.TempDir(), "chart.png")
	write(t, abs, "png")
	if got := reported(t, r, map[string]any{"kind": "file", "url": abs}); got != "project:outputs/chart.png" {
		t.Fatalf("an absolute path was reported as %q", got)
	}
	write(t, filepath.Join(r.files.dir, "notes", "plan.md"), "plan")
	if got := reported(t, r, map[string]any{"kind": "file", "url": filepath.Join(r.files.dir, "notes", "plan.md")}); got != "project:notes/plan.md" {
		t.Fatalf("a file already in the project was reported as %q", got)
	}
	if _, err := os.Stat(filepath.Join(r.files.dir, "outputs", "plan.md")); err == nil {
		t.Fatal("a file already in the project was copied to outputs")
	}
}

func TestAReportThatIsNotALocalFileIsLeftAsItIs(t *testing.T) {
	t.Parallel()
	r := reporter(t)
	write(t, filepath.Join(r.cwd, ".env"), "TOKEN=abc")
	write(t, filepath.Join(r.cwd, "ok.txt"), "fine")
	if err := os.Mkdir(filepath.Join(r.cwd, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	cases := map[string]map[string]any{
		"a link":                     {"kind": "link", "url": "ok.txt"},
		"a pull request":             {"kind": "pr", "url": "https://github.com/acme/web/pull/1"},
		"a file given as a URL":      {"kind": "file", "url": "https://example.com/a.pdf"},
		"a file already project:":    {"kind": "file", "url": "project:outputs/a.pdf"},
		"a file with no url":         {"kind": "file", "name": "x"},
		"a file that is not there":   {"kind": "file", "url": "missing.txt"},
		"a folder":                   {"kind": "file", "url": "folder"},
		"a file named as a secret":   {"kind": "file", "url": ".env"},
		"a url that is not a string": {"kind": "file", "url": 7},
		"no kind":                    {"url": "ok.txt"},
	}
	for name, args := range cases {
		raw, _ := json.Marshal(args)
		if got := r.reportArgs(raw); string(got) != string(raw) {
			t.Errorf("%s: the arguments became %s", name, got)
		}
	}
	for _, raw := range []string{``, `{`, `[1]`, `"file"`} {
		if got := r.reportArgs(json.RawMessage(raw)); string(got) != raw {
			t.Errorf("unreadable arguments %q became %s", raw, got)
		}
	}
	if ents, _ := os.ReadDir(filepath.Join(r.files.dir, "outputs")); len(ents) != 0 {
		t.Errorf("a refused report left %d files in the project", len(ents))
	}
	r.files = nil
	raw := json.RawMessage(`{"kind":"file","url":"ok.txt"}`)
	if got := r.reportArgs(raw); string(got) != string(raw) {
		t.Errorf("a run with no project files changed the arguments to %s", got)
	}
}

func TestAReportedFileOverTheLimitOrHoldingAKnownSecretStaysHere(t *testing.T) {
	t.Parallel()
	r := reporter(t)
	r.known = [][]byte{[]byte("the-leased-value-123")}
	write(t, filepath.Join(r.cwd, "dump.txt"), "config: the-leased-value-123\n")
	big := filepath.Join(r.cwd, "big.bin")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(filesMax + 1); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	for _, u := range []string{"dump.txt", "big.bin"} {
		if got := reported(t, r, map[string]any{"kind": "file", "url": u}); got != u {
			t.Errorf("%s was reported as %q", u, got)
		}
	}
	atLimit := filepath.Join(r.cwd, "limit.bin")
	if f, err = os.Create(atLimit); err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(filesMax); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if got := reported(t, r, map[string]any{"kind": "file", "url": "limit.bin"}); got != "project:outputs/limit.bin" {
		t.Errorf("a file of exactly the limit was reported as %q", got)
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

func TestAReportedDocumentInTheWorktreeStaysInItsPullRequest(t *testing.T) {
	t.Parallel()
	r := reporter(t)
	write(t, filepath.Join(r.cwd, ".git"), "gitdir: elsewhere")
	write(t, filepath.Join(r.cwd, ".zeus", "files", "notes", "survey.md"), "# Survey\n")
	if got := reported(t, r, map[string]any{"kind": "file", "url": ".zeus/files/notes/survey.md"}); got != "project:notes/survey.md" {
		t.Fatalf("a document under .zeus/files/ was reported as %q", got)
	}
	write(t, filepath.Join(r.cwd, "docs", "design.md"), "# Design\n")
	if got := reported(t, r, map[string]any{"kind": "file", "url": "docs/design.md"}); got != "docs/design.md" {
		t.Fatalf("a document beside the code was reported as %q", got)
	}
	if _, err := os.Stat(filepath.Join(r.files.dir, "outputs")); err == nil {
		t.Fatal("a document in the worktree was copied into the project files")
	}
	write(t, filepath.Join(r.cwd, "build", "chart.png"), "\x89PNG\x00")
	if got := reported(t, r, map[string]any{"kind": "file", "url": "build/chart.png"}); got != "project:outputs/chart.png" {
		t.Fatalf("a binary in the worktree was reported as %q", got)
	}
}
