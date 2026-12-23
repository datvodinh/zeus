//go:build !windows

package apart

import (
	"maps"
	"os"
	"slices"
	"sync"
	"syscall"
	"time"
)

// entry is a line of the process table.
type entry struct {
	parent int
	start  int64
	dead   bool // nobody asked yet how it ended
}

// kin is what a process has started and what those have, also when the one in between is gone by now. It is known from
// a look at the process table now and then, so a process whose parent came and went between two looks is missed.
type kin struct {
	of int

	mu    sync.Mutex
	known map[Proc]bool
}

func family(of int, known ...Proc) *kin {
	k := &kin{of: of, known: map[Proc]bool{}}
	for _, p := range known {
		if p.ours() {
			k.known[p] = true
		}
	}
	return k
}

// look says whether there is anything new.
func (k *kin) look() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.scan()
}

func (k *kin) scan() (news bool) {
	t := table()
	for p := range k.known {
		if e, ok := t[p.PID]; !ok || e.dead || e.start != p.Start {
			delete(k.known, p)
			news = true
		}
	}
	for more := true; more; {
		more = false
		for pid, e := range t {
			p := Proc{PID: pid, Start: e.start}
			if e.dead || !p.ours() || k.known[p] || e.parent != k.of && !k.known[Proc{PID: e.parent, Start: t[e.parent].start}] {
				continue
			}
			k.known[p] = true
			more, news = true, true
		}
	}
	return news
}

func (k *kin) list() []Proc {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.SortedFunc(maps.Keys(k.known), func(a, b Proc) int { return a.PID - b.PID })
}

// hold stops them all, for the moment: one that runs could start another while they are ended. What it asked the system
// for before that still comes, on macOS a while after the signal, and that can be one more process. So it takes ten looks
// in a row that find nobody new.
func (k *kin) hold() {
	held := map[Proc]bool{}
	for calm, looks := 0, 0; calm < 10 && looks < 200; calm, looks = calm+1, looks+1 {
		if k.scan(); len(k.known) == 0 {
			return
		}
		for p := range k.known {
			if !held[p] {
				_ = syscall.Kill(p.PID, syscall.SIGSTOP)
				held[p], calm = true, 0
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// end ends them, and returns when they are gone.
func (k *kin) end() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.hold()
	for range 100 {
		for p := range k.known {
			_ = syscall.Kill(p.PID, syscall.SIGKILL)
		}
		if k.scan(); len(k.known) == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// outside says that a process is there and does not come from this one. One that does and whose parent has ended is not
// told from others.
func outside(pid int) bool {
	if pid <= 0 {
		return false // nobody knows who that was; on macOS the kernel itself has the number 0
	}
	t := table()
	for range len(t) {
		e, ok := t[pid]
		if !ok || e.dead || pid == os.Getpid() {
			return false
		}
		if pid = e.parent; pid <= 1 {
			return true
		}
	}
	return false
}

// ours is false for what is never ended: the first process of the computer, and this one.
func (p Proc) ours() bool { return p.PID > 1 && p.PID != os.Getpid() }

func self(pid int) Proc { return Proc{PID: pid, Start: table()[pid].start} }

// end is Mark.End where there is no control group: the process, what it knew to come from it, and what those have.
func (m *Mark) end() { family(nobody, append(m.Kin, m.Proc)...).end() }

const nobody = -1
