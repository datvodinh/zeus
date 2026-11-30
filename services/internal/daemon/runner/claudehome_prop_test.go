package runner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Bug: the first thread on a paired server failed with "Not logged in". Every Claude Code run got its own config
// folder whenever its environment was not empty, and the environment always holds the git and proxy variables, so
// a run with no stored token never saw the machine's own sign-in (PR 34, 7ff49df).
// Property: whatever else is in the environment, a run gets its own folder exactly when the daemon brings the
// login (a leased token or the key helper).
func TestOwnHomeOnlyForALoginTheDaemonBrings(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		env := rapid.MapOfN(rapid.StringMatching(`[A-Z][A-Z_]{0,14}`), rapid.String(), 0, 8).Draw(t, "env")
		for _, k := range []string{"GIT_CONFIG_GLOBAL", "HTTPS_PROXY", "CLAUDE_CODE_DISABLE_AUTO_MEMORY"} {
			if rapid.Bool().Draw(t, k) {
				env[k] = "1"
			}
		}
		delete(env, "CLAUDE_CODE_OAUTH_TOKEN")
		token := rapid.OneOf(rapid.Just(""), rapid.StringMatching(`sk-[a-z0-9]{4,12}`)).Draw(t, "token")
		if token != "" || rapid.Bool().Draw(t, "empty token set") {
			env["CLAUDE_CODE_OAUTH_TOKEN"] = token
		}
		helper := rapid.Bool().Draw(t, "key helper")
		if got, want := ownHome(env, helper), token != "" || helper; got != want {
			t.Fatalf("own folder %v, want %v (token %q, helper %v, env %v)", got, want, token, helper, env)
		}
	})
}

// Bug: part of the same fix (PR 34). A thread that resumed under the other login, or in a new work folder, failed
// to resume because its session was filed under the old one.
// Property: for any session id and work folder, after the carry the session is where the new run looks for it with
// the same bytes, an existing copy is never overwritten, and an id that is not a plain file name writes nothing.
func TestCarryClaudeSession(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		root, err := os.MkdirTemp("", "carry-") //nolint:usetesting // one folder per drawn case, removed below; t here is rapid's
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.RemoveAll(root) }()
		to, other := filepath.Join(root, "to"), filepath.Join(root, "other")
		cwd := filepath.Join(root, "work", rapid.StringMatching(`[a-z0-9._ -]{1,12}`).Draw(t, "work folder"))
		if err := os.MkdirAll(cwd, 0o700); err != nil {
			t.Fatal(err)
		}
		id := rapid.OneOf(
			rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`),
			rapid.SampledFrom([]string{"../x", "a/b", "..", "/etc/passwd", ""}),
		).Draw(t, "session id")
		plain := id != "" && filepath.Base(id) == id && id != ".."
		body := rapid.SliceOfN(rapid.Byte(), 0, 64).Draw(t, "session")
		where := rapid.SampledFrom([]string{"nowhere", "other", "to, another folder", "already there"}).Draw(t, "kept in")
		resolved, _ := filepath.EvalSymlinks(cwd)
		dst := filepath.Join(to, "projects", notWord.ReplaceAllString(resolved, "-"), id+".jsonl")
		put := func(path string, b []byte) {
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if plain {
			switch where {
			case "other":
				put(filepath.Join(other, "projects", "-old-folder", id+".jsonl"), body)
			case "to, another folder":
				put(filepath.Join(to, "projects", "-old-folder", id+".jsonl"), body)
			case "already there":
				put(dst, []byte("kept"))
				put(filepath.Join(other, "projects", "-old-folder", id+".jsonl"), body)
			}
		}
		before := tree(t, root)
		carryClaudeSession(to, []string{other, ""}, cwd, id)

		if !plain || where == "nowhere" || where == "already there" {
			if after := tree(t, root); after != before {
				t.Fatalf("id %q, %s: the carry changed files\n%s\nto\n%s", id, where, before, after)
			}
			return
		}
		got, err := os.ReadFile(dst)
		if err != nil {
			t.Fatalf("session not where the run looks: %v", err)
		}
		if !bytes.Equal(got, body) {
			t.Fatalf("session bytes changed")
		}
	})
}

// tree lists every file under root with its content.
func tree(t *rapid.T, root string) string {
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		c, _ := os.ReadFile(p)
		b.WriteString(p + "=" + string(c) + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
