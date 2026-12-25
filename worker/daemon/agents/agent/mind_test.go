package agent

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"slices"
	"strings"
)

// mind is what a made-up model knows, only from what it reads and does. It does what a good one would: a few steps for
// each message, then the answer, in order. What was said to it is [m1], its answer to that [a1], any other words [w1],
// and what came of a step [r:m1/s1].
type mind struct {
	msgs    []string
	dropped map[string]bool
	said    map[string]bool
	steps   map[string]string // begun, done, or away: its result comes as a message
	know    map[string]bool   // every mark it ever read or wrote
	order   []string          // the marks of what it was asked, said and did, in order
}

func newMind() *mind {
	return &mind{dropped: map[string]bool{}, said: map[string]bool{}, steps: map[string]string{}, know: map[string]bool{}}
}

var (
	markRE = regexp.MustCompile(`\[(m\d+|a\d+|w\d+|r:m\d+/s\d+)\]`)
	keyRE  = regexp.MustCompile(`"key": ?"(m\d+/s\d+)"`)
	noteRE = regexp.MustCompile(`(?s)^<app-note>\n(.*?)\n</app-note>(.*)$`)
)

func marksIn(text string) (out []string) {
	for _, m := range markRE.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

func keyIn(text string) string {
	if m := keyRE.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// learn takes a mark that others wrote, or that it reads it wrote itself.
func (m *mind) learn(mark string) {
	m.know[mark] = true
	switch kind, rest := mark[0], mark[2:]; kind {
	case 'm':
		if !slices.Contains(m.msgs, mark) {
			m.msgs = append(m.msgs, mark)
		}
	case 'r':
		m.steps[rest] = "done"
	default:
		m.said[mark] = true
	}
}

// wrote is a mark in its own session: one of its own, or one of a message to it.
func (m *mind) wrote(mark string) {
	m.learn(mark)
	m.order = append(m.order, mark)
}

// drop: the turn was stopped, so what was asked before is not done any more, unless a step of it is under way. later is
// what is said after that.
func (m *mind) drop(later string) {
	for _, id := range m.msgs {
		is := !strings.Contains(later, "["+id+"]") && !strings.Contains(later, `"`+id+"/s")
		for key, how := range m.steps {
			is = is && !(how == "away" && strings.HasPrefix(key, id+"/"))
		}
		m.dropped[id] = m.dropped[id] || is
	}
}

// read is a text it is given. done says whether a step was done in its folder.
func (m *mind) read(text string, done func(key string) bool) {
	rest := text
	if parts := noteRE.FindStringSubmatch(text); parts != nil {
		rest = parts[2]
		m.note(parts[1], rest, done)
	}
	for line := range strings.SplitSeq(rest, "\n") {
		for _, mark := range marksIn(line) {
			if strings.HasPrefix(line, "[the ") {
				m.learn(mark) // from before the journal
				continue
			}
			m.wrote(mark)
			// Whoever is asked now, or gets a result, goes on with that.
			msg, _, _ := strings.Cut(strings.TrimPrefix(mark, "r:"), "/")
			delete(m.dropped, msg)
		}
	}
}

// note is what the app says ahead of the rest of a text.
func (m *mind) note(note, rest string, done func(key string) bool) {
	var last []string
	later := note
	for line := range strings.SplitSeq(note, "\n") {
		later = later[min(len(line)+1, len(later)):]
		key := keyIn(line)
		switch {
		case strings.HasPrefix(line, "Your last words that reached the app are:"):
			last = []string{}
		case strings.HasPrefix(line, "Nobody has read what you said about what you were working on"):
			if k := slices.IndexFunc(m.order, func(mark string) bool { return slices.Contains(marksIn(rest), mark) }); k >= 0 {
				m.forget(k, note)
			}
		case strings.HasPrefix(line, "Nobody has read what you said"):
			m.unsay(last, note)
			last = nil
		case strings.HasPrefix(line, "[the agent runs] ") && m.steps[key] == "":
			m.steps[key] = "begun"
		case strings.HasPrefix(line, "[the turn ended] "+string(Stopped)):
			m.drop(later)
		}
		for _, mark := range marksIn(line) {
			m.learn(mark)
			if last != nil {
				last = append(last, mark)
			}
		}
		switch app := "[the app] "; {
		case strings.HasPrefix(line, "This step is under way"):
			m.steps[key] = "away"
		case strings.HasPrefix(line, app+"This step failed"), strings.HasPrefix(line, app+"This step did not happen"),
			strings.HasPrefix(line, app+"The turn ended before this step did"):
			delete(m.steps, key)
		case strings.HasPrefix(line, app+"This step was done"):
			m.steps[key] = "done"
		case strings.HasPrefix(line, app+"This step was cut off"), strings.HasPrefix(line, app+"Nobody knows how this step ended"):
			delete(m.steps, key)
			if done(key) {
				m.steps[key] = "done"
			}
		}
	}
}

// unsay: nobody read what it said after its last words that reached the app, so it is still to be said, unless another
// has said it since: that stands in the note.
func (m *mind) unsay(last []string, note string) {
	k := len(m.order)
	for k > 0 && !slices.Contains(last, m.order[k-1]) {
		k--
	}
	if k == 0 && len(last) > 0 {
		// Its session does not go that far, but from now on it knows what they were.
		m.order = append(m.order, last...)
		return
	}
	m.forget(k, note)
}

func (m *mind) forget(from int, note string) {
	for _, mark := range m.order[from:] {
		if (mark[0] == 'a' || mark[0] == 'w') && !strings.Contains(note, "["+mark+"]") {
			delete(m.said, mark)
			delete(m.know, mark)
		}
	}
	m.order = m.order[:from]
}

// plan is how many steps a message needs, and which of them are calls of our tools.
func plan(msg string) (steps int, ours func(k int) bool) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(msg))
	x := h.Sum32()
	return int(x % 4), func(k int) bool { return x>>(4+k)&1 == 1 }
}

// next is the next thing it wants to do: a step of a message, or its answer. A message whose step is still under way
// has to wait.
func (m *mind) next() (key string, ours bool, answer string) {
	for _, id := range m.msgs {
		if m.dropped[id] || m.said["a"+id[1:]] {
			continue
		}
		steps, isOurs := plan(id)
		k := 0
		for k < steps && m.steps[fmt.Sprintf("%s/s%d", id, k)] == "done" {
			k++
		}
		if k == steps {
			return "", false, "a" + id[1:]
		}
		if key = fmt.Sprintf("%s/s%d", id, k); m.steps[key] != "away" {
			return key, isOurs(k), ""
		}
	}
	return "", false, ""
}

// session is a file of a harness: everything its model read and did, with the time. A program that is killed loses the
// last moment of it, a power cut more.
type session struct {
	id    string
	facts []fact
}

type fact struct {
	at           int64
	text         string // that it was given
	wrote, begun string // or a mark, or a step that began
	cut          bool   // or that it was stopped
	done         map[string]bool
}

func (s *session) loses(since int64) {
	for len(s.facts) > 0 && s.facts[len(s.facts)-1].at > since {
		s.facts = s.facts[:len(s.facts)-1]
	}
}

func (m *mind) take(f *fact) {
	switch {
	case f.cut:
		m.drop("")
	case f.wrote != "":
		m.wrote(f.wrote)
	case f.begun != "":
		m.steps[f.begun] = "begun"
	default:
		m.read(f.text, func(key string) bool { return f.done[key] })
	}
}

// mind is what a program knows that goes on with the session.
func (s *session) mind() *mind {
	m := newMind()
	for k := range s.facts {
		m.take(&s.facts[k])
	}
	return m
}
