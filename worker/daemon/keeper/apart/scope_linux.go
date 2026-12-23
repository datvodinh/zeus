package apart

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const groups = "/sys/fs/cgroup"

// scope is the name of the systemd unit a process is started in. Nothing else is ever ended as a whole.
func scope(id string) string { return "apart-" + id + ".scope" }

// systemd is the command that starts another one in a scope of its own, or nil where that does not work.
var systemd = sync.OnceValue(func() []string {
	argv := []string{"systemd-run", "--scope", "--quiet", "--collect", "-p", "Delegate=yes"}
	if os.Getuid() != 0 {
		argv = append(argv, "--user")
	}
	// A program that needs too much memory is ended alone. An older systemd does not know that for a scope.
	for _, argv := range [][]string{slices.Concat(argv, []string{"-p", "OOMPolicy=continue"}), argv} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := exec.CommandContext(ctx, argv[0], append(argv[1:len(argv):len(argv)], "true")...).Run()
		cancel()
		if err == nil {
			return argv
		}
	}
	return nil
})

func wraps(id string) [][]string {
	if argv := systemd(); argv != nil {
		return [][]string{append(slices.Clip(argv), "--unit="+scope(id)), nil}
	}
	return [][]string{nil}
}

// Den is what a process that was started with Start is in.
type Den struct {
	id, dir string // of its control group
}

// Here is the den of this process.
func Here(id string) (*Den, error) {
	d := &Den{id: id}
	b, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return d, nil //nolint:nilerr // a kernel without control groups
	}
	for line := range strings.Lines(string(b)) {
		if p, ok := strings.CutPrefix(strings.TrimSpace(line), "0::"); ok && filepath.Base(p) == scope(id) {
			d.dir = filepath.Join(groups, p)
		}
	}
	if d.dir != "" && !d.works() {
		d.dir = ""
	}
	return d, nil
}

// works tries it: a container may not let a process be started in a group.
func (d *Den) works() bool {
	g, err := d.Group("try")
	if err != nil {
		return false
	}
	defer g.Leave()
	cmd := exec.Command("true")
	cmd.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(g.f.Fd())}
	return cmd.Run() == nil
}

// Mark is how this process is ended by another one, later.
func (d *Den) Mark() Mark { return Mark{Proc: self(os.Getpid()), Scope: d.dir} }

// Outside says that whoever is at the other end of a unix socket is there and is not in the den.
func (d *Den) Outside(c net.Conn) bool {
	pid := peer(c, func(fd int) (int, error) {
		cred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
		if err != nil {
			return 0, err
		}
		return int(cred.Pid), nil
	})
	if d.dir == "" {
		return outside(pid)
	}
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	return err == nil && !strings.Contains(string(b), "/"+scope(d.id))
}

// Group is where one of its programs is, with all that comes from it.
type Group struct {
	dir string
	f   *os.File
	kin *kin
}

// Group makes one.
func (d *Den) Group(name string) (*Group, error) {
	if d.dir == "" {
		return &Group{kin: children()}, nil
	}
	g := &Group{dir: filepath.Join(d.dir, name)}
	err := os.Mkdir(g.dir, 0o700)
	if err == nil {
		g.f, err = os.Open(g.dir)
	}
	return g, err
}

// File is what the program is started in, or nil.
func (g *Group) File() *os.File { return g.f }

// Look is called now and then while it runs, and says whether Kin is new.
func (g *Group) Look() bool { return g.kin != nil && g.kin.look() }

// Kin is what has to be written down with the Mark of the den.
func (g *Group) Kin() []Proc {
	if g.kin == nil {
		return nil
	}
	return g.kin.list()
}

// End ends everything in it.
func (g *Group) End() {
	if g.kin != nil {
		g.kin.end()
		return
	}
	end(g.dir)
	g.Leave()
}

// Leave leaves what still runs in it to itself.
func (g *Group) Leave() {
	if g.kin == nil {
		_ = g.f.Close()
		_ = os.Remove(g.dir)
	}
}

// End ends the process that was started with this id, and all that it started.
func (m *Mark) End(id string) {
	switch {
	case m.Scope == "":
		m.end()
	case m.of(id):
		end(m.Scope)
	}
}

// of says that the control group is the one that Start made. Any other holds what is not ours to end.
func (m *Mark) of(id string) bool {
	return id != "" && strings.HasPrefix(m.Scope, groups+"/") && filepath.Base(m.Scope) == scope(id)
}

// end ends everything in a control group, and waits until it is gone.
func end(dir string) {
	for range 500 {
		b, err := os.ReadFile(filepath.Join(dir, "cgroup.events"))
		if err != nil || bytes.Contains(b, []byte("populated 0")) {
			return
		}
		if os.WriteFile(filepath.Join(dir, "cgroup.kill"), []byte("1"), 0) != nil {
			// Before Linux 5.14.
			each(dir, func(pid int) { _ = syscall.Kill(pid, syscall.SIGKILL) })
		}
		time.Sleep(time.Millisecond)
	}
}

func each(dir string, do func(pid int)) {
	_ = filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil //nolint:nilerr // it is gone, or a file
		}
		b, _ := os.ReadFile(filepath.Join(path, "cgroup.procs"))
		for f := range strings.FieldsSeq(string(b)) {
			if pid, err := strconv.Atoi(f); err == nil {
				do(pid)
			}
		}
		return nil
	})
}

func table() (map[int]entry, error) {
	es, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	t := make(map[int]entry, len(es))
	for _, e := range es {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ESRCH), errors.Is(err, fs.ErrPermission):
			continue // it ended in between, or it is none of our business
		case err != nil:
			return nil, err
		}
		// The name, in brackets, may have anything in it.
		f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
		if len(f) < 20 {
			continue
		}
		parent, _ := strconv.Atoi(f[1])
		start, _ := strconv.ParseInt(f[19], 10, 64)
		// A number has 22 bits at most, and it is not given to another one within the same hundredth of a second.
		t[pid] = entry{
			PID: pid, ID: start<<22 | int64(pid), by: Proc{PID: parent}, dead: f[0] == "Z" || f[0] == "X",
		}
	}
	for pid, e := range t {
		e.by.ID = t[e.by.PID].ID
		t[pid] = e
	}
	return t, nil
}

// hold stops those that it has not stopped yet: one that runs could start another while they are ended, and nobody says
// who started one that is alone. What it asked the system for before that still comes, and that can be one more process.
// So it takes ten looks in a row that find nobody new.
func (k *kin) hold() {
	for calm, looks := 10, 0; looks < 200; looks++ {
		for id, p := range k.known {
			if !k.held[id] {
				_ = syscall.Kill(p.PID, syscall.SIGSTOP)
				k.held[id], calm = true, 0
			}
		}
		if calm == 10 {
			return
		}
		time.Sleep(5 * time.Millisecond)
		if _, err := k.scan(); err == nil {
			calm++
		}
	}
}

// Boot is another one each time this computer was started.
func Boot() string {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(b))
}
