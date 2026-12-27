package checkpoint

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Bug: files of the repository that look like secrets read as deleted, and a thread that moved lost them.
// Property: whatever the repository holds and an agent does, the changes are the files that differ and hold no secret,
// and a file with a secret stands in the commit as the base has it or not at all.
func TestOnlyWhatTheAgentChangedIsAChange(t *testing.T) {
	t.Parallel()
	names := []string{".env.example", "deploy.pem", "config.yaml", "main.go", "docs/a [b].md"}
	bodies := []string{"one\n", "two\n", "token: hunter2-long-value\n", "other: hunter2-long-value\n"}
	sc := Scanner{Known: [][]byte{[]byte("hunter2-long-value")}}
	files := rapid.MapOf(rapid.SampledFrom(names), rapid.SampledFrom(bodies))
	secret := func(rel, body string) bool { return NameSecret(rel) || sc.Text([]byte(body)) }
	dir, _ := repo(t, nil)
	hold := func(files map[string]string) {
		for _, rel := range names {
			_ = os.Remove(filepath.Join(dir, filepath.FromSlash(rel)))
		}
		for rel, body := range files {
			write(t, dir, rel, body)
		}
	}
	rapid.Check(t, func(rt *rapid.T) {
		base, now := files.Draw(rt, "base"), files.Draw(rt, "now")
		hold(base)
		gitRun(t, dir, "add", "-A")
		gitRun(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
		head := gitRun(t, dir, "rev-parse", "HEAD")
		hold(now)
		var want []string
		for _, rel := range names {
			was, had := base[rel]
			is, has := now[rel]
			if (had != has || was != is) && (!has || !secret(rel, is)) {
				want = append(want, rel)
			}
		}
		wip, _, err := WIPCommit(dir, "t1", sc)
		if err != nil {
			rt.Fatal(err)
		}
		got, err := changes(dir, head, wip)
		if err != nil {
			rt.Fatal(err)
		}
		var paths []string
		for _, f := range got.Files {
			paths = append(paths, f.Path)
			if f.OldPath != "" {
				paths = append(paths, f.OldPath)
			}
		}
		slices.Sort(want)
		slices.Sort(paths)
		if !slices.Equal(paths, want) {
			rt.Fatalf("the changes are %q, want %q", paths, want)
		}
		for rel, body := range now {
			if !secret(rel, body) {
				continue
			}
			held, err := git(dir, nil, "cat-file", "blob", wip+":"+rel)
			if was, had := base[rel]; had != (err == nil) || had && strings.TrimSpace(held) != strings.TrimSpace(was) {
				rt.Fatalf("%s is %q in the commit, the base has %q", rel, held, was)
			}
		}
	})
}

func TestAMovedThreadKeepsTheRepositorysOwnSecretLookingFiles(t *testing.T) {
	t.Parallel()
	src, head := repo(t, map[string]string{".env.example": "HOST=\n", "main.go": "package a\n"})
	from := filepath.Join(t.TempDir(), "t1")
	gitRun(t, src, "worktree", "add", "-q", "-b", "thread/t1", from, head)
	if err := writeBase(from, head); err != nil {
		t.Fatal(err)
	}
	write(t, from, "main.go", "package b\n")
	write(t, from, ".env.example", "HOST=secret\n")
	var b bytes.Buffer
	m, err := Save(from, "t1", "acme/web", 1, Scanner{}, &b)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Dropped, []string{".env.example"}) || m.Files != 1 {
		t.Fatalf("dropped %v of %d files", m.Dropped, m.Files)
	}
	other := filepath.Join(t.TempDir(), "clone")
	gitRun(t, filepath.Dir(other), "clone", "-q", src, other)
	to := filepath.Join(t.TempDir(), "t1")
	if _, err := Restore(bytes.NewReader(b.Bytes()), to, other, "t1", "ck1"); err != nil {
		t.Fatal(err)
	}
	if read(t, to, ".env.example") != "HOST=\n" || read(t, to, "main.go") != "package b\n" {
		t.Fatalf(".env.example %q, main.go %q", read(t, to, ".env.example"), read(t, to, "main.go"))
	}
	if st := gitRun(t, to, "status", "--porcelain"); st != "M main.go" {
		t.Fatalf("status %q", st)
	}
}

func TestAFileLeftOutKeepsWhatTheAgentCommitted(t *testing.T) {
	t.Parallel()
	dir, head := repo(t, map[string]string{"config.yaml": "a: 1\n"})
	if err := writeBase(dir, head); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "config.yaml", "a: 2\n")
	write(t, dir, "new.yaml", "b: 1\n")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", "work")
	write(t, dir, "config.yaml", "a: hunter2-long-value\n")
	write(t, dir, "new.yaml", "b: hunter2-long-value\n")
	wip, m, err := WIPCommit(dir, "t1", Scanner{Known: [][]byte{[]byte("hunter2-long-value")}})
	if err != nil {
		t.Fatal(err)
	}
	if m.Flat || !slices.Equal(m.Dropped, []string{"config.yaml", "new.yaml"}) {
		t.Fatalf("flat %v, dropped %v", m.Flat, m.Dropped)
	}
	if d := gitRun(t, dir, "diff", "--name-status", "HEAD", wip); d != "" {
		t.Fatalf("the checkpoint undoes committed work: %q", d)
	}
}
