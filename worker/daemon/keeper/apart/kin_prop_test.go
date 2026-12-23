//go:build !windows

package apart

import (
	"errors"
	"maps"
	"os"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// made is a made-up computer that has few numbers for its processes, and that tells who started one as its system does.
type made struct {
	system   string
	procs    map[int]*someone
	ids, ran int64
	fails    bool
}

const linux, mac, oldMac = "Linux", "macOS", "an older macOS"

type someone struct {
	entry
	mine   bool // it comes from the one that is looked after
	seen   bool // by a look, with the program that it runs now
	hidden bool // it starts just now, and has done nothing yet: a look may miss it
}

// program is a new one. Only macOS says who started a process by the program that did.
func (c *made) program() int64 {
	if c.system == linux {
		return 0
	}
	c.ran++
	return c.ran
}

func (c *made) start(pid int, by *someone) *someone {
	c.ids++
	p := &someone{PID: pid, ID: c.ids, Program: c.program()}
	if by != nil {
		by.hidden = false
		if p.by, p.mine = by.Proc, by.mine; c.system == oldMac {
			p.by.Program = 0
		}
	}
	c.procs[pid] = p
	return p
}

// run is a process that goes over to another program.
func (c *made) run(p *someone) {
	p.Program, p.seen, p.hidden = c.program(), false, false
	if c.system != linux {
		p.by.ID = c.procs[p.by.PID].ID
	}
}

// end leaves what a process has started to the first one.
func (c *made) end(p *someone) {
	for _, child := range c.started(p) {
		if child.by.PID = 1; c.system == linux {
			child.by = c.procs[1].Proc
		}
	}
	p.dead, p.hidden = true, false
}

func (c *made) started(p *someone) []*someone {
	return c.all(func(other *someone) bool { return other.by.PID == p.PID })
}

func (c *made) all(which func(*someone) bool) (some []*someone) {
	for _, pid := range slices.Sorted(maps.Keys(c.procs)) {
		if p := c.procs[pid]; which(p) {
			some = append(some, p)
		}
	}
	return some
}

func (c *made) table() (map[int]entry, error) {
	if c.fails {
		return nil, errors.New("too many open files")
	}
	t := map[int]entry{}
	for pid, p := range c.procs {
		if !p.hidden {
			t[pid] = p.entry
		}
	}
	return t, nil
}

// Property: whatever happens between two looks at the process table, what they find comes from the process that is looked
// after. It is all that does, as long as who starts another is not gone before a look has seen one of the two.
func TestALookFindsWhatComesFromAProcess(t *testing.T) {
	t.Parallel()
	for _, system := range []string{linux, mac, oldMac} {
		t.Run(system, func(t *testing.T) {
			t.Parallel()
			rapid.Check(t, func(t *rapid.T) { looks(t, &made{system: system, procs: map[int]*someone{}}) })
		})
	}
}

func looks(t *rapid.T, c *made) {
	seen := rapid.IntRange(0, 3).Draw(t, "somebody comes and goes unseen") > 0
	first := c.start(1, nil)
	root := c.start(os.Getpid()+1, first)
	root.mine = true
	// Everybody comes from the first one, and that says nothing.
	k := family(root.Proc, first.Proc)
	k.table = c.table

	look := func() {
		before := k.list()
		news, known := k.look(), k.list()
		if c.fails {
			if news || !slices.Equal(before, known) {
				t.Fatalf("a look that fails makes %v of %v (%v)", known, before, news)
			}
			return
		}
		if other := func(p Proc) bool { return !slices.Contains(before, p) }; news != slices.ContainsFunc(known, other) {
			t.Fatalf("%v and then %v, and that is news: %v", before, known, news)
		}
		for _, p := range known {
			if is := c.procs[p.PID]; is == nil || !is.mine || is.dead || is.Proc != p {
				t.Fatalf("%+v is not one of them", p)
			}
		}
		if all := c.all(func(p *someone) bool { return p.mine && !p.dead && !p.hidden }); seen && len(known) != len(all) {
			t.Fatalf("it knows %v of %d", known, len(all))
		}
		for _, p := range c.procs {
			p.seen, p.hidden = !p.hidden, false
		}
	}
	unseen := func(p *someone) bool {
		return slices.ContainsFunc(c.started(p), func(child *someone) bool { return !child.seen })
	}
	for range rapid.IntRange(1, 150).Draw(t, "steps") {
		living := c.all(func(p *someone) bool { return !p.dead && p != first })
		one := func() *someone { return rapid.SampledFrom(living).Draw(t, "which") }
		switch what := rapid.IntRange(0, 20).Draw(t, "what"); {
		case what < 6:
			by := rapid.SampledFrom(append(living, first)).Draw(t, "by")
			if pid := os.Getpid() + rapid.IntRange(1, 8).Draw(t, "number"); c.procs[pid] == nil {
				c.start(pid, by).hidden = rapid.Bool().Draw(t, "just now")
			}
		case len(living) == 0:
		case what < 10:
			// On macOS one that is alone and runs another program is known by the program that started it.
			p := one()
			alone := p.by.PID == 1 && !p.seen && c.system == oldMac
			if !seen || p.seen || !unseen(p) && !alone {
				c.run(p)
			}
		case what < 14:
			// Linux does not say who started one that is alone.
			if p := one(); !seen || c.system != linux || !unseen(p) {
				c.end(p)
			}
		case what < 17:
			for _, p := range c.all(func(p *someone) bool { return p.dead }) {
				if !seen || p.seen {
					delete(c.procs, p.PID)
				}
			}
		case what < 20:
			c.fails = what == 19
			look()
			c.fails = false
		default:
			for range 102 {
				look()
			}
			if there := c.all(func(p *someone) bool { return k.has(Proc{ID: p.ID}) }); len(k.met) > 2*len(there) {
				t.Fatalf("it keeps %d names of %d processes", len(k.met), len(there))
			}
		}
	}
	look()
}
