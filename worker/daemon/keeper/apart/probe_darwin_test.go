package apart

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

// Temporary: what macOS does, asked on GitHub's Mac. It goes before the pull request.

func init() {
	what := os.Getenv("PROBE")
	if what == "" {
		return
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		switch what {
		case "look":
			t, err := table()
			fmt.Println(len(t), err)
		case "list":
			t, err := unix.SysctlKinfoProcSlice("kern.proc.all")
			fmt.Println(len(t), err)
		case "signal":
			var pid, sig int
			_, _ = fmt.Sscan(in.Text(), &pid, &sig)
			fmt.Println(syscall.Kill(pid, syscall.Signal(sig)))
		}
	}
	os.Exit(0)
}

type helper struct {
	in  io.Writer
	out chan string
}

func helps(t *testing.T, what string) *helper {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "PROBE="+what)
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	h := &helper{in: in, out: make(chan string, 100)}
	go func() {
		for s := bufio.NewScanner(out); s.Scan(); {
			h.out <- s.Text()
		}
	}()
	return h
}

func (h *helper) ask(what string, wait time.Duration) (string, bool) {
	_, _ = fmt.Fprintln(h.in, what)
	return h.answer(wait)
}

func (h *helper) answer(wait time.Duration) (string, bool) {
	select {
	case s := <-h.out:
		return s, true
	case <-time.After(wait):
		return "", false
	}
}

// tell says it on the commit too: the log of a job that hangs is lost.
func tell(t *testing.T, state, format string, a ...any) {
	text := fmt.Sprintf(format, a...)
	t.Log(text)
	token, sha := os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_SHA")
	if token == "" {
		return
	}
	body, _ := json.Marshal(map[string]string{"state": state, "context": "probe/" + strconv.FormatInt(time.Now().UnixMilli()%1e8, 10), "description": text[:min(len(text), 139)]})
	r, _ := http.NewRequest(http.MethodPost, "https://api.github.com/repos/"+os.Getenv("GITHUB_REPOSITORY")+"/statuses/"+sha, bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+token)
	if res, err := http.DefaultClient.Do(r); err != nil {
		t.Log(err)
	} else {
		t.Log(res.Status)
		_ = res.Body.Close()
	}
}

func TestProbeStopInExec(t *testing.T) {
	if os.Getenv("PROBE_STOP") == "" {
		t.Skip()
	}
	dir := t.TempDir()
	src, bin := filepath.Join(dir, "e.c"), filepath.Join(dir, "e")
	_ = os.WriteFile(src, []byte("#include <unistd.h>\nint main(int c, char **v) { execv(v[0], v); return 1; }\n"), 0o600)
	if out, err := exec.Command("cc", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	look, list, signal := helps(t, "look"), helps(t, "list"), helps(t, "signal")
	e := exec.Command(bin)
	if err := e.Start(); err != nil {
		t.Fatal(err)
	}
	pid := e.Process.Pid
	stop, cont, kill := fmt.Sprint(pid, " ", int(syscall.SIGSTOP)), fmt.Sprint(pid, " ", int(syscall.SIGCONT)), fmt.Sprint(pid, " ", int(syscall.SIGKILL))
	tell(t, "success", "a program that only starts itself again: %d", pid)
	slow := time.Duration(0)
	for n, begin := 1, time.Now(); time.Since(begin) < 90*time.Second; n++ {
		if s, ok := signal.ask(stop, 5*time.Second); !ok {
			tell(t, "failure", "stop number %d did not come back in 5 s", n)
			return
		} else if s != "<nil>" {
			t.Fatal(s)
		}
		at := time.Now()
		if s, ok := list.ask("", 5*time.Second); !ok {
			tell(t, "failure", "after stop number %d (%v) kern.proc.all does not answer in 5 s", n, time.Since(begin).Round(time.Millisecond))
			_, ok := look.ask("", 5*time.Second)
			tell(t, "failure", "another process that looks gets an answer: %v", ok)
			_, ok = signal.ask(cont, 5*time.Second)
			tell(t, "failure", "SIGCONT comes back: %v", ok)
			_, ok = list.answer(5 * time.Second)
			tell(t, "failure", "after it the first look comes back: %v", ok)
			other := helps(t, "signal")
			_, ok = other.ask(kill, 5*time.Second)
			tell(t, "failure", "SIGKILL comes back: %v", ok)
			_, ok = list.answer(5 * time.Second)
			tell(t, "failure", "after it the first look comes back: %v", ok)
			return
		} else if strings.HasSuffix(s, "<nil>") {
			slow = max(slow, time.Since(at))
		}
		if _, ok := signal.ask(cont, 5*time.Second); !ok {
			tell(t, "failure", "SIGCONT number %d did not come back", n)
			return
		}
		time.Sleep(time.Duration(n%17) * 100 * time.Microsecond)
		if n%2000 == 0 {
			tell(t, "success", "%d stops, the slowest look %v", n, slow)
		}
	}
	tell(t, "success", "no look was ever kept waiting for good, the slowest took %v", slow)
	_ = e.Process.Kill()
}

func TestProbeWhatMacOSSays(t *testing.T) {
	out, _ := exec.Command("sh", "-c", "sw_vers; uname -m; sysctl kern.maxproc kern.maxprocperuid hw.ncpu hw.memsize; id").CombinedOutput()
	t.Logf("%s", out)
	ps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		t.Fatal(err)
	}
	f, err := pidinfo()
	if err != nil {
		t.Fatal(err)
	}
	fails := map[string]int{}
	for _, p := range ps {
		who := identity{}
		size := unsafe.Sizeof(who)
		n, _, errno := purego.SyscallN(f, uintptr(p.Proc.P_pid), 17, 1, uintptr(unsafe.Pointer(&who)), size)
		if n != size {
			fails[fmt.Sprintf("%d %v", int32(n), syscall.Errno(errno))]++
			t.Logf("pid %d uid %d: %d %v", p.Proc.P_pid, p.Eproc.Ucred.Uid, int32(n), syscall.Errno(errno))
		} else if p.Proc.P_pid < 2 {
			t.Logf("pid %d: %+v", p.Proc.P_pid, who)
		}
	}
	t.Logf("%d processes, that fail: %v", len(ps), fails)
	at := time.Now()
	for range 100 {
		if _, err := table(); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("a table takes %v", time.Since(at)/100)
	at = time.Now()
	for range 100 {
		_, _ = unix.SysctlKinfoProcSlice("kern.proc.all")
	}
	t.Logf("of that the list %v", time.Since(at)/100)

	// The one that is alone runs another program 300 ms after its parent ended.
	cmd := exec.Command("sh", "-c", "(sleep 0.6; exec sleep 5) & echo $!; sleep 0.3")
	pipe, _ := cmd.StdoutPipe()
	_ = cmd.Start()
	line, _ := bufio.NewReader(pipe).ReadString('\n')
	pid, _ := strconv.Atoi(strings.TrimSpace(line))
	show := func(when string) {
		tab, _ := table()
		t.Logf("%s: sh %+v\n   its child %+v", when, tab[cmd.Process.Pid], tab[pid])
	}
	show("both there")
	time.Sleep(400 * time.Millisecond)
	show("sh is dead")
	_ = cmd.Wait()
	show("sh is gone")
	time.Sleep(400 * time.Millisecond)
	show("the child runs another program")
	_ = syscall.Kill(pid, syscall.SIGKILL)
}
