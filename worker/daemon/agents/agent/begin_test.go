package agent

import "testing"

// of is a journal with a line for each letter, which is its stay.
func of(stays string) (out []Line) {
	for k, id := range stays {
		out = append(out, Line{N: uint64(k + 1), Stay: string(id), Kind: KindEvent})
	}
	return out
}

// A stay begins with one journal, whatever lines its computer and the project side have. A computer's own later lines
// count, unless another computer went on since.
func TestAStayBeginsWithOneJournal(t *testing.T) {
	for _, c := range []struct {
		what, own string
		stored    uint64 // how far this computer knows the project side to have it
		theirs    string
		is        string // z is the new stay
		fresh     bool
	}{
		{"a new agent", "", 0, "", "z", false},
		{"a computer that never had it", "", 0, "aabb", "aabbz", false},
		{"the computer that had it last", "aaa", 3, "aaa", "aaaz", false},
		{"lines that it had no chance to send", "aaaa", 2, "aa", "aaaaz", false},
		{"lines that arrived, and it was not told", "aaaa", 2, "aaa", "aaaaz", false},
		{"another computer went on after its last line", "aa", 2, "aabb", "aabbz", false},
		{"another computer went on after an earlier line", "aaaa", 2, "aabb", "aabbz", true},
		{"a project side that lost lines", "aaaa", 4, "aa", "aaaaz", false},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := &bench{t: t, d: &disk{lines: of(c.own), stored: c.stored}, opt: Options{Limits: Usual, Now: func() int64 { return 0 }}}
			after, err := Common(b.d, uint64(len(c.theirs)))
			b.must(err)
			a, err := Begin(b.d, b, &b.opt, &Stay{ID: "z", Computer: "A", Harness: "codex"}, after, of(c.theirs)[after:])
			b.must(err)
			is := ""
			for k, l := range b.d.lines {
				if is += l.Stay; l.N != uint64(k+1) {
					t.Errorf("line %d stands at %d", l.N, k+1)
				}
			}
			if fresh := b.d.lines[len(is)-1].Fresh; is != c.is || fresh != c.fresh {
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
		a, err := Begin(b.d, b, &b.opt, stay, uint64(len(b.d.lines)), nil, person("m2", "Not that way."))
		b.must(err)
		b.a, b.orders = a, nil
		b.wait(never)
		b.next(Start)
	})
	t.Run("a project side that knows more", func(t *testing.T) {
		b := newBench(t, "codex")
		if err := b.a.Stored(b.a.s.N + 1); err == nil || b.a.Tick(1) == nil {
			t.Error("the agent goes on")
		}
	})
}
