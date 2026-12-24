package agent

import (
	"errors"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// shortDisk is a disk whose daemon ends after so many writes.
type shortDisk struct {
	*disk
	left int
}

var errCut = errors.New("the power is cut")

func (c *shortDisk) ends() bool { c.left--; return c.left < 0 }

func (c *shortDisk) Replace(after uint64, lines []Line) error {
	if c.ends() {
		return errCut
	}
	return c.disk.Replace(after, lines)
}

func (c *shortDisk) SetStored(n uint64) error {
	if c.ends() {
		return errCut
	}
	return c.disk.SetStored(n)
}

// Property: a stay begins with every line that the project side has, whatever both sides have lost and whoever wrote
// since, and then with those of its computer that follow them. An end in the middle of that changes nothing.
func TestAStayBeginsWithWhatTheProjectSideHas(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		now := int64(0)
		var log []Line // the project side's
		pcs, older := []*disk{{}, {}}, make([]disk, 2)
		stays, on := 0, 0 // the computer with the last stay
		same := func(a, b Line) bool { return a.N == b.N && a.Stay == b.Stay && a.AtMs == b.AtMs && a.Text == b.Text }
		// follows says that a journal has all that the project side has.
		follows := func(own []Line) bool { return len(own) >= len(log) && slices.EqualFunc(own[:len(log)], log, same) }
		some := func(t *rapid.T, what string, most int) int { return rapid.IntRange(0, most).Draw(t, what) }
		t.Repeat(map[string]func(t *rapid.T){
			"a stay begins": func(t *rapid.T) {
				k := some(t, "computer", 1)
				d := pcs[k]
				own := slices.Clone(d.lines)
				is := log
				if follows(own) {
					is = own
				}
				stays++
				stay := &Stay{ID: string(rune('a' + stays)), Computer: string(rune('A' + k)), Harness: "codex"}
				b := &bench{t: t, d: d, opt: Options{Limits: Usual, Now: func() int64 { now++; return now }}}
				// The project side may have lost or got some since it said how many there are.
				has := uint64(some(t, "it said", len(log)+2))
				begin := func(on Disk) error {
					p, err := Common(d, has, func(after uint64) ([]Line, error) { return slices.Clone(log[min(after, uint64(len(log))):]), nil })
					b.must(err)
					_, err = Begin(on, b, &b.opt, stay, p)
					return err
				}
				err := begin(&shortDisk{d, some(t, "writes", 4)})
				if n := len(d.lines); errors.Is(err, errCut) && (n == 0 || d.lines[n-1].Stay != stay.ID) {
					// It did not begin. The next daemon has it begin once more.
					err = begin(d)
				}
				if !errors.Is(err, errCut) {
					b.must(err)
				}
				if has == 0 && len(log) > 0 {
					is = own // it was not asked
				}
				n := len(d.lines) - 1
				if n != len(is) || !slices.EqualFunc(d.lines[:n], is, same) || d.lines[n].Kind != KindStay {
					t.Fatalf("it begins with\n%+v\nand not with\n%+v", d.lines, is)
				}
				if d.stored > uint64(len(log)) {
					t.Fatalf("it thinks that the project side has %d lines, not %d", d.stored, len(log))
				}
				on = k
			},
			"lines": func(t *rapid.T) {
				if d := pcs[some(t, "computer", 1)]; len(d.lines) > 0 {
					now++
					text := rapid.StringMatching("[a-z]").Draw(t, "text")
					_ = d.Append([]Line{{N: uint64(len(d.lines) + 1), Stay: d.lines[len(d.lines)-1].Stay, Kind: KindEvent, AtMs: now, Text: text}})
				}
			},
			"some arrive": func(t *rapid.T) {
				if d := pcs[on]; follows(d.lines) {
					log = slices.Clone(d.lines[:len(log)+some(t, "lines", len(d.lines)-len(log))])
					if rapid.Bool().Draw(t, "it is told") {
						d.stored = uint64(len(log))
					}
				}
			},
			"the project side loses some": func(t *rapid.T) { log = log[:some(t, "lines", len(log))] },
			"a disk is kept": func(t *rapid.T) {
				k := some(t, "computer", 1)
				older[k] = disk{lines: slices.Clone(pcs[k].lines), stored: pcs[k].stored}
			},
			"a disk is put back": func(t *rapid.T) {
				k := some(t, "computer", 1)
				pcs[k] = &disk{lines: slices.Clone(older[k].lines), stored: older[k].stored}
			},
		})
	})
}
