//go:build integration

package eventlog

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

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
