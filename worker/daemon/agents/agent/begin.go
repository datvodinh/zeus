package agent

// Stay is a time on one computer, with one harness. The project side makes its id.
type Stay struct {
	ID, Computer, Harness, Model string
}

// Common is the line after which a new stay asks the project side for the journal, which has that many lines there: the
// last that both are known to have.
func Common(d Disk, has uint64) (after uint64, err error) {
	after, err = d.Stored()
	if has < after {
		// It lost some, so nothing is known.
		return 0, err
	}
	return after, err
}

// Begin starts a stay with everything that waits for the agent. theirs are the project side's lines after Common. What
// this computer has beyond them stays, unless another computer went on since: then a session here knows of things that
// did not happen, and is not used again. What there is to do begins with the next call.
func Begin(d Disk, w World, o *Options, stay *Stay, after uint64, theirs []Line, items ...Item) (*Agent, error) {
	own, err := d.Lines(0, 0)
	if err != nil {
		return nil, err
	}
	stored, err := d.Stored()
	if err != nil {
		return nil, err
	}
	same := 0
	for same < min(len(own)-int(after), len(theirs)) && own[int(after)+same].Stay == theirs[same].Stay {
		same++
	}
	has, news := after+uint64(len(theirs)), theirs[same:]
	line := Line{Kind: KindStay, Stay: stay.ID, Computer: stay.Computer, Harness: stay.Harness, Model: stay.Model}
	if len(news) > 0 {
		line.Fresh = len(own) > int(after)+same
		own = append(own[:int(after)+same:int(after)+same], news...)
	}
	a := open(d, w, o)
	a.read(own)
	a.write(&line)
	a.items(items)
	// In this order a crash in between leaves a journal that is as it was, or one that is sent once more.
	if err = d.SetStored(min(has, stored)); err == nil {
		err = d.Replace(uint64(len(own)-len(news)), append(news[:len(news):len(news)], a.lines...))
	}
	if err == nil {
		err = d.SetStored(has)
	}
	if err != nil {
		return nil, err
	}
	a.lines, a.stored = nil, has
	return a, nil
}
