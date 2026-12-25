//go:build integration

package journals

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

var bg = context.Background()

type nobody struct{}

func (nobody) Answered(context.Context, string) {}

func records(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.Pool(t)
	if _, err := pool.Exec(bg, `INSERT INTO projects (id, name) VALUES ('p1', 'One')`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func service(pool *pgxpool.Pool, host Host) *Service {
	return New(store.New(pool), pool, eventlog.New(pool), host)
}

// book is what an agent's journal has to be.
type book struct {
	*rapid.T
	s     *Service
	pool  *pgxpool.Pool
	is    Journal
	lines []*pb.AgentLine
	shown int
	made  int
}

func (b *book) id(prefix string) string { b.made++; return fmt.Sprintf("%s%d", prefix, b.made) }

func (b *book) in(do func(q *store.Queries) error) {
	if err := pgx.BeginFunc(bg, b.pool, func(tx pgx.Tx) error { return do(store.New(tx)) }); err != nil {
		b.Fatal(err)
	}
}

func (b *book) items() []*pb.AgentItem {
	out := make([]*pb.AgentItem, rapid.IntRange(1, 3).Draw(b.T, "items"))
	for k := range out {
		out[k] = &pb.AgentItem{Id: b.id("i"), Do: rapid.SampledFrom([]string{"", "", Stop, Model, GoOn, Settle}).Draw(b.T, "do"), Text: "a\x00b"}
	}
	return out
}

// shows is the mail as it reads later.
func shows(items []*pb.AgentItem) []*pb.AgentItem {
	out := make([]*pb.AgentItem, len(items))
	for k, i := range items {
		out[k] = proto.CloneOf(i)
		out[k].Text = "a�b"
	}
	return out
}

func (b *book) say() {
	items := b.items()
	again := append(slices.Clone(items), b.is.Mail...)
	if err := b.s.Say(bg, "p1", b.is.Agent, again[:min(len(again), 4)]...); err != nil {
		b.Fatal(err)
	}
	b.is.Mail = append(b.is.Mail, shows(items)...)
}

func (b *book) sayFirst() {
	items := b.items()
	b.in(func(q *store.Queries) error {
		if _, err := Open(bg, q, "p1", b.is.Agent); err != nil {
			return err
		}
		return SayFirst(bg, q, b.is.Agent, items...)
	})
	b.is.Mail = append(shows(items), b.is.Mail...)
}

func (b *book) forget() {
	do := rapid.SampledFrom([]string{"", Stop, Model}).Draw(b.T, "forget")
	of := func(i *pb.AgentItem) bool { return i.Do == do }
	b.in(func(q *store.Queries) error {
		j, err := Read(bg, q, b.is.Agent)
		if err != nil {
			return err
		}
		return Take(bg, q, b.is.Agent, slices.DeleteFunc(j.Mail, func(i *pb.AgentItem) bool { return !of(i) })...)
	})
	b.is.Mail = slices.DeleteFunc(b.is.Mail, of)
}

func (b *book) give() {
	b.is.Run = b.id("r")
	b.in(func(q *store.Queries) error {
		if _, err := Open(bg, q, "p1", b.is.Agent); err != nil {
			return err
		}
		return Give(bg, q, b.is.Agent, b.is.Run)
	})
}

// write is a post of the agent's computer: some lines that the project has, some that it does not, and perhaps a gap.
func (b *book) write() {
	if b.is.Run == "" {
		return
	}
	mail := slices.Clone(b.is.Mail)
	batch := slices.Clone(b.lines[len(b.lines)-rapid.IntRange(0, min(2, len(b.lines))).Draw(b.T, "again"):])
	var evs []*pb.StreamEvent
	next := b.is
	news := rapid.IntRange(0, 5).Draw(b.T, "lines")
	for range news {
		l := &pb.AgentLine{N: next.N + 1, Run: b.is.Run, Body: []byte{0, 1, 0xff}}
		switch rapid.SampledFrom([]string{"event", "item", "own", "end"}).Draw(b.T, "line") {
		case "event":
			ev := &pb.StreamEvent{Id: b.id("e"), Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "a\x00b"}}}
			l.Event = ev
			evs = append(evs, proto.CloneOf(ev))
		case "item":
			if len(mail) == 0 {
				continue
			}
			l.Got, mail = mail[0].Id, mail[1:]
		case "own":
			l.Got = b.id("own")
		case "end":
			o := &pb.AgentTurnOver{Waits: rapid.SliceOfN(rapid.SampledFrom([]string{"c1", "c2"}), 0, 2).Draw(b.T, "waits")}
			l.Over, next.Ended, next.Waits = o, l.N, o.Waits
		}
		l.More = rapid.Bool().Draw(b.T, "more")
		next.N, next.Idle = l.N, !l.More
		batch = append(batch, l)
	}
	had, err := b.s.Read(bg, b.is.Agent)
	if err != nil {
		b.Fatal(err)
	}
	fresh, err := b.s.News(bg, had, append(batch, &pb.AgentLine{N: next.N + 2}))
	if err != nil || len(fresh) != int(next.N-b.is.N) {
		b.Fatalf("%d of %d lines are new: %v", len(fresh), next.N-b.is.N, err)
	}
	if len(fresh) == 0 {
		return
	}
	if rapid.IntRange(0, 3).Draw(b.T, "late") == 0 {
		late := *had
		if late.Run = "older"; rapid.Bool().Draw(b.T, "behind") && had.N > 0 {
			late.Run, late.N = had.Run, had.N-1
		}
		we := &wire.Error{}
		if err := b.s.Store(bg, &late, fresh, "thread:"+b.is.Agent, evs, nil); !errors.As(err, &we) || we.Code != "conflict" {
			b.Fatalf("lines of a run that is not the agent's: %v", err)
		}
		b.look()
	}
	if err := b.s.Store(bg, had, fresh, "thread:"+b.is.Agent, evs, nil); err != nil {
		b.Fatal(err)
	}
	next.Mail = mail
	b.is, b.lines, b.shown = next, append(b.lines, fresh...), b.shown+len(evs)
	b.same("what Store leaves", had)
}

// twice is a post of lines that are here already. They fit, unless the last of them is another one than here.
func (b *book) twice() {
	if len(b.lines) == 0 {
		return
	}
	last := proto.CloneOf(b.lines[len(b.lines)-1])
	batch := append(slices.Clone(b.lines[rapid.IntRange(0, len(b.lines)-1).Draw(b.T, "from"):len(b.lines)-1]), last, &pb.AgentLine{N: b.is.N + 1, Run: "new"})
	if _, err := b.s.News(bg, &b.is, batch); err != nil {
		b.Fatalf("the lines that are here do not fit: %v", err)
	}
	if rapid.Bool().Draw(b.T, "of another run") {
		last.Run = "another"
	} else {
		last.Body = []byte("another")
	}
	we := &wire.Error{}
	if _, err := b.s.News(bg, &b.is, batch); !errors.As(err, &we) || we.Code != "conflict" {
		b.Fatalf("another line %d fits: %v", last.N, err)
	}
}

func (b *book) same(what string, is *Journal) {
	w := b.is
	if is.Run != w.Run || is.N != w.N || is.Ended != w.Ended || !slices.Equal(is.Waits, w.Waits) || is.Idle != w.Idle {
		b.Fatalf("%s: %+v\nwant %+v", what, is, w)
	}
	if !slices.EqualFunc(is.Mail, w.Mail, func(x, y *pb.AgentItem) bool { return proto.Equal(x, y) }) {
		b.Fatalf("%s: the mail is %v\nwant %v", what, is.Mail, w.Mail)
	}
	wants := false
	for _, i := range w.Mail {
		wants = i.Do == "" || i.Do == GoOn || wants && i.Do != Settle
	}
	if is.Wants() != wants {
		b.Fatalf("%s: wants a turn: %v, with %v", what, is.Wants(), is.Mail)
	}
}

func (b *book) look() {
	is, err := b.s.Read(bg, b.is.Agent)
	if err != nil {
		b.Fatal(err)
	}
	b.same("the journal", is)
	after := uint64(rapid.IntRange(0, len(b.lines)).Draw(b.T, "after"))
	page, err := b.s.Page(bg, b.is.Agent, after)
	if err != nil || page.More || !slices.EqualFunc(page.Lines, b.lines[after:], func(x, y *pb.AgentLine) bool { return proto.Equal(x, y) }) {
		b.Fatalf("the lines after %d are %v, %v\nwant %v", after, page, err, b.lines[after:])
	}
	evs, err := b.s.log.Since(bg, "thread:"+b.is.Agent, 0, 1000)
	if err != nil || len(evs) != b.shown {
		b.Fatalf("%d events are shown, %v, want %d", len(evs), err, b.shown)
	}
}

// Property: whatever is said to an agent, taken back and written, by whichever of its runs and however often the
// project's side starts again, its journal has each line of the run that had the agent once, its stream their events,
// and what waits is all that was said, in order, but what a line shows or what was taken back.
func TestAJournalIsWhatWasSaidAndWritten(t *testing.T) {
	pool := records(t)
	rapid.Check(t, func(rt *rapid.T) {
		b := &book{T: rt, s: service(pool, nobody{}), pool: pool, is: Journal{Agent: fmt.Sprintf("t%x", rand.Uint64()), Idle: true}}
		steps := map[string]func(){
			"say": b.say, "say first": b.sayFirst, "forget": b.forget, "give": b.give, "write": b.write, "twice": b.twice,
			"restart": func() { b.s = service(pool, nobody{}) },
		}
		names := []string{"say", "say", "say first", "forget", "give", "write", "write", "write", "twice", "restart"}
		for range rapid.IntRange(1, 25).Draw(rt, "steps") {
			steps[rapid.SampledFrom(names).Draw(rt, "step")]()
			b.look()
		}
	})
}
