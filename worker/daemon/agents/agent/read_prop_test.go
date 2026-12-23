package agent

import (
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// A journal says the same however it is read: at once or in pieces, once more, from bytes, or from the project side's
// copy. What one reader does with it changes nothing for another.
func TestAJournalSaysTheSameHoweverItIsRead(t *testing.T) {
	stories := drawStory(20)
	read := func(s *State, log []Line) *State {
		for k := range log {
			s.Read(&log[k])
		}
		return s
	}
	rapid.Check(t, func(t *rapid.T) {
		w := happens(t, stories.Draw(t, "story"))
		log := w.side.log
		k := rapid.IntRange(0, len(log)).Draw(t, "cut")
		bytes := &disk{}
		if err := bytes.Append(log); err != nil {
			t.Fatal(err)
		}
		all, first := read(NewState(), log), read(NewState(), log[:k])
		pieces := read(read(NewState(), log[:k]), bytes.lines[k:])
		again := read(NewState(), bytes.lines)
		own := NewState()
		if c := w.side.last; c != nil && c.a != nil && c.a.s.Stay == w.side.latest {
			own = read(own, c.disk.lines)
		} else {
			own = read(own, log)
		}
		for what, s := range map[string]*State{"in two pieces": pieces, "from bytes": again, "on its computer": own} {
			if !reflect.DeepEqual(s, all) {
				t.Errorf("%s it says\n%+v\nand at once\n%+v", what, *s, *all)
			}
		}
		if early := read(NewState(), log[:k]); !reflect.DeepEqual(first, early) {
			t.Errorf("after others read on, its first %d lines say\n%+v\nand before\n%+v", k, *first, *early)
		}
	})
}
