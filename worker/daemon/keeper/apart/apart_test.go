package apart

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness/procgroup"
)

const roleVar, dirVar, idVar, plainVar = "APART_ROLE", "APART_DIR", "APART_ID", "APART_PLAIN"

// TestMain lets the test binary stand in for every process: who starts one apart, that one, and what it starts. None
// lives longer than a minute.
func TestMain(m *testing.M) {
	dir := os.Getenv(dirVar)
	if plain := os.Getenv(plainVar); plain != "" {
		without(plain)
	}
	switch os.Getenv(roleVar) {
	case "":
		os.Exit(m.Run())
	case "starter":
		if err := startDen(dir); err != nil {
			panic(err)
		}
		note(dir, "started", nil)
	case "den":
		go den(dir)
	case "program":
		program(dir)
	case "between":
		// It is gone when somebody looks for the parent of what it started, but not before that one was seen.
		cmd := as("leaf", dir)
		if err := detached(cmd); err != nil {
			panic(err)
		}
		seen := func(m Mark) bool {
			is := func(p Proc) bool { return p.PID == cmd.Process.Pid }
			return m.Scope != "" || runtime.GOOS == "windows" || slices.ContainsFunc(m.Kin, is)
		}
		for n := 0; !seen(marked(filepath.Dir(dir))) && n < 1000; n++ {
			time.Sleep(20 * time.Millisecond)
		}
		return
	case "leaf":
		note(dir, "pid-"+strconv.Itoa(os.Getpid()), nil)
	case "brief":
		note(dir, "pid-"+strconv.Itoa(os.Getpid()), nil)
		time.Sleep(2 * time.Second)
		return
	case "starts":
		// As fast as it can, but never more than that at once.
		room := make(chan struct{}, 100)
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); {
			room <- struct{}{}
			cmd := as("brief", dir)
			if err := detached(cmd); err != nil {
				panic(err)
			}
			go func() { _ = cmd.Wait(); <-room }()
		}
	case "chain":
		note(dir, "pid-"+strconv.Itoa(os.Getpid()), nil)
		if len(noted(dir)) < 5 {
			if err := as("chain", dir).Start(); err != nil {
				panic(err)
			}
		}
	}
	time.Sleep(time.Minute)
}

func as(role, dir string) *exec.Cmd {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), roleVar+"="+role, dirVar+"="+dir)
	return cmd
}

func startDen(dir string) error {
	out, err := os.Create(filepath.Join(dir, "log"))
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	if err := os.Setenv(roleVar, "den"); err != nil {
		return err
	}
	return Start(context.Background(), os.Getenv(idVar), []string{os.Args[0]}, out, func() bool { return has(dir, "mark") })
}

// den has one program after another. A file in the folder of each says how it has to end.
func den(dir string) {
	d, err := Here(os.Getenv(idVar))
	if err != nil {
		panic(err)
	}
	mark := d.Mark()
	for n := 1; ; n++ {
		g, err := d.Group("p" + strconv.Itoa(n))
		if err != nil {
			panic(err)
		}
		mine := filepath.Join(dir, strconv.Itoa(n))
		_ = os.Mkdir(mine, 0o700)
		cmd := as("program", mine)
		procgroup.OwnIn(cmd, g.File())
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		over := make(chan struct{})
		go func() { _ = cmd.Wait(); close(over) }()
		note(dir, "mark", mark)
		for !has(mine, "end") && !has(mine, "leave") {
			if g.Look() {
				mark.Kin = g.Kin()
				note(dir, "mark", mark)
			}
			time.Sleep(20 * time.Millisecond)
		}
		if has(mine, "leave") {
			_ = procgroup.Kill(cmd)
			g.Leave()
		} else {
			g.End()
		}
		<-over
		note(mine, "over", nil)
	}
}

// program starts what agents start: a child, one in a session of its own, and one whose parent is gone.
func program(dir string) {
	if err := as("leaf", dir).Start(); err != nil {
		panic(err)
	}
	for _, role := range []string{"leaf", "between"} {
		if err := detached(as(role, dir)); err != nil {
			panic(err)
		}
	}
	note(dir, "pid-"+strconv.Itoa(os.Getpid()), nil)
}

func has(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func note(dir, name string, v any) {
	b, _ := json.Marshal(v)
	tmp := filepath.Join(dir, "."+name+strconv.Itoa(os.Getpid()))
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		panic(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		panic(err)
	}
}

func marked(dir string) (m Mark) {
	b, _ := os.ReadFile(filepath.Join(dir, "mark"))
	_ = json.Unmarshal(b, &m)
	return m
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not in time: %s", what)
		}
	}
}

// pids are those of a program and of the three that it started, once all are there and were seen.
func pids(t *testing.T, dir string) (all []int) {
	t.Helper()
	until(t, "a program with what it starts", func() bool { all = noted(dir); return len(all) == 4 })
	time.Sleep(500 * time.Millisecond)
	return all
}

func noted(dir string) (all []int) {
	names, _ := filepath.Glob(filepath.Join(dir, "pid-*"))
	for _, n := range names {
		pid, _ := strconv.Atoi(filepath.Base(n)[len("pid-"):])
		all = append(all, pid)
	}
	return all
}

func living(all []int) (some []int) {
	return slices.DeleteFunc(slices.Clone(all), func(pid int) bool { return !alive(pid) })
}

func TestNothingIsLeftOfWhatWasStartedApart(t *testing.T) {
	t.Parallel()
	kinds := map[string]string{"as here": ""}
	if runtime.GOOS == "linux" {
		kinds["without systemd"], kinds["where systemd fails"] = "none", "false"
	}
	for name, plain := range kinds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, id := t.TempDir(), strconv.FormatInt(time.Now().UnixNano(), 36)
			starter := as("starter", dir)
			starter.Env = append(starter.Env, idVar+"="+id, plainVar+"="+plain)
			starter.Stderr = os.Stderr
			if err := starter.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = starter.Process.Kill() })
			until(t, "the start", func() bool { return has(dir, "started") })
			m := marked(dir)
			t.Cleanup(func() { m := marked(dir); m.End(id) })
			if t.Logf("it is in %q", m.Scope); (m.Scope != "") != (plain == "" && scopes()) || !leads(m.PID) {
				t.Fatal("it has to be in a scope where there are any, and in a session of its own")
			}

			// Whoever started it is gone, and it goes on.
			_ = starter.Process.Kill()
			_ = starter.Wait()
			first := pids(t, filepath.Join(dir, "1"))
			if some := living(first); len(some) != 4 {
				t.Fatalf("of %v only %v live", first, some)
			}

			// A program ends with all that it started, and the next one starts.
			note(filepath.Join(dir, "1"), "end", nil)
			until(t, "the end of the first program", func() bool { return has(filepath.Join(dir, "1"), "over") })
			if some := living(first); len(some) > 0 || m.Scope != "" && has(m.Scope, "p1") {
				t.Fatalf("left of the first program: %v, or its control group", some)
			}
			second := pids(t, filepath.Join(dir, "2"))

			// What a program leaves behind on purpose goes on, where a system allows that.
			note(filepath.Join(dir, "2"), "leave", nil)
			until(t, "the end of the second program", func() bool { return has(filepath.Join(dir, "2"), "over") })
			if some := living(second); runtime.GOOS != "windows" && len(some) != 2 {
				t.Fatalf("of %v there are %v, and two have a session of their own", second, some)
			}

			// The process itself is killed, and only its mark says what else there is.
			third := pids(t, filepath.Join(dir, "3"))
			m = marked(dir)
			if p, err := os.FindProcess(m.PID); err == nil {
				_ = p.Kill()
			}
			until(t, "its end", func() bool { return !alive(m.PID) })
			m.End(id)
			if runtime.GOOS == "windows" {
				// The system itself ends what is left there, a moment after the process that had it.
				until(t, "the end of the third program", func() bool { return len(living(third)) == 0 })
			}
			if some := living(third); len(some) > 0 {
				t.Fatalf("left of the third program: %v", some)
			}
		})
	}
}

// noID is the id of no process. A small one has somebody on macOS, where they are counted: 1 is that of the process that
// started all others.
const noID = math.MaxInt64

// leaf is a process that does nothing.
func leaf(t *testing.T) (pid int) {
	t.Helper()
	cmd := as("leaf", t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	return cmd.Process.Pid
}

func TestAMarkIsForOneProcess(t *testing.T) {
	t.Parallel()
	pid := leaf(t)
	another := Proc{PID: pid, ID: noID}
	for _, m := range []Mark{{Proc: another}, {Kin: []Proc{another}}} {
		if m.End("one"); !alive(pid) {
			t.Fatalf("%+v ended a process that only has the same number", m)
		}
	}
	m := Mark{Proc: self(pid)}
	m.End("one")
	until(t, "the end of the process with the mark", func() bool { return !alive(pid) })
}

func TestAFileIsLockedByOneProcess(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "lock")
	f, err := Lock(path)
	if err != nil || f == nil {
		t.Fatalf("Lock = %v, %v", f, err)
	}
	if again, err := Lock(path); err != nil || again != nil {
		t.Fatalf("a file that is locked: %v, %v", again, err)
	}
	_ = f.Close()
	// A process that another test starts right now has everything that is open here, for a moment.
	until(t, "a file that was let go", func() bool {
		again, err := Lock(path)
		if err != nil {
			t.Fatal(err)
		}
		if again != nil {
			_ = again.Close()
		}
		return again != nil
	})
}

func TestABootHasAName(t *testing.T) {
	t.Parallel()
	if a, b := Boot(), Boot(); a == "" || a != b {
		t.Fatalf("%q, then %q", a, b)
	}
}
