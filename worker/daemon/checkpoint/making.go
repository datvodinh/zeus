package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"example.com/app/worker/daemon/utils/gitclone"
)

// waitMax is how long a folder waits for a git that still makes it after its daemon ended.
const waitMax = 10 * time.Minute

// Making is a thread's worktree until it is whole. The computer can stop at any step, and in a folder made by half the
// files that are missing look deleted: the file beside it says so until Done, and nothing works in it.
type Making struct {
	dir, src string
	mark     *os.File
}

func makingFile(dir string) string { return dir + ".making" }

// fromFile names the checkpoint whose work was put into dir.
func fromFile(dir string) string { return dir + ".from" }

func there(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// locked says that git began to add the worktree at dir and did not finish. A daemon that did not mark a folder yet left
// only that.
func locked(dir string) bool {
	pointer, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	admin := strings.TrimSpace(strings.TrimPrefix(string(pointer), "gitdir:"))
	if !filepath.IsAbs(admin) {
		admin = filepath.Join(dir, admin)
	}
	why, err := os.ReadFile(filepath.Join(admin, "locked"))
	return err == nil && strings.TrimSpace(string(why)) == "initializing"
}

func halfMade(dir string) bool { return there(makingFile(dir)) || locked(dir) }

// Holds says whether dir has the work of this checkpoint already, and with it what was done here since.
func Holds(dir, id string) bool {
	from, err := os.ReadFile(fromFile(dir))
	return err == nil && id != "" && string(from) == id && there(dir) && !halfMade(dir)
}

// Make gives a thread its worktree of src at dir, on the thread's branch: nil when it is there and whole, else a new one
// from start (the checkout's HEAD when empty), to be finished with Done. What is there and is not its worktree stays,
// and Make fails.
func Make(dir, src, thread, start string) (*Making, error) {
	git := filepath.Join(dir, ".git")
	if there(git) && !halfMade(dir) {
		return nil, nil
	}
	m, again, err := begin(dir, src)
	if err != nil {
		return nil, err
	}
	if !again && !locked(dir) {
		ents, _ := os.ReadDir(dir)
		if len(ents) > 0 {
			_ = unmark(m.mark)
			m.Leave()
		}
		if there(git) { // another run of the thread made it meanwhile
			return nil, nil
		}
		if len(ents) > 0 {
			return nil, fmt.Errorf("git worktree: %s already exists", dir)
		}
	}
	err = m.add(thread, "thread/"+thread, start)
	return m, err
}

// begin marks dir as being made. Again says that it was marked: what is there was left by half. It waits for a git that
// outlived its daemon: one that fails removes the folder it was making, whoever made it again by then.
func begin(dir, src string) (m *Making, again bool, err error) {
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return nil, false, err
	}
	for from := time.Now(); ; time.Sleep(100 * time.Millisecond) {
		mark, err := os.OpenFile(makingFile(dir), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		again = errors.Is(err, fs.ErrExist)
		if again {
			mark, err = os.OpenFile(makingFile(dir), os.O_RDWR, 0)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
		}
		if err != nil {
			return nil, false, err
		}
		if held := hold(mark) && stands(mark); held || time.Since(from) > waitMax {
			return &Making{dir: dir, src: src, mark: mark}, again, nil
		}
		_ = mark.Close()
	}
}

// stands says that nobody removed f since it was opened.
func stands(f *os.File) bool {
	mine, err := f.Stat()
	if err != nil {
		return false
	}
	now, err := os.Stat(f.Name())
	return err == nil && os.SameFile(mine, now)
}

// add puts a new worktree in place of what is at the folder.
func (m *Making) add(thread, branch, start string) error {
	m.clear(thread)
	args := []string{"worktree", "add", "-B", branch, m.dir}
	if start != "" {
		args = append(args, start)
	}
	_, err := m.git(args...)
	if err != nil {
		m.Leave()
	}
	return err
}

// clear removes what is at the folder, whole or not, and what git keeps of it. Git itself neither removes nor adds a
// worktree that it was stopped in the middle of adding, and one file of it left empty stops every git in the repository.
func (m *Making) clear(thread string) {
	if common, err := m.git("rev-parse", "--git-common-dir"); err == nil {
		if !filepath.IsAbs(common) {
			common = filepath.Join(m.src, common)
		}
		gitclone.Unlock(common)
		_ = os.Remove(filepath.Join(common, "refs", "heads", "thread", thread+".lock"))
		_ = os.RemoveAll(filepath.Join(common, "worktrees", filepath.Base(m.dir)))
	}
	Discard(m.dir)
	_, _ = m.git("worktree", "prune")
}

func (m *Making) git(args ...string) (string, error) {
	return run(args[0], func() *exec.Cmd { return m.Command(context.Background(), m.src, args...) })
}

// Command is a git at work on the folder. The folder waits for it, also when this daemon ends before it does, so it
// starts no housekeeping that would go on by itself.
func (m *Making) Command(ctx context.Context, in string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", in, "-c", "gc.auto=0", "-c", "maintenance.auto=false"}, args...)...)
	cmd.Env = append(os.Environ(), gitclone.Plain)
	inherit(cmd, m.mark)
	return cmd
}

// Done says that the folder is whole. Base is the commit the thread's branch starts from, and from the checkpoint whose
// work is in it, if any.
func (m *Making) Done(base, from string) error {
	defer m.Leave()
	if from != "" {
		if err := os.WriteFile(fromFile(m.dir), []byte(from), 0o600); err != nil {
			return err
		}
	}
	if err := os.WriteFile(BaseFile(m.dir), []byte(strings.TrimSpace(base)+"\n"), 0o600); err != nil {
		return err
	}
	return unmark(m.mark)
}

// Leave lets go of the folder: it is whole after Done, and made again otherwise.
func (m *Making) Leave() {
	if m != nil {
		_ = m.mark.Close()
	}
}

// Discard removes a thread's folder and what is kept beside it.
func Discard(dir string) {
	_ = os.Remove(BaseFile(dir))
	_ = os.Remove(fromFile(dir))
	_ = os.RemoveAll(dir)
}

// Fresh makes dir a worktree on the thread's branch after a restore failed. It starts from start, or if that is empty from
// origin's branch, else origin's default branch, else the checkout's HEAD.
func Fresh(dir, src, thread, start, branch string) error {
	if start == "" {
		start = "HEAD"
		if _, err := git(src, nil, "fetch", "-q", "origin"); err == nil {
			for _, ref := range []string{"refs/remotes/origin/HEAD", "refs/remotes/origin/" + branch} {
				if at, err := git(src, nil, "rev-parse", "--verify", "-q", ref); err == nil && at != "" {
					start = at
				}
			}
		}
	}
	base, err := git(src, nil, "rev-parse", start)
	if err != nil {
		return err
	}
	m, _, err := begin(dir, src)
	if err != nil {
		return err
	}
	if err := m.add(thread, "thread/"+thread, base); err != nil {
		return err
	}
	return m.Done(base, "")
}
