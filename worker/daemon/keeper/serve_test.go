package keeper

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/worker/daemon/agents/agent"
)

// The daemon that came last is the one that counts, also when one that came before is heard late.
func TestTheLastDaemonCounts(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.did("start:" + r.p)
	late, err := net.Dial("unix", r.b.Socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = late.Close() })
	before := r.daemon
	r.daemon = connect(t, r.b, 0)
	r.did("start:" + r.p)
	for before.next() {
	}
	if err := json.NewEncoder(late).Encode(&told{From: new(uint64)}); err != nil {
		t.Fatal(err)
	}
	_ = late.SetReadDeadline(time.Now().Add(10 * time.Second))
	if n, err := late.Read(make([]byte, 1)); n > 0 || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("it hears %d, %v", n, err)
	}
	r.send(r.p, "turn:1", say("one"))
	r.ended(1)
}

// A daemon that has no time for a while does not take that for the silence of its keeper.
func TestADaemonThatIsBusyKeepsItsLine(t *testing.T) {
	t.Parallel()
	const beat = 20 * time.Millisecond
	r := &rig{t: t}
	r.begin(fake{}, func(*keeper) {})
	r.daemon = connectAt(t, r.b, 0, beat)
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"), step{Do: "sleep", Ms: 100}, say("two"))
	time.Sleep(3 * missed * beat)
	r.ended(1)
}

// The keeper forgets what the journal has. Who does not have it is told, and cannot go on.
func TestWhatTheJournalHasIsForgotten(t *testing.T) {
	t.Parallel()
	r := &rig{t: t}
	r.begin(fake{}, func(k *keeper) { k.recs.piece = 1 })
	r.daemon = connect(t, r.b, 0)
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"))
	r.ended(1)
	n := r.records[len(r.records)-1].N
	r.l.Have(n)
	soon(t, "fewer files", func() bool {
		firsts, err := pieces(r.b.Dir())
		return err == nil && firsts[0] >= n
	})
	late := connect(t, r.b, 0)
	for late.next() {
	}
	if len(late.records) > 0 || !errors.Is(late.l.Err(), ErrGap) {
		t.Fatalf("it hears %d records, %v", len(late.records), late.l.Err())
	}
	r.daemon = connect(t, r.b, n)
	r.send(r.p, "turn:2", say("two"))
	r.ended(1)
}

// A daemon takes the records only as they were numbered.
func TestALineWithAGapIsBroken(t *testing.T) {
	t.Parallel()
	b := &Box{Socket: filepath.Join(shortDir(t), "sock")}
	l, err := net.Listen("unix", b.Socket)
	if err != nil {
		t.Fatal(err)
	}
	heard := make(chan struct{})
	t.Cleanup(func() { close(heard); _ = l.Close() })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		for _, n := range []int{4, 5, 7} {
			_, _ = fmt.Fprintf(c, `{"record":{"n":%d,"took":"x"}}`+"\n", n)
		}
		<-heard
	}()
	d := connect(t, b, 3)
	for d.next() {
	}
	if len(d.records) > 2 || !errors.Is(d.l.Err(), ErrGap) {
		t.Fatalf("it hears %d records, %v", len(d.records), d.l.Err())
	}
}

func TestAKeeperThatNobodyNeedsEnds(t *testing.T) {
	t.Parallel()
	over := func(t *testing.T, r *rig) {
		t.Helper()
		soon(t, "its end", func() bool {
			select {
			case <-r.over:
				return true
			default:
				return false
			}
		})
	}
	short := func(k *keeper) { k.unknown, k.alone = 1, 3 }
	t.Run("nobody ever came", func(t *testing.T) {
		t.Parallel()
		r := &rig{t: t}
		r.begin(fake{}, short)
		over(t, r)
	})
	t.Run("nobody comes any more", func(t *testing.T) {
		t.Parallel()
		r := &rig{t: t}
		r.begin(fake{}, short)
		r.daemon = connect(t, r.b, 0)
		r.start(r.p, nil)
		time.Sleep(4 * time.Second)
		steps := []step{say("on")}
		for range 3 {
			// Longer than nobody may be there who ever was, and not as long as somebody who was may be away.
			steps = append(steps, step{Do: "sleep", Ms: 1800}, say("on"))
		}
		r.send(r.p, "turn:1", steps...)
		r.says("on")
		r.l.Close()
		over(t, r)
		words, ended := 0, false
		if err := r.b.Rest(0, func(rec *agent.Record) error {
			if rec.Event.GetAgentMessage() != nil {
				words++
			}
			ended = rec.Ended
			return nil
		}); err != nil || words != 4 || !ended {
			t.Fatalf("it said %d words, and its end is written down: %v (%v)", words, ended, err)
		}
	})
	t.Run("its box was removed", func(t *testing.T) {
		t.Parallel()
		r := &rig{t: t}
		r.begin(fake{}, func(*keeper) {})
		connect(t, r.b, 0).next()
		if err := r.b.Remove(); err != nil {
			t.Fatal(err)
		}
		over(t, r)
	})
}

// A program may cut a text in the middle of a letter, which the protocol does not take.
func TestHalfALetterIsMended(t *testing.T) {
	t.Parallel()
	rec, err := decode(encode(&agent.Record{N: 1, Event: words("caf\xc3")}))
	if err != nil || rec.Event.GetAgentMessage().GetText() != "caf\uFFFD" {
		t.Fatalf("%+v, %v", rec, err)
	}
}

// A keeper lives longer than the daemon that made it, and the next one may be older or newer.
func TestWhatIsNotKnownYetIsLeftOut(t *testing.T) {
	t.Parallel()
	rec, err := decode([]byte(`{"n":1,"new":2,"event":{"id":"m","new":{"a":1},"agentMessage":{"text":"one","new":[3]}}}`))
	if err != nil || rec.N != 1 || rec.Event.GetAgentMessage().GetText() != "one" {
		t.Errorf("a record: %+v, %v", rec, err)
	}
	var q Question
	if err := json.Unmarshal([]byte(`{"id":"q1","new":2,"step":{"detail":"make","new":3}}`), &q); err != nil || q.Step.GetDetail() != "make" {
		t.Errorf("a question: %+v, %v", &q, err)
	}
}
