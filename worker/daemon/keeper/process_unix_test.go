//go:build !windows

package keeper

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"example.com/app/worker/daemon/agents/agent"
)

func ownSession(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// A keeper that does not answer any more is noticed, and ended with all it has. What it wrote down is there.
func TestAKeeperThatHangsIsEnded(t *testing.T) {
	t.Parallel()
	dir := traced(t)
	b, d := boxed(t)
	p := b.Stay + ".p1"
	d.start(p, nil)
	d.send(p, "turn:1", step{Do: "here", Text: dir}, step{Do: "session", Text: dir}, say("one"), step{Do: "sleep", Ms: 60_000})
	d.until("the program", func(*agent.Record) bool { return len(d.said()) > 0 })
	soon(t, "what it started", func() bool { return living(t, dir) == 2 })
	if err := syscall.Kill(ownPID(t, b), syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	before := len(d.records)
	d.l.Close()
	d = connectAt(t, b, 0, 20*time.Millisecond)
	for d.next() {
	}
	if !errors.Is(d.l.Err(), ErrHung) {
		t.Fatalf("the line ended with %v", d.l.Err())
	}
	b.End()
	if n := living(t, dir); n != 0 || b.Alive() {
		t.Fatalf("%d are left, and the keeper lives: %v", n, b.Alive())
	}
	n := 0
	if err := b.Rest(0, func(*agent.Record) error { n++; return nil }); err != nil || n < before {
		t.Fatalf("%d records, and %d were heard (%v)", n, before, err)
	}
}

// One that is gone when the keeper looks who it was is not heard either.
func TestSomebodyWhoIsGoneGivesNoOrders(t *testing.T) {
	t.Parallel()
	b, d := boxed(t)
	d.l.Close()
	keeper := ownPID(t, b)
	if err := syscall.Kill(keeper, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "orders", b.Socket, "and is gone")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if err := syscall.Kill(keeper, syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	soon(t, "a look at who that was", func() bool {
		log, _ := os.ReadFile(b.path(logFile))
		return bytes.Contains(log, []byte("wanted to give orders"))
	})
	d = connect(t, b, 0)
	d.start(b.Stay+".p1", nil)
	d.did("start:" + b.Stay + ".p1")
}

// What cannot be deleted right now can be a moment later.
func TestABoxIsRemovedInTheEnd(t *testing.T) {
	t.Parallel()
	root := shortDir(t)
	b, err := create(root, "a1", "s1")
	if err != nil {
		t.Fatal(err)
	}
	full(t, b.dir)
	time.AfterFunc(200*time.Millisecond, func() { room(t, b.dir) })
	if err := b.Remove(); err != nil {
		t.Fatal(err)
	}
	if es, err := os.ReadDir(root); err != nil || len(es) > 0 {
		t.Fatalf("left: %v, %v", es, err)
	}
}

// full has a folder take no new file, and room makes it take them again.
func full(t *testing.T, dir string) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("nothing is ever full for root")
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
}

func room(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
}
