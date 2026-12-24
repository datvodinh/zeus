package keeper

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
)

func words(text string) *pb.StreamEvent {
	return &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}
}

// Property: whoever reads the records after some number gets each one that follows, once and in order, however many
// files they are in, while they are written and after a power cut in the middle of a line. What the journal has may be
// gone, and only for one who does not have it that is a gap.
func TestTheRecordsAreReadAsTheyWereWritten(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		l := newRecords(dir)
		l.piece, l.made = 500, l.made.Add(-time.Minute)
		var sizes []int
		had := uint64(0)
		reads := []*reader{{dir: dir}}
		defer func() {
			for _, r := range reads {
				r.close()
			}
		}()
		check := func(r *reader, line []byte) {
			rec, err := decode(line)
			if err != nil || rec.N != r.n || len(rec.Event.GetAgentMessage().GetText()) != sizes[rec.N-1] || int(rec.Usage.GetResetsMs()) != sizes[rec.N-1] || rec.Ms < 60_000 {
				rt.Fatalf("record %d is %v with %d letters (%v)", r.n, rec, len(rec.Event.GetAgentMessage().GetText()), err)
			}
		}
		// A reader that is not at the end goes on, unless what it needs is gone because the journal has it.
		read := func(r *reader, all bool) {
			for {
				before := r.n
				line, err := r.next()
				switch {
				case errors.Is(err, ErrGap) && r.n < had:
					r.close()
					*r = reader{dir: dir, n: had}
				case err != nil:
					rt.Fatalf("after %d of %d, and the journal has %d: %v", r.n, len(sizes), had, err)
				case line == nil:
					if r.n != uint64(len(sizes)) {
						rt.Fatalf("it ends at %d of %d", r.n, len(sizes))
					}
					return
				case r.n != before+1:
					rt.Fatalf("record %d comes after %d", r.n, before)
				default:
					if check(r, line); !all {
						return
					}
				}
			}
		}
		for range rapid.IntRange(1, 60).Draw(rt, "steps") {
			switch rapid.IntRange(0, 5).Draw(rt, "step") {
			case 0, 1, 2:
				size := rapid.SampledFrom([]int{0, 10, 10, 100, 700}).Draw(rt, "size")
				sizes = append(sizes, size)
				rec := &agent.Record{Program: "p", Event: words(strings.Repeat("x", size)), Usage: &pb.Usage{ResetsMs: int64(size)}}
				if n := l.add(rec); n != uint64(len(sizes)) {
					rt.Fatalf("record %d has number %d", len(sizes), n)
				}
			case 3:
				had = uint64(rapid.IntRange(int(had), len(sizes)).Draw(rt, "the journal has"))
				l.have(had)
			case 4:
				if l.tick(); len(l.files) > 1 {
					rt.Fatalf("%d files are open", len(l.files))
				}
			case 5:
				r := rapid.SampledFrom(reads).Draw(rt, "reader")
				read(r, rapid.Bool().Draw(rt, "all"))
				reads = append(reads, &reader{dir: dir, n: uint64(rapid.IntRange(int(had), len(sizes)).Draw(rt, "from"))})
			}
		}
		for _, r := range reads {
			read(r, true)
		}
		l.close()

		// The power is cut: of one of the files the last line is not whole, or has zeros in it. Nobody goes on over that.
		firsts, err := pieces(dir)
		if err != nil {
			rt.Fatal(err)
		}
		if len(firsts) == 0 || had == uint64(len(sizes)) {
			return
		}
		at := rapid.IntRange(0, len(firsts)-1).Draw(rt, "file")
		first, end := firsts[at], uint64(len(sizes))
		if at+1 < len(firsts) {
			end = firsts[at+1] - 1
		}
		raw, err := os.ReadFile(filepath.Join(dir, name(first)))
		if err != nil {
			rt.Fatal(err)
		}
		line := strings.LastIndexByte(strings.TrimSuffix(string(raw), "\n"), '\n') + 1
		letters, zeros := rapid.IntRange(line, len(raw)-1).Draw(rt, "letters"), rapid.Bool().Draw(rt, "zeros")
		left := raw[:letters]
		if zeros {
			left = slices.Concat(raw[:min(letters, len(raw)-2)], make([]byte, 1), raw[len(raw)-1:])
		}
		if err := os.WriteFile(filepath.Join(dir, name(first)), left, 0o600); err != nil {
			rt.Fatal(err)
		}
		from := uint64(rapid.IntRange(int(max(had, first-1)), int(max(had, end-1))).Draw(rt, "the journal had"))
		n := from
		b := &Box{}
		_ = b.Load(dir, b) // it is only a folder
		err = b.Rest(from, func(r *agent.Record) error {
			if n++; r.N != n {
				rt.Fatalf("record %d after %d", r.N, n-1)
			}
			return nil
		})
		want, hole := end-1, at+1 < len(firsts) && !zeros
		if from >= end {
			want, hole = uint64(len(sizes)), false
		}
		if n != want || errors.Is(err, ErrGap) != hole || err != nil && !hole {
			rt.Fatalf("%d is cut in file %d of %d, and after %d it reads up to %d (%v)", end, at+1, len(firsts), from, n, err)
		}
	})
}

// A file is not at its end because there was nothing more to read a moment ago, also when there is a newer one by now.
func TestTheRecordsAreReadWhileTheyAreWritten(t *testing.T) {
	t.Parallel()
	all := uint64(20_000)
	if runtime.GOOS == "windows" {
		all = 2_000 // no file goes there while it is open, and every look reads the whole folder
	}
	l := newRecords(t.TempDir())
	defer l.close()
	l.piece = 100
	var read atomic.Uint64
	go func() {
		for n := range all {
			for n > read.Load()+20 {
				runtime.Gosched()
			}
			l.add(&agent.Record{Program: "p"})
		}
	}()
	r := &reader{dir: l.dir}
	defer r.close()
	for r.n < all {
		if _, err := r.next(); err != nil {
			t.Fatalf("after %d: %v", r.n, err)
		}
		if read.Store(r.n); r.n%100 == 0 {
			l.have(r.n)
		}
	}
}

// A line may be read before all of it is written.
func TestALineIsReadOnceItIsWhole(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, name(1)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	r := &reader{dir: dir}
	defer r.close()
	line := string(encode(&agent.Record{N: 1, Program: "p"}))
	for k := range line {
		if _, err := f.WriteString(line[k : k+1]); err != nil {
			t.Fatal(err)
		}
		if got, err := r.next(); err != nil || string(got) != line && k == len(line)-1 || got != nil && k < len(line)-1 {
			t.Fatalf("after %d of %d letters: %q, %v", k+1, len(line), got, err)
		}
	}
}

// A file that cannot be deleted right now goes later, on Windows one that somebody reads.
func TestWhatNobodyNeedsGoesInTheEnd(t *testing.T) {
	t.Parallel()
	l := newRecords(t.TempDir())
	l.piece = 1
	defer l.close()
	for range 3 {
		l.add(&agent.Record{Program: "p"})
	}
	full(t, l.dir)
	l.have(3)
	room(t, l.dir)
	l.tick()
	if firsts, err := pieces(l.dir); err != nil || len(firsts) != 1 {
		t.Fatalf("%v, %v", firsts, err)
	}
}

// A disk that is full holds the program up, and nothing is lost when there is room again.
func TestAProgramWaitsForRoomOnTheDisk(t *testing.T) {
	t.Parallel()
	var said atomic.Int32
	r := &rig{t: t}
	r.begin(fake{Said: func(_, _ string) { said.Add(1) }}, func(k *keeper) { k.recs.piece = 1 }) // a file for each
	r.daemon = connect(t, r.b, 0)
	steps := []step{{Do: "call", Text: "full"}}
	want := []string{"call: go on"}
	for n := range 20 {
		want = append(want, strconv.Itoa(n))
		steps = append(steps, say(want[n+1]))
	}
	r.start(r.p, nil)
	r.send(r.p, "turn:1", steps...)
	c := r.inCall("turn:1")
	full(t, r.b.Dir())
	before := len(r.records)
	r.reply(c.ID, agent.Answer{Text: "go on"})
	for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); {
		r.hear(time.Until(end))
	}
	if len(r.records) > before || int(said.Load()) == len(want) {
		t.Fatalf("with a full disk it says %d words, and the daemon hears\n%s", said.Load(), r)
	}
	room(t, r.b.Dir())
	r.ended(1)
	if got := r.said(); !slices.Equal(got, want) {
		t.Fatalf("it said %q", got)
	}
}
