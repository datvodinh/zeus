//go:build !windows

package apart

import (
	"os"
	"slices"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func alive(pid int) bool {
	e, ok := table()[pid]
	return ok && !e.dead
}

// leads says that a process has a session of its own.
func leads(pid int) bool {
	sid, err := unix.Getsid(pid)
	return err == nil && sid == pid
}

// One that goes on starting others is held before anything is ended, or there could always be one more.
func TestOneThatGoesOnStartingOthers(t *testing.T) {
	t.Parallel()
	for range 8 {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			cmd := as("starts", dir)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			k := family(nobody, self(cmd.Process.Pid))
			t.Cleanup(func() { k.end(); _ = cmd.Wait() })
			until(t, "some others", func() bool { return len(noted(dir)) > 10 })
			k.end()
			// One that was missed says so by then.
			time.Sleep(300 * time.Millisecond)
			if some := living(append(noted(dir), cmd.Process.Pid)); len(some) > 0 {
				t.Fatalf("left: %v", some)
			}
		})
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
	t.Cleanup(func() { family(nobody, first).end(); _ = cmd.Wait() })
	until(t, "a chain", func() bool { return len(noted(dir)) == 5 })
	for range 20 {
		k := family(nobody, first)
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
	cmd := as("leaf", t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	before, after := family(os.Getpid()), family(os.Getpid())
	is := func(k *kin) bool {
		k.look()
		return slices.ContainsFunc(k.list(), func(p Proc) bool { return p.PID == pid })
	}
	if !is(before) {
		t.Fatal("a child is kin")
	}
	_ = cmd.Process.Kill()
	until(t, "its end", func() bool { return !alive(pid) })
	if is(before) || is(after) {
		t.Fatal("it is dead")
	}
}

func TestSomeProcessesAreNeverOurs(t *testing.T) {
	t.Parallel()
	for pid, want := range map[int]bool{-1: false, 0: false, 1: false, os.Getpid(): false, os.Getppid(): true} {
		if got := len(family(nobody, self(pid)).list()) == 1; got != want {
			t.Errorf("%d: %v", pid, got)
		}
	}
	k := family(nobody, self(os.Getppid()))
	k.look()
	if slices.Contains(k.list(), self(os.Getpid())) {
		t.Error("this process, that comes from one that is ended")
	}
}
