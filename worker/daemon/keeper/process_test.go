package keeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness/harnesstest"
	"example.com/app/worker/daemon/keeper/apart"
)

// TestMain lets the test binary stand in for the daemon's, for a harness, and for what a harness starts.
func TestMain(m *testing.M) {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 2 && args[0] == "keep":
		err = Keep(context.Background(), args[1], one(fake{Process: roleVar + "=program"}), slog.New(slog.NewTextHandler(os.Stderr, nil)))
	case len(args) == 3 && args[0] == "daemon":
		err = beDaemon(args[1], args[2])
	case len(args) == 3 && args[0] == "orders":
		err = giveOrders(args[1], args[2])
	case len(args) > 1 && args[0] == "child":
		err = trace(args[1])
		for err == nil && !errors.Is(stat(args[1], "enough"), nil) {
			time.Sleep(20 * time.Millisecond)
		}
	case os.Getenv(roleVar) == "program":
		err = harnesstest.Main(starts)
	default:
		os.Exit(m.Run())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func stat(dir, name string) error {
	_, err := os.Stat(filepath.Join(dir, name))
	return err
}

// trace has a file in dir locked until this process ends. Whoever counts them has it locked for a moment too.
func trace(dir string) error {
	for {
		f, err := apart.Lock(filepath.Join(dir, "pid-"+strconv.Itoa(os.Getpid())))
		if f != nil || err != nil {
			traces = append(traces, f)
			return err
		}
		time.Sleep(time.Millisecond)
	}
}

var traces []*os.File

// starts is what agents do: a command, and a server that has a session of its own and stays. One is after its keeper.
func starts(what, dir string) error {
	switch what {
	case "here":
		return trace(dir)
	case "orders":
		return giveOrders(dir, "")
	}
	cmd := exec.Command(os.Args[0], "child", dir)
	if what != "child" {
		ownSession(cmd)
	}
	if what == "holds" {
		cmd.Stdout = os.Stdout
	}
	return cmd.Start()
}

// giveOrders is what a program could try that has found the keeper's socket: to be its daemon, and to end the box.
func giveOrders(sock, then string) error {
	c, err := net.Dial("unix", sock)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(c)
	for _, t := range []told{{From: new(uint64)}, {Order: &agent.Order{ID: "shut", Do: agent.Shut}}} {
		err = errors.Join(err, enc.Encode(&t))
	}
	if then != "" {
		return nil // whoever looks who that was finds nobody
	}
	_, _ = io.Copy(io.Discard, c)
	return nil
}

// living are the processes that have a trace in dir and are still there.
func living(t testing.TB, dir string) (n int) {
	t.Helper()
	names, _ := filepath.Glob(filepath.Join(dir, "pid-*"))
	for _, name := range names {
		f, err := apart.Lock(name)
		if err != nil {
			t.Fatal(err)
		}
		if f == nil {
			n++
			continue
		}
		_ = f.Close()
	}
	return n
}

// traced is a folder for traces. Whatever is still there at the end of the test goes.
func traced(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() {
		_ = os.WriteFile(filepath.Join(dir, "enough"), nil, 0o600)
		soon(t, "the end of what was left", func() bool { return living(t, dir) == 0 })
	})
	return dir
}

// boxed is a keeper in a process of its own, with a daemon that hears it.
func boxed(t testing.TB) (*Box, *daemon) {
	t.Helper()
	b, err := Make(context.Background(), shortDir(t), "a1", ids.New("s"), os.Args[0], "keep")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.End)
	return b, connect(t, b, 0)
}

func mark(t testing.TB, b *Box) (m apart.Mark) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(b.Dir(), "mark.json"))
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// ownPID is that of the keeper.
func ownPID(t testing.TB, b *Box) int { t.Helper(); return mark(t, b).PID }

// known waits until the keeper has written down what its program has started, so many processes with it, where nothing
// else says what they are.
func known(t testing.TB, b *Box, n int) {
	t.Helper()
	soon(t, "what is written down", func() bool {
		m := mark(t, b)
		return runtime.GOOS == "windows" || m.Scope != "" || len(m.Kin) == n
	})
}

func killKeeper(t testing.TB, b *Box) {
	t.Helper()
	p, err := os.FindProcess(ownPID(t, b))
	if err == nil {
		err = p.Kill()
	}
	if err != nil {
		t.Fatal(err)
	}
	soon(t, "the end of the keeper", func() bool { return !b.Alive() })
}

func TestNothingIsLeftOfABox(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before func(t testing.TB, b *Box)
		first  []step // a turn of its own
		then   []step
		stay   int // so many of what the program started are left alone
	}{
		"in the middle of a turn":            {then: []step{{Do: "sleep", Ms: 60_000}}},
		"in a turn that it began by itself":  {first: []step{{Do: "sleep", Ms: 300}}, then: []step{{Do: "sleep", Ms: 60_000}}},
		"its keeper was killed":              {before: killKeeper, then: []step{{Do: "sleep", Ms: 60_000}}},
		"its keeper was killed between two":  {before: killKeeper},
		"between two turns a server is left": {stay: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if runtime.GOOS == "windows" {
				c.stay = 0
			}
			dir := traced(t)
			b, d := boxed(t)
			p := b.Stay + ".p1"
			d.start(p, nil)
			if c.first != nil {
				d.send(p, "turn:0", c.first...)
			}
			d.send(p, "turn:1", append([]step{{Do: "here", Text: dir}, {Do: "child", Text: dir}, {Do: "session", Text: dir}, say("all there")}, c.then...)...)
			d.until("the program", func(*agent.Record) bool { return len(d.said()) > 0 })
			if len(c.then) == 0 {
				d.ended(1)
			}
			soon(t, "what it started", func() bool { return living(t, dir) == 3 })
			known(t, b, 3)
			if c.before != nil {
				c.before(t, b)
			}
			b.End()
			if runtime.GOOS == "windows" || c.stay > 0 {
				// The system ends them, where the keeper is gone, or a command that its turn left: a moment after.
				soon(t, "the end of what it started", func() bool { return living(t, dir) == c.stay })
			}
			if n := living(t, dir); n != c.stay {
				t.Errorf("%d are left, and not %d", n, c.stay)
			}
			if b.Alive() {
				t.Error("the keeper lives")
			}
			if err := b.Remove(); err != nil {
				t.Error(err)
			}
		})
	}
}

// What a program has left running may hold its output. Its end does not wait for that.
func TestWhatHoldsTheOutputEndsToo(t *testing.T) {
	t.Parallel()
	dir := traced(t)
	b, d := boxed(t)
	p := b.Stay + ".p1"
	d.start(p, nil)
	d.send(p, "turn:1", step{Do: "holds", Text: dir}, say("one"))
	d.ended(1)
	soon(t, "what it started", func() bool { return living(t, dir) == 1 })
	known(t, b, 2)
	d.l.Order(agent.Order{ID: "kill:" + p, Do: agent.Kill, Program: p}, nil)
	d.gone(p)
	if n := living(t, dir); n != 0 {
		t.Errorf("%d are left", n)
	}
}

// The next program does a turn again that this one was in the middle of, so nothing of it goes on. Nor does what no
// other could use: a jail has no way out any more.
func TestWhatEndsWithItsProgram(t *testing.T) {
	t.Parallel()
	started := stubbornProc{}
	for what, c := range map[string]struct {
		p    program
		want bool
	}{
		"between two turns":            {program{proc: started}, false},
		"in the middle of a turn":      {program{proc: started, busy: true}, true},
		"in a jail":                    {program{proc: started, jailed: true}, true},
		"a start that came to nothing": {program{}, true},
	} {
		c.p.k = &keeper{}
		if got := c.p.whole(); got != c.want {
			t.Errorf("%s: %v", what, got)
		}
	}
	r := start(t, fake{})
	r.start(r.p, &Opening{Jail: doors.Jail{Kind: doors.Net}})
	r.kill()
	r.gone(r.p)
	if !r.program().jailed {
		t.Error("it was in a jail")
	}
}

// The numbers of processes that somebody wrote down before the computer was restarted are those of others now.
func TestAMarkIsForOneBoot(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("here nothing outlives its keeper")
	}
	dir := traced(t)
	b, d := boxed(t)
	p := b.Stay + ".p1"
	d.start(p, nil)
	d.send(p, "turn:1", step{Do: "session", Text: dir}, say("one"))
	d.ended(1)
	soon(t, "what it started", func() bool { return living(t, dir) == 1 })
	known(t, b, 2)
	killKeeper(t, b)
	boot := b.Boot
	b.Boot = "the one before"
	if b.End(); living(t, dir) != 1 {
		t.Fatal("a process of this boot was ended for one of another")
	}
	b.Boot = boot
	if b.End(); living(t, dir) != 0 {
		t.Fatal("it is left")
	}
}

// A program that finds its keeper's socket could answer its own questions there. It is not heard.
func TestAProgramGivesNoOrders(t *testing.T) {
	t.Parallel()
	b, d := boxed(t)
	p := b.Stay + ".p1"
	d.start(p, nil)
	d.send(p, "turn:1", step{Do: "orders", Text: b.Socket}, step{Do: "sleep", Ms: 2000}, say("one"))
	d.ended(1)
	if err := giveOrders(b.Socket, ""); err != nil {
		t.Fatal(err)
	}
	soon(t, "the end, when somebody else wants it", func() bool { return !b.Alive() })
}

// A program has the environment of the daemon that starts it, whatever the keeper was started with.
func TestAProgramHasTheDaemonsEnvironment(t *testing.T) {
	t.Parallel()
	b, d := boxed(t)
	p := b.Stay + ".p1"
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(strings.ToUpper(kv), "PATH=") })
	d.start(p, &Opening{Environ: append(env, "WORD=of the daemon"), Env: map[string]string{"OWN": "of the agent"}})
	d.send(p, "turn:1", step{Do: "env", Text: "WORD"}, step{Do: "env", Text: "OWN"}, step{Do: "env", Text: "PATH"})
	d.ended(1)
	if got := strings.Join(d.said(), ", "); got != "of the daemon, of the agent, " {
		t.Fatalf("it has %q", got)
	}
}

// Of a keeper that does not start nothing is left but the reason, and of one that never answers not even its process.
func TestABoxThatDoesNotStartIsNone(t *testing.T) {
	t.Parallel()
	root, dir := shortDir(t), traced(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if b, err := Make(ctx, root, "a1", "s1", os.Args[0], "orders", "nowhere"); err == nil || !strings.Contains(err.Error(), "nowhere") || ctx.Err() != nil {
		t.Errorf("Make = %v, %v", b, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	go func() {
		soon(t, "its process", func() bool { return living(t, dir) == 1 })
		cancel()
	}()
	if b, err := Make(ctx, root, "a1", "s1", os.Args[0], "child", dir); !errors.Is(err, context.Canceled) {
		t.Errorf("Make = %v, %v", b, err)
	}
	soon(t, "the end of its process", func() bool { return living(t, dir) == 0 })
	if es, err := os.ReadDir(root); err != nil || len(es) > 0 {
		t.Errorf("left: %v, %v", es, err)
	}
}

// The address of a socket has room for about 100 letters, and a folder can have a longer name.
func TestABoxInADeepFolder(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), strings.Repeat("d", 100))
	b, err := Make(t.Context(), root, "a1", "s1", os.Args[0], "keep")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.End)
	d := connect(t, b, 0)
	d.start("s1.p1", nil)
	d.did("start:s1.p1")
	killKeeper(t, b)
	b.End()
	if err := errors.Join(b.Remove(), stat(root, "")); err != nil {
		t.Error(err)
	}
	if _, err := os.Lstat(b.Socket); err == nil {
		t.Error("its socket is left")
	}
}

// A daemon may end while it makes a box, or before it made the first one.
func TestHalfABoxIsOneToo(t *testing.T) {
	t.Parallel()
	root := shortDir(t)
	if all, err := Boxes(filepath.Join(root, "none")); err != nil || len(all) > 0 {
		t.Fatalf("Boxes = %v, %v", all, err)
	}
	if err := os.Mkdir(filepath.Join(root, "b_half"), 0o700); err != nil {
		t.Fatal(err)
	}
	all, err := Boxes(root)
	if err != nil || len(all) != 1 {
		t.Fatalf("Boxes = %v, %v", all, err)
	}
	if _, err := all[0].Open(t.Context(), 0); !errors.Is(err, ErrGone) {
		t.Fatalf("Open = %v", err)
	}
	all[0].End()
	if err := all[0].Remove(); err != nil {
		t.Fatal(err)
	}
	if es, err := os.ReadDir(root); err != nil || len(es) > 0 {
		t.Fatalf("left: %v, %v", es, err)
	}
}

// beDaemon makes a box, has its program begin with something, and is there until it is ended.
func beDaemon(root, dir string) error {
	b, err := Make(context.Background(), root, "a1", ids.New("s"), os.Args[0], "keep")
	if err != nil {
		return err
	}
	l, err := b.Open(context.Background(), 0)
	if err != nil {
		return err
	}
	p := b.Stay + ".p1"
	l.Order(agent.Order{ID: "start:" + p, Do: agent.Start, Program: p, Harness: "fake"}, &Opening{Cwd: dir})
	l.Order(agent.Order{ID: "turn:1", Do: agent.Send, Program: p, Text: script(
		step{Do: "here", Text: dir}, say("one"), step{Do: "call", Text: "do"}, say("two"))}, nil)
	for h := range l.Heard() {
		if slices.ContainsFunc(h.Records, func(r agent.Record) bool { return r.Call != nil }) {
			if err := os.WriteFile(filepath.Join(dir, "called"), nil, 0o600); err != nil {
				return err
			}
		}
	}
	return l.Err()
}

// goesOn hears a box whose daemon is gone, and answers what its program waits for.
func goesOn(t *testing.T, root, dir string) {
	t.Helper()
	all, err := Boxes(root)
	if err != nil || len(all) != 1 {
		t.Fatalf("Boxes = %v, %v", all, err)
	}
	b := all[0]
	t.Cleanup(b.End)
	if !b.Alive() {
		t.Fatalf("the keeper is gone with its daemon:\n%s", b.Said())
	}
	if n := living(t, dir); n != 1 {
		t.Fatalf("%d programs", n)
	}
	d := connect(t, b, 0)
	c := d.until("the call", func(r *agent.Record) bool { return r.Call != nil }).Call
	d.l.Order(agent.Order{ID: "reply:" + c.ID, Do: agent.Reply, Program: b.Stay + ".p1", Call: c.ID, Answer: agent.Answer{Text: "done"}}, nil)
	d.ended(1)
	if got := strings.Join(d.said(), ", "); got != "one, call: done, two" {
		t.Fatalf("it said %q", got)
	}
}
