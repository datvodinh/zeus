package apart

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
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
		} else if p.Proc.P_pid < 2 || who.id < 12 {
			tell(t, "success", "%s has pid %d id %d by %d version %d by %d uid %d", unix.ByteSliceToString(p.Proc.P_comm[:]), p.Proc.P_pid, who.id, who.by, who.version, who.byVersion, p.Eproc.Ucred.Uid)
		}
	}
	tell(t, "success", "%d processes, those that fail: %v", len(ps), fails)
	mine, launchd := 0, 0
	for _, p := range ps {
		if int(p.Eproc.Ucred.Uid) == os.Getuid() {
			if mine++; p.Eproc.Ppid == 1 {
				launchd++
			}
		}
	}
	tell(t, "success", "%d are of this user, %d of these come from launchd", mine, launchd)
	at := time.Now()
	for range 100 {
		if _, err := table(); err != nil {
			t.Fatal(err)
		}
	}
	tell(t, "success", "a table takes %v", time.Since(at)/100)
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
	var said []string
	show := func(when string) {
		tab, _ := table()
		said = append(said, fmt.Sprintf("%s: sh %+v", when, tab[cmd.Process.Pid]), fmt.Sprintf("%s: its child %+v", when, tab[pid]))
	}
	show("both there")
	time.Sleep(400 * time.Millisecond)
	show("sh is dead")
	_ = cmd.Wait()
	show("sh is gone")
	time.Sleep(400 * time.Millisecond)
	show("the child runs another program")
	_ = syscall.Kill(pid, syscall.SIGKILL)
	for _, line := range said {
		tell(t, "success", "%s", line)
	}
}
