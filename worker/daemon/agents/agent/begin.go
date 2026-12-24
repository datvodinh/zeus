package agent

// Stay is a time on one computer, with one harness. The project side makes its id.
type Stay struct {
	ID, Computer, Harness, Model string
	// Session is one of the harness there that knows all that was before the journal, for a stay that begins one.
	Session string
}

// Past is the journal that a stay begins with: the first lines here, which the project side has too, and what comes after
// them there, or else here.
type Past struct {
	own    []Line
	same   int
	news   []Line
	stored uint64
}

// Common compares the journal here with the project side's, which has that many lines. theirs gives those after one. The
// last one that it was known to have is asked for again: when that is another by now, it lost some, and somebody went on
// without them.
func Common(d Disk, has uint64, theirs func(after uint64) ([]Line, error)) (*Past, error) {
	own, err := d.Lines(0, 0)
	if err != nil {
		return nil, err
	}
	stored, err := d.Stored()
	if err != nil {
		return nil, err
	}
	for after := int(max(stored, 1)) - 1; ; after = 0 {
		var lines []Line
		if has > uint64(after) {
			if lines, err = theirs(uint64(after)); err != nil {
				return nil, err
			}
		}
		same := 0
		for same < min(len(own)-after, len(lines)) && twins(&own[after+same], &lines[same]) {
			same++
		}
		if after == 0 || same > 0 {
			return &Past{own, after + same, lines[same:], stored}, nil
		}
	}
}

// twins says that two lines at the same place are one. A computer whose disk was put back can write another line there in
// the same stay.
func twins(a, b *Line) bool { return a.Stay == b.Stay && a.Kind == b.Kind && a.AtMs == b.AtMs }

// Begin starts a stay with everything that waits for the agent. What this computer has beyond the project side's lines
// stays, unless another computer went on since: then a session here knows of things that did not happen, and is not used
// again. What there is to do begins with the next call.
func Begin(d Disk, w World, o *Options, stay *Stay, p *Past, items ...Item) (*Agent, error) {
	line := Line{Kind: KindStay, Stay: stay.ID, Computer: stay.Computer, Harness: stay.Harness, Model: stay.Model}
	log := p.own
	if len(p.news) > 0 {
		line.Fresh = len(p.own) > p.same
		log = append(p.own[:p.same:p.same], p.news...)
	}
	if len(log) == 0 {
		line.Session = stay.Session
	}
	a := open(d, w, o)
	a.v.Word = true
	a.read(log)
	a.write(&line)
	a.items(items)
	// In this order a crash in between leaves a journal that is as it was, or one that is sent once more.
	err := d.SetStored(min(uint64(p.same), p.stored))
	if err == nil {
		err = d.Replace(uint64(len(log)-len(p.news)), append(p.news[:len(p.news):len(p.news)], a.lines...))
	}
	has := uint64(p.same + len(p.news))
	if err == nil {
		err = d.SetStored(has)
	}
	if err != nil {
		return nil, err
	}
	a.lines, a.stored = nil, has
	return a, nil
}
