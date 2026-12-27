// Package checkpoint saves a thread's work folder at a turn end and restores it on another computer.
//
// A git worktree becomes a work-in-progress commit (tracked and untracked files git does not ignore, with secrets
// left out) on top of the branch, carried as a git bundle against the base commit; restoring fetches it and steps
// back one commit so the changes are uncommitted again. A plain folder is carried as its files. Either way the
// archive is a gzipped tar with meta.json first (and, for git work, changes.json: what it changes, for the apps).
package checkpoint

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/utils/gitclone"
)

// Meta says what an archive holds.
type Meta struct {
	Kind string `json:"kind"` // git | files
	// Base is the commit the thread's branch started from; the bundle holds only what came after it.
	Base   string `json:"base,omitempty"`
	Branch string `json:"branch,omitempty"`
	Repo   string `json:"repo,omitempty"`
	WIP    string `json:"wip,omitempty"`
	// Flat: the branch's own commits held a secret, so the work is carried as one commit on the base.
	Flat bool `json:"flat,omitempty"`
	// Pushed: the work is on origin under this branch instead of in the bundle.
	Pushed  string   `json:"pushed,omitempty"`
	Dropped []string `json:"dropped,omitempty"`
	// Line is the last line of the agent's journal whose work is in it for sure; 0 without a journal.
	Line uint64 `json:"line,omitempty"`
	// Midway: it is from the middle of a turn, for whoever goes on when this computer does not come back.
	Midway bool `json:"midway,omitempty"`
	// Same is the same for two saves of the same work. It stays here.
	Same string `json:"-"`
	// What the work changes against the base.
	Files     int32 `json:"changed_files,omitempty"`
	Additions int32 `json:"additions,omitempty"`
	Deletions int32 `json:"deletions,omitempty"`
}

// BaseFile is where the base commit of a thread's worktree is kept, beside the worktree.
func BaseFile(dir string) string { return dir + ".base" }

func git(dir string, env []string, args ...string) (string, error) {
	return run(args[0], func() *exec.Cmd {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), env...)
		return cmd
	})
}

// run gives what a git command prints. what names it in an error.
func run(what string, command func() *exec.Cmd) (string, error) {
	out, err := gitclone.Run(command)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", what, err)
	}
	return out, nil
}

var who = []string{"GIT_AUTHOR_NAME=checkpoint", "GIT_AUTHOR_EMAIL=checkpoint@localhost", "GIT_COMMITTER_NAME=checkpoint", "GIT_COMMITTER_EMAIL=checkpoint@localhost"}

// WIPCommit records the work folder as one commit on top of its branch (or on the base when the branch's own commits
// hold a secret) without touching the branch, the index or the files. It returns the commit and the meta.
func WIPCommit(dir, thread string, sc Scanner) (string, Meta, error) {
	return wipCommit(dir, thread, sc)
}

// fileScanner is what a commit checks its files with: a Scanner, or in a test one that writes as it checks.
type fileScanner interface {
	File(p, rel string) bool
	Text(b []byte) bool
}

func wipCommit(dir, thread string, sc fileScanner) (string, Meta, error) {
	m := Meta{Kind: "git", Branch: "thread/" + thread}
	head, err := git(dir, nil, "rev-parse", "HEAD")
	if err != nil {
		return "", m, err
	}
	if b, err := os.ReadFile(BaseFile(dir)); err == nil {
		m.Base = strings.TrimSpace(string(b))
	}
	if m.Base == "" {
		m.Base = head
	}
	idx, err := os.CreateTemp("", "ckidx-*")
	if err != nil {
		return "", m, err
	}
	_ = idx.Close()
	defer func() { _ = os.Remove(idx.Name()) }()
	env := append([]string{"GIT_INDEX_FILE=" + idx.Name()}, who...)
	if _, err := git(dir, env, "read-tree", head); err != nil {
		return "", m, err
	}
	if _, err := git(dir, env, "add", "-A", "--", "."); err != nil {
		return "", m, err
	}
	parent := head
	if m.Base != head {
		hist, err := git(dir, nil, "log", "-p", "--no-color", m.Base+".."+head)
		if err != nil || sc.Text([]byte(hist)) || historyNamesSecret(dir, m.Base, head) {
			parent, m.Flat = m.Base, true
		}
	}
	// What is checked is what was just staged, read back from that index: a file written while this runs is either
	// in the list and checked, or not in the commit.
	list, err := staged(dir, env, m.Base)
	if err != nil {
		return "", m, err
	}
	for rel := range strings.SplitSeq(list, "\x00") {
		if rel == "" {
			continue
		}
		if sc.File(filepath.Join(dir, rel), rel) {
			m.Dropped = append(m.Dropped, rel)
			if err := putBack(dir, env, parent, rel); err != nil {
				return "", m, err
			}
		}
	}
	tree, err := git(dir, env, "write-tree")
	if err != nil {
		return "", m, err
	}
	wip, err := git(dir, env, "commit-tree", tree, "-p", parent, "-m", "checkpoint")
	if err != nil {
		return "", m, err
	}
	m.WIP, m.Same = wip, parent+" "+tree
	return wip, m, nil
}

// staged lists the files in the index of env that differ from the base. What the base has as it is needs no check: the
// repository holds it already. All of them are listed when the base cannot be read.
func staged(dir string, env []string, base string) (string, error) {
	if list, err := git(dir, env, "diff-index", "--cached", "--name-only", "--no-renames", "--diff-filter=d", "-z", base); err == nil {
		return list, nil
	}
	return git(dir, env, "ls-files", "-z", "--cached")
}

// putBack has the index of env hold rel as the checkpoint's parent has it, and not at all when that has no such file:
// left out or older than the parent, it would read as deleted, or undo what the agent committed.
func putBack(dir string, env []string, parent, rel string) error {
	if _, err := git(dir, env, "--literal-pathspecs", "reset", "-q", parent, "--", rel); err == nil {
		return nil
	}
	// -f: the file may have been written again since it was staged, and only this commit's own index changes.
	_, err := git(dir, env, "--literal-pathspecs", "rm", "-q", "-f", "--cached", "--ignore-unmatch", "--", rel)
	return err
}

// OnBranch says that a worktree is on a branch. In the middle of a rebase it is on none, and has nowhere the commits that
// are still to be picked.
func OnBranch(dir string) bool {
	_, err := git(dir, nil, "symbolic-ref", "-q", "HEAD")
	return err == nil
}

func historyNamesSecret(dir, base, head string) bool {
	names, err := git(dir, nil, "diff", "--name-only", base, head)
	if err != nil {
		return true
	}
	for n := range strings.SplitSeq(names, "\n") {
		if n != "" && NameSecret(n) {
			return true
		}
	}
	return false
}

// Save writes the archive of the work folder to w, as it is after a line of the agent's journal.
func Save(dir, thread, repo string, line uint64, sc Scanner, w io.Writer) (Meta, error) {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	var m Meta
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil && repo != "" {
		wip, meta, err := WIPCommit(dir, thread, sc)
		if err != nil {
			return meta, err
		}
		m, m.Repo, m.Line = meta, repo, line
		ref := "refs/checkpoints/" + thread
		if _, err := git(dir, nil, "update-ref", ref, wip); err != nil {
			return m, err
		}
		tmp, err := os.MkdirTemp("", "ckb-*")
		if err != nil {
			return m, err
		}
		defer func() { _ = os.RemoveAll(tmp) }()
		bundle := filepath.Join(tmp, "repo.bundle")
		if _, err := git(dir, nil, "bundle", "create", bundle, ref, "^"+m.Base); err != nil {
			return m, err
		}
		ch, err := changes(dir, m.Base, wip)
		if err != nil {
			return m, err
		}
		ch.Branch = m.Branch
		m.Files, m.Additions, m.Deletions = ch.Total, ch.Additions, ch.Deletions
		if err := writeJSON(tw, m); err != nil {
			return m, err
		}
		if err := writeChanges(tw, ch); err != nil {
			return m, err
		}
		if err := addFile(tw, bundle, "repo.bundle"); err != nil {
			return m, err
		}
	} else {
		m = Meta{Kind: "files", Line: line}
		var files []string
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			switch {
			case d != nil && errors.Is(err, fs.ErrNotExist):
				return nil // it was removed by now
			case err != nil:
				return err
			}
			if d.IsDir() && d.Name() == ".git" {
				return filepath.SkipDir
			}
			if !d.Type().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(dir, p)
			rel = filepath.ToSlash(rel)
			if sc.File(p, rel) {
				m.Dropped = append(m.Dropped, rel)
				return nil
			}
			files = append(files, rel)
			if i, err := d.Info(); err == nil {
				m.Same += fmt.Sprintf("%q %d %d\n", rel, i.Size(), i.ModTime().UnixNano())
			}
			return nil
		})
		if err != nil {
			return m, err
		}
		if err := writeJSON(tw, m); err != nil {
			return m, err
		}
		for _, rel := range files {
			if err := addFile(tw, filepath.Join(dir, filepath.FromSlash(rel)), "files/"+rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return m, err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return m, err
	}
	return m, gz.Close()
}

// Pushed writes an archive that only points at a branch on origin.
func Pushed(m Meta, w io.Writer) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	if err := writeJSON(tw, m); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func writeJSON(tw *tar.Writer, m Meta) error {
	b, _ := json.Marshal(m)
	if err := tw.WriteHeader(&tar.Header{Name: "meta.json", Mode: 0o600, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err := tw.Write(b)
	return err
}

// writeChanges keeps the list of changes right after meta.json, so it can be read while this computer is off.
func writeChanges(tw *tar.Writer, ch *pb.ChangedFiles) error {
	b, err := protojson.Marshal(ch)
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: "changes.json", Mode: 0o600, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err = tw.Write(b)
	return err
}

func addFile(tw *tar.Writer, p, name string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: int64(st.Mode().Perm()), Size: st.Size(), Typeflag: tar.TypeReg, ModTime: st.ModTime()}); err != nil {
		return err
	}
	// What is added to it by now is not in it.
	_, err = io.CopyN(tw, f, st.Size())
	return err
}

// Restore puts the archive's work into dir and notes that it is the work of the checkpoint id. For git work, src is this
// computer's checkout of the repo; dir becomes a worktree of it on the thread's branch with the work uncommitted, as it was.
// An archive that is not whole changes nothing.
func Restore(r io.ReadSeeker, dir, src, thread, id string) (Meta, error) {
	gz, err := gzip.NewReader(r)
	if err == nil {
		_, err = io.Copy(io.Discard, gz) //nolint:gosec // G110: as below
	}
	if err == nil {
		_, err = r.Seek(0, io.SeekStart)
	}
	if err == nil {
		err = gz.Reset(r)
	}
	if err != nil {
		return Meta{}, err
	}
	tr := tar.NewReader(gz)
	var m Meta
	tmp, err := os.MkdirTemp("", "ckr-*")
	if err != nil {
		return m, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	first := true
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return m, err
		}
		if first {
			if h.Name != "meta.json" {
				return m, errors.New("archive has no meta.json")
			}
			if err := json.NewDecoder(tr).Decode(&m); err != nil {
				return m, err
			}
			first = false
			if m.Kind == "files" {
				_ = os.Remove(fromFile(dir))
				if err := os.RemoveAll(dir); err != nil {
					return m, err
				}
				if err := os.MkdirAll(dir, 0o700); err != nil {
					return m, err
				}
			}
			continue
		}
		var out string
		switch {
		case m.Kind == "git" && h.Name == "repo.bundle":
			out = filepath.Join(tmp, "repo.bundle")
		case m.Kind == "files" && strings.HasPrefix(h.Name, "files/"):
			rel := filepath.FromSlash(strings.TrimPrefix(h.Name, "files/"))
			if !filepath.IsLocal(rel) {
				return m, fmt.Errorf("archive path %q leaves the folder", h.Name)
			}
			out = filepath.Join(dir, rel)
		default:
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o700); err != nil {
			return m, err
		}
		f, err := os.OpenFile(out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(h.Mode&0o777)|0o600)
		if err != nil {
			return m, err
		}
		_, err = io.Copy(f, tr) //nolint:gosec // G110: the archive is this daemon's own checkpoint, signed by the broker
		_ = f.Close()
		if err != nil {
			return m, err
		}
	}
	if first {
		return m, errors.New("empty archive")
	}
	if m.Kind != "git" {
		return m, os.WriteFile(fromFile(dir), []byte(id), 0o600)
	}
	if src == "" {
		return m, fmt.Errorf("this computer has no checkout of %s", m.Repo)
	}
	if _, err := git(src, nil, "cat-file", "-e", m.Base+"^{commit}"); err != nil {
		if _, ferr := git(src, nil, "fetch", "-q", "origin"); ferr != nil {
			return m, fmt.Errorf("the base commit %.12s is not on this computer", m.Base)
		}
		if _, err := git(src, nil, "cat-file", "-e", m.Base+"^{commit}"); err != nil {
			return m, fmt.Errorf("the base commit %.12s is not on this computer or origin", m.Base)
		}
	}
	made, _, err := begin(dir, src)
	if err != nil {
		return m, err
	}
	if err := made.add(thread, m.Branch, m.Base); err != nil {
		return m, err
	}
	defer made.Leave()
	work := []string{filepath.Join(tmp, "repo.bundle"), "refs/checkpoints/" + thread}
	if m.Pushed != "" {
		work = []string{"origin", "refs/heads/" + m.Pushed}
	}
	for _, args := range [][]string{append([]string{"fetch", "-q"}, work...), {"reset", "-q", "--hard", "FETCH_HEAD"}, {"reset", "-q", "--mixed", "HEAD~1"}} {
		if _, err := run(args[0], func() *exec.Cmd { return made.Command(context.Background(), dir, args...) }); err != nil {
			return m, err
		}
	}
	return m, made.Done(m.Base, id)
}

// PushWIP pushes the work-in-progress commit to origin as branch, with the run's git environment (credentials).
func PushWIP(dir, thread, branch string, env []string, sc Scanner) (Meta, error) {
	wip, m, err := WIPCommit(dir, thread, sc)
	if err != nil {
		return m, err
	}
	if _, err := git(dir, env, "push", "-q", "-f", "origin", wip+":refs/heads/"+branch); err != nil {
		return m, err
	}
	m.Pushed = branch
	return m, nil
}
