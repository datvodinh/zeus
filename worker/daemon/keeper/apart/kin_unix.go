//go:build !windows

package apart

import (
	"cmp"
	"maps"
	"os"
	"slices"
	"sync"
	"syscall"
	"time"
)

// entry is a line of the process table: a process, and who started it, as far as the system says that.
type entry struct {
	Proc
	by   Proc
	dead bool // nobody asked yet how it ended
}

// kin is what a process has started and what those have, also when the one in between is gone by now. It is known from
// a look at the process table now and then, so a process whose parent came and went between two looks is missed.
type kin struct {
	table func() (map[int]entry, error)

	mu    sync.Mutex
	known map[int64]Proc // those that the last look saw living, by id
	held  map[int64]bool // those that hold has stopped
	// met has the names of each that was there, with the look that saw it last. Who started a process may be gone when it
	// is found.
	met   map[Proc]int
	looks int
}

// family is some processes, there or not, with all that comes from them.
func family(some ...Proc) *kin {
	k := &kin{table: table, met: map[Proc]int{}, held: map[int64]bool{}}
	for _, p := range some {
		k.meet(p)
	}
	return k
}

// children is all that comes from this process, without itself.
func children() *kin { return family(self(os.Getpid())) }

// names are what tells a process from all others that ever were, each alone. Nobody has the name 0.
func (p Proc) names(yield func(Proc) bool) {
	if p.ID == 0 || yield(Proc{ID: p.ID}) {
		if p.Program != 0 {
			yield(Proc{Program: p.Program})
		}
	}
}

func (k *kin) meet(p Proc) {
	for name := range p.names {
		k.met[name] = k.looks
	}
}

func (k *kin) has(p Proc) bool {
	for name := range p.names {
		if _, ok := k.met[name]; ok {
			return true
		}
	}
	return false
}

// look says whether there is anybody new, or one that runs another program now.
func (k *kin) look() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	news, _ := k.scan()
	return news
}

// scan fails when the process table cannot be read, and then nobody is taken for gone.
func (k *kin) scan() (news bool, err error) {
	t, err := k.table()
	if err != nil {
		return false, err
	}
	k.looks++
	// Everybody comes from the computer's first process, so nobody is kin for that, whatever was written down.
	for pid := range 2 {
		if pid == os.Getpid() {
			continue
		}
		for name := range t[pid].names {
			delete(k.met, name)
		}
	}
	is := func(e entry) bool { return k.has(Proc{ID: e.ID}) }
	for _, e := range t {
		if is(e) {
			k.meet(e.Proc)
		}
	}
	for more := true; more; {
		more = false
		for _, e := range t {
			// Also one that is dead: what it has started may live.
			if !is(e) && k.has(e.by) {
				k.meet(e.Proc)
				more = true
			}
		}
	}
	before := k.known
	k.known = map[int64]Proc{}
	for _, e := range t {
		if is(e) && !e.dead && e.ours() {
			k.known[e.ID] = e.Proc
			news = news || before[e.ID] != e.Proc
		}
	}
	// What one that is gone has started was found long ago.
	maps.DeleteFunc(k.met, func(_ Proc, seen int) bool { return seen < k.looks-100 })
	return news, nil
}

func (k *kin) list() []Proc {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.SortedFunc(maps.Values(k.known), func(a, b Proc) int { return cmp.Compare(a.PID, b.PID) })
}

// end ends them, and returns when they are gone. One that starts while a look is taken may not be in it, so two in a row
// have to find nobody.
func (k *kin) end() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for nobody, looks := 0, 0; nobody < 2 && looks < 200; looks++ {
		if _, err := k.scan(); err == nil && len(k.known) == 0 {
			nobody++
			continue
		}
		nobody = 0
		k.hold()
		for _, p := range k.known {
			_ = syscall.Kill(p.PID, syscall.SIGKILL)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// outside says that a process is there and does not come from this one. One that does and whose parent has ended is not
// told from others.
func outside(pid int) bool {
	if pid <= 0 {
		return false // nobody knows who that was; on macOS the kernel itself has the number 0
	}
	t, _ := table()
	for range len(t) {
		e, ok := t[pid]
		if !ok || e.dead || pid == os.Getpid() {
			return false
		}
		if pid = e.by.PID; pid <= 1 {
			return true
		}
	}
	return false
}

// ours is false for what is never ended: the first process of the computer, and this one.
func (p Proc) ours() bool { return p.PID > 1 && p.PID != os.Getpid() }

// self is a process that is there now.
func self(pid int) Proc {
	for range 200 {
		if t, err := table(); err == nil {
			return t[pid].Proc
		}
		time.Sleep(5 * time.Millisecond)
	}
	return Proc{}
}

// end is Mark.End where there is no control group: the process, what it knew to come from it, and what those have.
func (m *Mark) end() { family(append(m.Kin, m.Proc)...).end() }
