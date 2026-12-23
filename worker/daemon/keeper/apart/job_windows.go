package apart

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func wraps(string) [][]string { return [][]string{nil} }

// detached starts it outside the job that this process may be in, where that is allowed, and without a window.
func detached(cmd *exec.Cmd) error {
	flags := uint32(windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags | windows.CREATE_BREAKAWAY_FROM_JOB, HideWindow: true}
	err := cmd.Start()
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		again := exec.Command(cmd.Args[0], cmd.Args[1:]...)
		again.Env, again.Dir, again.Stdin, again.Stdout, again.Stderr = cmd.Env, cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr
		again.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		*cmd = *again
		err = cmd.Start()
	}
	return err
}

// Lock takes a file for as long as this process lives, or until it is closed. Nobody has it when it is nil.
func Lock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	err = windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if err == nil {
		return f, nil
	}
	_ = f.Close()
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
		return nil, nil
	}
	return nil, err
}

// Den is what a process that was started with Start is in: a job, which ends everything in it when this process is gone.
type Den struct{ job windows.Handle }

// Here is the den of this process.
func Here(string) (*Den, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))) //nolint:gosec // the call's own struct
	if err != nil {
		return nil, err
	}
	return &Den{job: job}, windows.AssignProcessToJobObject(job, windows.CurrentProcess())
}

// Mark is how this process is ended by another one, later.
func (*Den) Mark() Mark {
	return Mark{PID: os.Getpid(), Start: started(windows.CurrentProcess())}
}

func started(h windows.Handle) int64 {
	var made, ended, kernel, user windows.Filetime
	_ = windows.GetProcessTimes(h, &made, &ended, &kernel, &user)
	return made.Nanoseconds()
}

// Outside says that whoever is at the other end of a unix socket is there and is not in the den.
func (d *Den) Outside(c net.Conn) bool {
	u, ok := c.(*net.UnixConn)
	if !ok {
		return false
	}
	var pid, n uint32
	if raw, err := u.SyscallConn(); err == nil {
		_ = raw.Control(func(fd uintptr) {
			// SIO_AF_UNIX_GETPEERPID
			const peer = 0x58000100
			_ = windows.WSAIoctl(windows.Handle(fd), peer, nil, 0, (*byte)(unsafe.Pointer(&pid)), uint32(unsafe.Sizeof(pid)), &n, nil, 0) //nolint:gosec // the call's own number
		})
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if pid == 0 || err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	got, _ := windows.WaitForSingleObject(h, 0)
	return got == uint32(windows.WAIT_TIMEOUT) && !slices.Contains((&Group{job: d.job}).pids(), uintptr(pid))
}

// Group is where its programs are, with all that comes from them: one at a time, beside this process.
type Group struct{ job windows.Handle }

// Group makes one.
func (d *Den) Group(string) (*Group, error) { return &Group{job: d.job}, nil }

// File is what the program is started in, or nil.
func (*Group) File() *os.File { return nil }

// Look is called now and then while it runs, and says whether Kin is new.
func (*Group) Look() bool { return false }

// Kin is what has to be written down with the Mark of the den.
func (*Group) Kin() []Proc { return nil }

// End ends everything in it.
func (g *Group) End() {
	for range 500 {
		some := false
		for _, pid := range g.pids() {
			if int(pid) == os.Getpid() {
				continue
			}
			some = true
			if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid)); err == nil {
				_ = windows.TerminateProcess(h, 1)
				_ = windows.CloseHandle(h)
			}
		}
		if !some {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func (g *Group) pids() []uintptr {
	const list, room = 3, 4096 // JobObjectBasicProcessIdList
	var info struct {
		assigned, listed uint32
		ids              [room]uintptr
	}
	_ = windows.QueryInformationJobObject(g.job, list, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), nil) //nolint:gosec // the call's own struct
	return info.ids[:min(info.listed, room)]
}

// Leave leaves what still runs in it to itself. Here nothing does.
func (g *Group) Leave() { g.End() }

// End ends the process that was started with this id, and with it all that it started.
func (m *Mark) End(string) {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(m.PID))
	if err != nil {
		return
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if started(h) == m.Start {
		_ = windows.TerminateProcess(h, 1)
		_, _ = windows.WaitForSingleObject(h, 5000)
	}
}

// Boot is another one each time this computer was started.
func Boot() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Memory Management\PrefetchParameters`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer func() { _ = k.Close() }()
	n, _, _ := k.GetIntegerValue("BootId")
	return "boot-" + strconv.FormatUint(n, 10)
}
