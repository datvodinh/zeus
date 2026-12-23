//go:build !windows

package apart

import (
	"errors"
	"os"
	"slices"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func alive(pid int) bool {
	t, err := table()
	if err != nil {
		panic(err)
	}
	e, ok := t[pid]
	return ok && !e.dead
}

// leads says that a process has a session of its own.
func leads(pid int) bool {
	sid, err := unix.Getsid(pid)
	return err == nil && sid == pid
}

// One that goes on starting others does so while it is ended, and there could always be one more.
func TestOneThatGoesOnStartingOthers(t *testing.T) {
	t.Parallel()
	for range 8 {
		dir := t.TempDir()
		cmd := as("starts", dir)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		k := family(self(cmd.Process.Pid))
		t.Cleanup(func() { k.end(); _ = cmd.Wait() })
		until(t, "some others", func() bool { return len(noted(dir)) > 10 })
		k.end()
		// One that was missed says so by then.
		time.Sleep(300 * time.Millisecond)
		if some := living(append(noted(dir), cmd.Process.Pid)); len(some) > 0 {
			t.Fatalf("left: %v", some)
		}
	}
}

// One look finds all that comes from a process: at the next one those in between may be gone.
func TestOneLookFindsAll(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := as("chain", dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	first := self(cmd.Process.Pid)
	t.Cleanup(func() { family(first).end(); _ = cmd.Wait() })
	until(t, "a chain", func() bool { return len(noted(dir)) == 5 })
	for range 20 {
		k := family(first)
		if news := k.look(); !news || len(k.list()) != 5 {
			t.Fatalf("it finds %v (%v)", k.list(), news)
		}
		if k.look() {
			t.Fatal("there is nothing new")
		}
	}
}

// One that has ended and that nobody asked yet how is not there any more.
func TestTheDeadAreNoKin(t *testing.T) {
	t.Parallel()
	pid := leaf(t)
	before, after := children(), children()
	is := func(k *kin) bool {
		k.look()
		return slices.ContainsFunc(k.list(), func(p Proc) bool { return p.PID == pid })
	}
	if !is(before) {
		t.Fatal("a child is kin")
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	until(t, "its end", func() bool { return !alive(pid) })
	if is(before) || is(after) {
		t.Fatal("it is dead")
	}
}

func TestSomeProcessesAreNeverOurs(t *testing.T) {
	t.Parallel()
	parent := self(os.Getppid())
	is := func(k *kin, p Proc) bool { k.look(); return slices.Contains(k.list(), p) }
	if k := family(parent); !is(k, parent) || is(k, self(os.Getpid())) {
		t.Error("whose parent is ended, that one alone is")
	}
	if k := family(self(os.Getpid())); is(k, self(os.Getpid())) {
		t.Error("this one is not")
	}
	// Everybody comes from the computer's first process, and nobody from one that is only a number.
	for _, p := range []Proc{{PID: parent.PID}, self(-1), self(0), self(1)} {
		k := family(p)
		if k.look(); len(k.list()) > 0 {
			t.Errorf("%+v has %d", p, len(k.list()))
		}
	}
}

var errLook = errors.New("too many open files")

// Nothing is over when a look fails, or when it finds nobody: it may have come too early. And nobody is ended for a
// number that somebody else had.
func TestTheLastOneIsFoundLate(t *testing.T) {
	t.Parallel()
	for _, fails := range []int{0, 50} {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			late, other := []int{leaf(t), leaf(t)}, leaf(t)
			next, looks, gone := -1, 0, Proc{PID: other, ID: noID}
			k := family(gone)
			k.table = func() (map[int]entry, error) {
				if looks++; looks <= fails {
					return nil, errLook
				}
				t, err := table()
				if next >= 0 && next < len(late) {
					if e := t[late[next]]; e.PID > 0 && !e.dead {
						e.by = gone
						t[e.PID] = e
						return t, err
					}
				}
				// This one finds nobody, and the look after it does.
				next++
				return t, err
			}
			k.end()
			if some := living(late); len(some) > 0 || !alive(other) || looks > fails+100 {
				t.Fatalf("after %d looks %v live, and the other one: %v", looks, some, alive(other))
			}
		})
	}
}

// Who was there at the last look is ended, whether or not there is ever another look.
func TestLooksThatFailForGood(t *testing.T) {
	t.Parallel()
	pid, looks := leaf(t), 0
	k := family(self(pid))
	k.table = func() (map[int]entry, error) {
		if looks++; looks > 1 {
			return nil, errLook
		}
		return table()
	}
	k.end()
	until(t, "its end", func() bool { return !alive(pid) })
}
