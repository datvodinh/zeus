package apart

import (
	"net"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

func wraps(string) [][]string { return [][]string{nil} }

// Den is what a process that was started with Start is in.
type Den struct{}

// Here is the den of this process.
func Here(string) (*Den, error) { return &Den{}, nil }

// Mark is how this process is ended by another one, later.
func (*Den) Mark() Mark { return Mark{Proc: self(os.Getpid())} }

// Outside says that whoever is at the other end of a unix socket is there and is not in the den.
func (*Den) Outside(c net.Conn) bool {
	return outside(peer(c, func(fd int) (int, error) { return unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID) }))
}

// Group is where one of its programs is, with all that comes from it.
type Group struct{ kin *kin }

// Group makes one.
func (*Den) Group(string) (*Group, error) { return &Group{kin: children()}, nil }

// File is what the program is started in, or nil.
func (*Group) File() *os.File { return nil }

// Look is called now and then while it runs, and says whether Kin is new.
func (g *Group) Look() bool { return g.kin.look() }

// Kin is what has to be written down with the Mark of the den.
func (g *Group) Kin() []Proc { return g.kin.list() }

// End ends everything in it.
func (g *Group) End() { g.kin.end() }

// Leave leaves what still runs in it to itself.
func (*Group) Leave() {}

// End ends the process that was started with this id, and all that it started.
func (m *Mark) End(string) { m.end() }

// hold stops nobody here. One that is stopped while it goes over to another program (exec) keeps everybody waiting who
// asks the system about processes, for good. There is no need either: the system tells who started one that is alone.
func (*kin) hold() {}

// identity is struct proc_uniqidentifierinfo. No two processes ever have the same id, and each program that one runs has
// a version of its own. by is the id of the parent, or launchd's once the process runs another program without a parent;
// byVersion is that of whoever really started it, or 0 on an older macOS.
type identity struct {
	_                  [16]byte
	id, by             uint64
	version, byVersion int32
	_                  [2]uint64
}

var pidinfo = sync.OnceValues(func() (uintptr, error) { return purego.Dlsym(purego.RTLD_DEFAULT, "proc_pidinfo") })

func table() (map[int]entry, error) {
	ps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	f, err := pidinfo()
	if err != nil {
		return nil, err
	}
	t := make(map[int]entry, len(ps))
	for k := range ps {
		p, who := &ps[k], identity{}
		// The second number says that one that is dead will do too.
		const identify, zombies = 17, 1 // PROC_PIDUNIQIDENTIFIERINFO
		const dead = 5                  // SZOMB
		size := unsafe.Sizeof(who)
		n, _, errno := purego.SyscallN(f, uintptr(p.Proc.P_pid), identify, zombies, uintptr(unsafe.Pointer(&who)), size) //nolint:gosec // the call's own struct
		if int32(n) != int32(size) && errno == uintptr(unix.ESRCH) {
			continue // it ended in between
		}
		pid := int(p.Proc.P_pid)
		t[pid] = entry{
			PID: pid, ID: int64(who.id), Program: int64(who.version),
			by:   Proc{PID: int(p.Eproc.Ppid), ID: int64(who.by), Program: int64(who.byVersion)},
			dead: p.Proc.P_stat == dead,
		}
	}
	return t, nil
}

// Boot is another one each time this computer was started.
func Boot() string {
	s, _ := unix.Sysctl("kern.bootsessionuuid")
	return s
}
