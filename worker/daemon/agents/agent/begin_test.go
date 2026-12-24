package agent

import (
	"slices"
	"testing"
)

// of is a journal with a line for each letter, which is its stay.
func of(stays string) (out []Line) {
	for k, id := range stays {
		out = append(out, Line{N: uint64(k + 1), Stay: string(id), Kind: KindEvent})
	}
	return out
}

// past is what a stay begins with when the project side has those lines.
func past(d Disk, has []Line) (*Past, error) {
	return Common(d, uint64(len(has)), func(after uint64) ([]Line, error) { return slices.Clone(has[after:]), nil })
}

// A stay begins with one journal, whatever lines its computer and the project side have. A computer's own later lines
// count, unless another computer went on since.
func TestAStayBeginsWithOneJournal(t *testing.T) {
	for _, c := range []struct {
		what, own string
		stored    uint64 // how far this computer knows the project side to have it
		theirs    string
		is        string // z is the new stay, with what it has to do
		fresh     bool
		asks      []uint64 // for the lines after these
	}{
		{"a new agent", "", 0, "", "zz", false, nil},
		{"a computer that never had it", "", 0, "aabb", "aabbzz", false, []uint64{0}},
		{"the computer that had it last", "aaa", 3, "aaa", "aaazz", false, []uint64{2}},
		{"lines that it had no chance to send", "aaaa", 2, "aa", "aaaazz", false, []uint64{1}},
		{"lines that arrived, and it was not told", "aaaa", 2, "aaa", "aaaazz", false, []uint64{1}},
		{"another computer went on after its last line", "aa", 2, "aabb", "aabbzz", false, []uint64{1}},
		{"another computer went on after an earlier line", "aaaa", 2, "aabb", "aabbzz", true, []uint64{1}},
		{"a project side that lost lines", "aaaa", 4, "aa", "aaaazz", false, []uint64{0}},
		{"another computer went on after it lost lines", "aaaa", 4, "aabbb", "aabbbzz", true, []uint64{3, 0}},
		{"another computer went on after it lost all", "aaaa", 4, "bbbb", "bbbbzz", true, []uint64{3, 0}},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := &bench{t: t, d: &disk{lines: of(c.own), stored: c.stored}, opt: Options{Limits: Usual, Now: func() int64 { return 0 }}}
			var asks []uint64
			p, err := Common(b.d, uint64(len(c.theirs)), func(after uint64) ([]Line, error) {
				asks = append(asks, after)
				return of(c.theirs)[after:], nil
			})
			b.must(err)
			a, err := Begin(b.d, b, &b.opt, &Stay{ID: "z", Computer: "A", Harness: "codex"}, p, person("m1", "one"))
			b.must(err)
			if !slices.Equal(asks, c.asks) {
				t.Errorf("it asks for the lines after %v, not %v", asks, c.asks)
			}
			is := ""
			for k, l := range b.d.lines {
				if is += l.Stay; l.N != uint64(k+1) {
					t.Errorf("line %d stands at %d", l.N, k+1)
				}
			}
			if fresh := b.d.lines[len(is)-2].Fresh; is != c.is || fresh != c.fresh {
				t.Errorf("the journal is %s, not %s, and fresh is %v", is, c.is, fresh)
			}
			b.must(a.Online())
			if len(b.way) != 1 || b.way[0].after != uint64(len(c.theirs)) || len(b.way[0].lines) != len(is)-len(c.theirs) {
				t.Errorf("it sends %+v", b.way)
			}
		})
	}
	t.Run("what waits is there before anything is done", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		for range MaxCuts {
			b.wait(never)
			b.given()
			b.hear(says("m:1", "I will run it"), over("signal: killed"))
		}
		stay := &Stay{ID: "st2", Computer: "A", Harness: "claude-code"}
		a, err := Begin(b.d, b, &b.opt, stay, b.past(b.d.lines), person("m2", "Not that way."))
		b.must(err)
		b.a, b.orders = a, nil
		b.wait(never)
		b.next(Start)
	})
	t.Run("a computer that lost the journal begins the same stay again, with another program", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		was, lines := b.a.s.Program.ID, b.d.lines
		b.d = &disk{}
		a, err := Begin(b.d, b, &b.opt, &Stay{ID: "st1", Computer: "A", Harness: "claude-code"}, b.past(lines))
		b.must(err)
		b.a, b.orders = a, nil
		b.must(a.Online())
		b.given()
		if is := a.s.Program.ID; is == was {
			t.Errorf("both programs are %s", is)
		}
	})
	t.Run("a project side that knows more", func(t *testing.T) {
		b := newBench(t, "codex")
		if err := b.a.Stored(b.a.s.N + 1); err == nil || b.a.Tick(1) == nil {
			t.Error("the agent goes on")
		}
	})
}
