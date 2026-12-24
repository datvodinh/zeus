package keeper

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"example.com/app/worker/daemon/agents/agent"
)

// A disk can be full in the middle of a line. The rest of it follows, and whoever has read the first half reads on.
func TestHalfALineIsWrittenToItsEnd(t *testing.T) {
	t.Parallel()
	b, d := boxed(t)
	p := b.Stay + ".p1"
	d.start(p, nil)
	d.send(p, "turn:1", step{Do: "call", Text: "do"}, say("one"), say("two"))
	c := d.inCall("turn:1")
	file := filepath.Join(b.Dir(), name(1))
	size := func() uint64 {
		fi, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		return uint64(fi.Size())
	}
	limit := func(n uint64) {
		if err := unix.Prlimit(ownPID(t, b), unix.RLIMIT_FSIZE, &unix.Rlimit{Cur: n, Max: unix.RLIM_INFINITY}, nil); err != nil {
			t.Fatal(err)
		}
	}
	had, before := size(), len(d.records)
	limit(had + 20)
	d.l.Order(agent.Order{ID: "reply:" + c.ID, Do: agent.Reply, Program: p, Call: c.ID, Answer: agent.Answer{Text: "yes"}}, nil)
	soon(t, "half a line", func() bool { return size() == had+20 })
	for end := time.Now().Add(1500 * time.Millisecond); time.Now().Before(end); {
		d.hear(time.Until(end))
	}
	if len(d.records) > before {
		t.Fatalf("half a line was heard:\n%s", d)
	}
	limit(unix.RLIM_INFINITY)
	d.ended(1)
	if got := strings.Join(d.said(), ", "); got != "call: yes, one, two" {
		t.Fatalf("it said %q", got)
	}
}

// On many computers there is no systemd to ask. What a program started is found in another way then.
func TestTheSameWithoutSystemd(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(os.Args[0], "-test.run", "^(TestNothingIsLeftOfABox|TestAKeeperThatHangsIsEnded|TestAMarkIsForOneBoot|TestAProgramGivesNoOrders)$")
	cmd.Env = append(os.Environ(), "PATH=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
