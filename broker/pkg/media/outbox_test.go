package media

import (
	"testing"

	"example.com/app/shared/media"
)

func move(x uint16) media.Record {
	return media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputMove, X: x, Y: x}}
}

func key(k uint16) media.Record {
	return media.Record{Kind: media.KindInput, Input: media.Input{Op: media.InputKeyDown, Key: k}}
}

func TestAMoveReplacesTheMoveBeforeIt(t *testing.T) {
	t.Parallel()
	o := newOutbox()
	for _, r := range []media.Record{move(1), move(2), key(4), move(3), move(5)} {
		o.put(r)
	}
	got := o.take()
	want := []media.Record{move(2), key(4), move(5)}
	if len(got) != len(want) {
		t.Fatalf("queued %d records, want %d", len(got), len(want))
	}
	for i := range want {
		if !media.Equal(got[i], want[i]) {
			t.Fatalf("record %d is %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestAKeyGivesUpTheLinkRatherThanBeDropped(t *testing.T) {
	t.Parallel()
	o := newOutbox()
	for i := range keysBehind {
		if !o.put(key(uint16(i))) {
			t.Fatalf("gave up at %d keys", i)
		}
	}
	if o.put(key(1)) {
		t.Fatal("a key past the limit was taken as if the link kept up")
	}
	if !o.put(move(1)) {
		t.Fatal("a move gave up the link")
	}
	if n := len(o.take()); n != keysBehind {
		t.Fatalf("queued %d, want %d", n, keysBehind)
	}
}
