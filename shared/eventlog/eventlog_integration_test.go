//go:build integration

package eventlog

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

var bg = context.Background()

func rowCount(t *testing.T, l *Log, stream string) int {
	t.Helper()
	var n int
	if err := l.pool.QueryRow(bg, "SELECT count(*) FROM events WHERE stream = $1", stream).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAppendGivesEachStreamItsOwnRisingSeqAndFillsDefaults(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	before := time.Now().UnixMilli()
	first, err := l.Append(bg, "chat:p1", chat("", "hello", false))
	if err != nil {
		t.Fatal(err)
	}
	if first.Seq != 1 || first.Stream != "chat:p1" || first.Kind != "chat.message" || first.Visibility != "chat" || first.Id == "" || first.TsMs < before {
		t.Fatalf("first = %v", first)
	}
	second, err := l.Append(bg, "chat:p1", &pb.StreamEvent{Id: "mine", Kind: "custom", Visibility: "details", TsMs: 42, Seq: 99, Stream: "wrong", Body: &pb.StreamEvent_Usage{}})
	if err != nil {
		t.Fatal(err)
	}
	if second.Seq != 2 || second.Stream != "chat:p1" || second.Id != "mine" || second.Kind != "custom" || second.Visibility != "details" || second.TsMs != 42 {
		t.Fatalf("second = %v", second)
	}
	hidden, err := l.Append(bg, "thread:t1", &pb.StreamEvent{Body: &pb.StreamEvent_Usage{}})
	if err != nil || hidden.Seq != 1 || hidden.Visibility != "details" || hidden.Kind != "usage.updated" {
		t.Fatalf("a details-only event on another stream = %v, %v", hidden, err)
	}
	model, err := l.Append(bg, "thread:t1", &pb.StreamEvent{Body: &pb.StreamEvent_ModelChanged{ModelChanged: &pb.ModelChanged{Model: "haiku"}}})
	if err != nil || model.Visibility != "chat" {
		t.Fatalf("a model change is a line in the conversation = %v, %v", model, err)
	}
	got, err := l.Since(bg, "chat:p1", 0, 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("Since = %v, %v", got, err)
	}
	if !proto.Equal(got[0], first) || !proto.Equal(got[1], second) {
		t.Fatalf("what was stored is not what Append returned:\n%v\n%v", got[0], got[1])
	}
	if head, err := l.Head(bg, "chat:p1"); err != nil || head != 2 {
		t.Fatalf("Head = %d, %v", head, err)
	}
	if head, err := l.Head(bg, "nothing"); err != nil || head != 0 {
		t.Fatalf("Head of a stream with nothing = %d, %v", head, err)
	}
}

func TestAppendManyStoresABatchInOrderAtTheNextSeqs(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	if _, err := l.Append(bg, "s", chat("a", "0", false)); err != nil {
		t.Fatal(err)
	}
	var batch []*pb.StreamEvent
	for i := 1; i <= 300; i++ {
		batch = append(batch, chat("m"+strconv.Itoa(i), strconv.Itoa(i), false))
	}
	out, err := l.AppendMany(bg, "s", batch)
	if err != nil || len(out) != 300 {
		t.Fatalf("AppendMany = %d events, %v", len(out), err)
	}
	stored, err := l.Since(bg, "s", 1, 1000)
	if err != nil || len(stored) != 300 {
		t.Fatalf("stored %d, %v", len(stored), err)
	}
	for i, ev := range stored {
		if ev.Seq != uint64(i+2) || ev.GetChatMessage().GetText() != strconv.Itoa(i+1) || out[i].Seq != ev.Seq {
			t.Fatalf("event %d is at seq %d with text %q (returned seq %d)", i+1, ev.Seq, ev.GetChatMessage().GetText(), out[i].Seq)
		}
	}
	if page, err := l.Since(bg, "s", 5, 3); err != nil || len(page) != 3 || page[0].Seq != 6 || page[2].Seq != 8 {
		t.Fatalf("a page of 3 after 5 = %v, %v", page, err)
	}
}

func TestAppendsFromManyGoroutinesLeaveNoGapAndNoRepeat(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	// Two logs on one database: two processes that write the same stream.
	logs := []*Log{New(pool), New(pool)}
	const writers, each = 8, 25
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range each {
				evs := []*pb.StreamEvent{chat("", strconv.Itoa(w), false)}
				if i%5 == 0 {
					evs = append(evs, chat("", strconv.Itoa(w), false), chat("", strconv.Itoa(w), false))
				}
				if _, err := logs[w%2].AppendMany(bg, "s", evs); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	want := writers * (each + 2*(each/5))
	stored, err := logs[0].Since(bg, "s", 0, 10_000)
	if err != nil || len(stored) != want {
		t.Fatalf("stored %d, want %d (%v)", len(stored), want, err)
	}
	for i, ev := range stored {
		if ev.Seq != uint64(i+1) {
			t.Fatalf("seq %d is in place %d", ev.Seq, i+1)
		}
	}
	if head, _ := logs[0].Head(bg, "s"); head != uint64(want) {
		t.Fatalf("head = %d, want %d", head, want)
	}
}

func TestEventsAndWhatIsWrittenWithThemAreStoredTogetherOrNotAtAll(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	l := New(pool)
	sub := NewSub(8)
	l.Subscribe("s", sub)
	q := store.New(pool)
	if _, err := q.CreateProject(bg, store.CreateProjectParams{ID: "p1", Name: "One"}); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("the other write failed")
	_, err := l.AppendManyWith(bg, "s", []*pb.StreamEvent{chat("a", "x", false), chat("b", "y", false)}, func(tx *store.Queries) error {
		if err := tx.SetProjectMemory(bg, store.SetProjectMemoryParams{ID: "p1", Memory: []byte(`{"k":"written"}`)}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if n := rowCount(t, l, "s"); n != 0 {
		t.Fatalf("%d events stored after the other write failed", n)
	}
	if head, _ := l.Head(bg, "s"); head != 0 {
		t.Fatalf("the head moved to %d", head)
	}
	if mem, _ := q.GetProjectMemory(bg, "p1"); string(mem) != "{}" {
		t.Fatalf("the other write was kept: %q", mem)
	}
	if len(sub.C) != 0 {
		t.Fatal("events that were not stored were published")
	}
	out, err := l.AppendManyWith(bg, "s", []*pb.StreamEvent{chat("a", "x", false)}, func(tx *store.Queries) error {
		return tx.SetProjectMemory(bg, store.SetProjectMemoryParams{ID: "p1", Memory: []byte(`{"k":"written"}`)})
	})
	if err != nil || out[0].Seq != 1 {
		t.Fatalf("AppendManyWith = %v, %v", out, err)
	}
	if mem, _ := q.GetProjectMemory(bg, "p1"); !strings.Contains(string(mem), "written") || rowCount(t, l, "s") != 1 || len(sub.C) != 1 {
		t.Fatalf("memory %q, %d rows, %d published", mem, rowCount(t, l, "s"), len(sub.C))
	}
	if _, err := l.AppendManyWith(bg, "s", nil, func(tx *store.Queries) error {
		return tx.SetProjectMemory(bg, store.SetProjectMemoryParams{ID: "p1", Memory: []byte(`{"k":"alone"}`)})
	}); err != nil {
		t.Fatal(err)
	}
	if mem, _ := q.GetProjectMemory(bg, "p1"); !strings.Contains(string(mem), "alone") || rowCount(t, l, "s") != 1 {
		t.Fatalf("a write with no events: memory %q, %d rows", mem, rowCount(t, l, "s"))
	}
}

func TestAStoredEventReachesSubscribersAndTheTapInOrder(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	var tapped []uint64
	l.Tap(func(ev *pb.StreamEvent) { tapped = append(tapped, ev.Seq) })
	sub := NewSub(8)
	l.Subscribe("s", sub)
	if _, err := l.AppendMany(bg, "s", []*pb.StreamEvent{chat("a", "1", false), chat("b", "2", false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(bg, "other", chat("c", "3", false)); err != nil {
		t.Fatal(err)
	}
	if len(sub.C) != 2 || (<-sub.C).Seq != 1 || (<-sub.C).Seq != 2 {
		t.Fatal("the subscriber did not get the stream's two events in order")
	}
	if len(tapped) != 3 || tapped[0] != 1 || tapped[1] != 2 || tapped[2] != 1 {
		t.Fatalf("tapped = %v", tapped)
	}
}

func TestAppendFailsWhenTheDatabaseIsGoneAndPublishesNothing(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	l := New(pool)
	sub := NewSub(1)
	l.Subscribe("s", sub)
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if _, err := l.Append(ctx, "s", chat("a", "x", false)); err == nil {
		t.Fatal("an append with an ended context was stored")
	}
	if _, err := l.Pass(ctx, "s", chat("a", "x", false)); err == nil {
		t.Fatal("a pass with an ended context was given a seq")
	}
	if len(sub.C) != 0 || rowCount(t, l, "s") != 0 {
		t.Fatal("a failed append left something behind")
	}
}

func TestLastReturnsTheNewestOfTheGivenKindsOldestFirst(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	for i := range 6 {
		ev := chat("c"+strconv.Itoa(i), strconv.Itoa(i), false)
		if i%2 == 1 {
			ev = agent("a"+strconv.Itoa(i), strconv.Itoa(i), false)
		}
		if _, err := l.Append(bg, "s", ev); err != nil {
			t.Fatal(err)
		}
	}
	got, err := l.Last(bg, "s", []string{"chat.message"}, 2)
	if err != nil || len(got) != 2 || got[0].Seq != 3 || got[1].Seq != 5 {
		t.Fatalf("Last = %v, %v", got, err)
	}
	both, err := l.Last(bg, "s", []string{"chat.message", "agent_message"}, 100)
	if err != nil || len(both) != 6 || both[0].Seq != 1 {
		t.Fatalf("Last of both kinds = %d events, %v", len(both), err)
	}
	if none, err := l.Last(bg, "s", []string{"plan"}, 5); err != nil || len(none) != 0 {
		t.Fatalf("Last of a kind that is not there = %v, %v", none, err)
	}
}

func TestStepsPagesThroughAThreadsStepsOnly(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	for i := range 7 {
		ev := &pb.StreamEvent{Kind: "step", Id: "step" + strconv.Itoa(i)}
		if i == 2 {
			ev = chat("c", "not a step", false)
		}
		if _, err := l.Append(bg, "thread:t", ev); err != nil {
			t.Fatal(err)
		}
	}
	page, err := l.Steps(bg, "thread:t", 2, 3)
	if err != nil || len(page) != 3 || page[0].Id != "step3" || page[2].Id != "step5" {
		t.Fatalf("Steps = %v, %v", page, err)
	}
	if rest, err := l.Steps(bg, "thread:t", 5, 10); err != nil || len(rest) != 1 || rest[0].Id != "step6" {
		t.Fatalf("the last page = %v, %v", rest, err)
	}
	if past, err := l.Steps(bg, "thread:t", 50, 10); err != nil || len(past) != 0 {
		t.Fatalf("a page past the end = %v, %v", past, err)
	}
}

func TestPassTakesTheNextSeqAndPublishesWithoutStoring(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	sub := NewSub(4)
	l.Subscribe("inbox", sub)
	if _, err := l.Append(bg, "inbox", chat("a", "stored", false)); err != nil {
		t.Fatal(err)
	}
	passed, err := l.Pass(bg, "inbox", chat("", "elsewhere", false))
	if err != nil || passed.Seq != 2 || passed.Stream != "inbox" || passed.Kind != "chat.message" || passed.Visibility != "chat" || passed.Id == "" || passed.TsMs == 0 {
		t.Fatalf("Pass = %v, %v", passed, err)
	}
	next, err := l.Append(bg, "inbox", chat("b", "stored", false))
	if err != nil || next.Seq != 3 {
		t.Fatalf("the append after a pass = %v, %v", next, err)
	}
	if rowCount(t, l, "inbox") != 2 {
		t.Fatalf("%d rows stored, want the two appends", rowCount(t, l, "inbox"))
	}
	if len(sub.C) != 3 {
		t.Fatalf("%d events published, want all three", len(sub.C))
	}
	<-sub.C
	if got := <-sub.C; got.Seq != 2 || got.GetChatMessage().GetText() != "elsewhere" {
		t.Fatalf("the passed event was published as %v", got)
	}
	if first, err := l.Pass(bg, "fresh", chat("", "x", false)); err != nil || first.Seq != 1 {
		t.Fatalf("a pass on a stream with nothing = %v, %v", first, err)
	}
}
