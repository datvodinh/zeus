package apart

import (
	"net"
	"os"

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
func (*Den) Group(string) (*Group, error) { return &Group{kin: family(os.Getpid())}, nil }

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

const zombie = 5

func table() map[int]entry {
	t := map[int]entry{}
	ps, _ := unix.SysctlKinfoProcSlice("kern.proc.all")
	for k := range ps {
		p := &ps[k]
		t[int(p.Proc.P_pid)] = entry{parent: int(p.Eproc.Ppid), start: p.Proc.P_starttime.Nano(), dead: p.Proc.P_stat == zombie}
	}
	return t
}

// Boot is another one each time this computer was started.
func Boot() string {
	s, _ := unix.Sysctl("kern.bootsessionuuid")
	return s
}
