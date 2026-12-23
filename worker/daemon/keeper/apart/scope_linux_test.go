package apart

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// without makes this computer one that has no systemd, or one that does not do what it is told.
func without(what string) {
	systemd = func() []string {
		if what == "none" {
			return nil
		}
		return []string{what}
	}
}

func scopes() bool { return systemd() != nil }

func TestOnlyTheGroupThatWasMadeForItIsEnded(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		groups + "/user.slice/user-1.slice/app.slice/apart-b1.scope": true,
		groups + "/user.slice":                              false,
		groups + "/user.slice/app.slice/apart-b2.scope":     false,
		groups + "/user.slice/app.slice/apart-b1.scope/p1":  false,
		groups + "/user.slice/app.slice/vte-spawn-b1.scope": false,
		"/tmp/apart-b1.scope":                               false,
	} {
		if got := (&Mark{Scope: path}).of("b1"); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
	if (&Mark{Scope: groups + "/apart-.scope"}).of("") {
		t.Error("a mark without an id is for anything")
	}
}

// Before Linux 5.14 the processes of a control group are ended one by one.
func TestAGroupOfAnOlderLinux(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var all []int
	for _, in := range []string{dir, filepath.Join(dir, "p1", "deep")} {
		cmd := as("leaf", t.TempDir())
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// Until somebody asks how it ended, its number is not given to another one.
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		all = append(all, cmd.Process.Pid)
		if err := os.MkdirAll(in, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(in, "cgroup.procs"), []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "cgroup.events"), []byte("populated 1\nfrozen 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "cgroup.kill"), 0o700); err != nil { // so that it cannot be written to
		t.Fatal(err)
	}
	end(dir)
	if some := living(all); len(some) > 0 {
		t.Fatalf("of %v there are %v", all, some)
	}
}

// What a process was starting when it was stopped may take a while to be there, and only as long as that process is there
// does anybody know where it came from.
func TestOneThatWasBeingStartedIsFound(t *testing.T) {
	t.Parallel()
	first, child, looks := leaf(t), leaf(t), 0
	k := family(self(first))
	k.table = func() (map[int]entry, error) {
		if looks++; looks > 1 && looks < 15 {
			return nil, errLook
		}
		t, err := table()
		e := t[child]
		if e.by = (Proc{PID: 1}); looks >= 20 && !t[first].dead {
			e.by = t[first].Proc
		}
		t[child] = e
		return t, err
	}
	if k.end(); alive(first) || alive(child) {
		t.Fatalf("after %d looks: the first one %v, its child %v", looks, alive(first), alive(child))
	}
}
