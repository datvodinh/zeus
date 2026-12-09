package homes

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/protodelim"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestHeadReadsTheSeqTheComputerAnswers(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	answer := ""
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if fr.Kind != tunnel.KindStreamHead || fr.Stream != "thread:t1" {
			return nil, nil
		}
		return []byte(answer), nil
	})
	answer = "18446744073709551615"
	if got, err := s.Head(t.Context(), "m1", "thread:t1"); err != nil || got != 18446744073709551615 {
		t.Fatalf("head = %d, %v", got, err)
	}
	for _, bad := range []string{"", "-1", "12x", "18446744073709551616", " 4"} {
		answer = bad
		if got, err := s.Head(t.Context(), "m1", "thread:t1"); err == nil {
			t.Errorf("head of answer %q = %d, want an error", bad, got)
		}
	}
}

func delimited(t *testing.T, evs ...*pb.StreamEvent) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, ev := range evs {
		if _, err := protodelim.MarshalTo(&buf, ev); err != nil {
			t.Fatalf("marshal: %v", err)
		}
	}
	return buf.Bytes()
}

func TestReplayAsksForTheWindowAndReadsEveryEvent(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	whole := delimited(t, &pb.StreamEvent{Id: "a", Seq: 3}, &pb.StreamEvent{Id: "b", Seq: 4}, &pb.StreamEvent{Id: "c", Seq: 7})
	var answer []byte
	f.answers(func(*pb.HostFrame) ([]byte, error) { return answer, nil })

	answer = whole
	got, err := s.Replay(t.Context(), "m1", "chat:p1", 2, 7)
	if err != nil || len(got) != 3 || got[0].Id != "a" || got[1].Seq != 4 || got[2].Id != "c" {
		t.Fatalf("replay = %v, %v", got, err)
	}
	asked := f.frames(tunnel.KindStreamReplay)
	var w tunnel.Window
	if len(asked) != 1 || asked[0].Stream != "chat:p1" || json.Unmarshal(asked[0].Body, &w) != nil || w.After != 2 || w.Upto != 7 {
		t.Fatalf("the computer was asked %v (window %+v)", asked, w)
	}

	answer = nil
	if got, err := s.Replay(t.Context(), "m1", "chat:p1", 0, 0); err != nil || len(got) != 0 {
		t.Fatalf("an empty answer = %v, %v; want no events", got, err)
	}
	bad := map[string][]byte{
		"cut inside an event":     whole[:len(whole)-2],
		"a length with no event":  {0x05},
		"a length past the limit": {0xff, 0xff, 0xff, 0xff, 0x7f},
		"bytes that are no event": {0x03, 0xff, 0xff, 0xff},
	}
	for name, body := range bad {
		answer = body
		if got, err := s.Replay(t.Context(), "m1", "chat:p1", 0, 9); err == nil {
			t.Errorf("%s: replay = %v, want an error", name, got)
		}
	}
}

// watched is the newest list of followed streams the computer was told.
func watched(t *testing.T, f *far) []string {
	t.Helper()
	frames := f.frames(tunnel.KindWatched)
	if len(frames) == 0 {
		return nil
	}
	var names []string
	if err := json.Unmarshal(frames[len(frames)-1].Body, &names); err != nil {
		t.Fatalf("watched list: %v", err)
	}
	slices.Sort(names)
	return names
}

func TestRunningComputersAreToldWhichStreamsAppsFollow(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	a, b, c := eventlog.NewSub(1), eventlog.NewSub(1), eventlog.NewSub(1)
	s.Subscribe("chat:p1", a)
	eventually(t, "told chat:p1", func() bool { return slices.Equal(watched(t, f), []string{"chat:p1"}) })
	s.Subscribe("chat:p1", b)
	s.Subscribe("thread:t1", c)
	eventually(t, "told both streams", func() bool { return slices.Equal(watched(t, f), []string{"chat:p1", "thread:t1"}) })
	s.Unsubscribe("chat:p1", a)
	s.Unsubscribe("thread:t1", c)
	eventually(t, "chat:p1 stays while one app follows it", func() bool { return slices.Equal(watched(t, f), []string{"chat:p1"}) })
	s.Unsubscribe("chat:p1", b)
	eventually(t, "told nothing is followed", func() bool {
		frames := f.frames(tunnel.KindWatched)
		return len(frames) > 0 && string(frames[len(frames)-1].Body) == "[]"
	})
}

func TestUnsubscribingWhatWasNeverFollowedIsQuiet(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	s.Unsubscribe("chat:p1", eventlog.NewSub(1))
	s.mu.Lock()
	n := len(s.subs)
	s.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d streams followed after an unsubscribe of nothing", n)
	}
}

func TestRunAsksTheComputerThatHoldsIt(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	s.remember("run", "r1", "m1")
	s.remember("run", "r2", "m1")
	s.remember("run", "mine", "")
	f.answers(func(fr *pb.HostFrame) ([]byte, error) {
		if fr.Kind != tunnel.KindRunInfo {
			return []byte("no"), nil
		}
		if string(fr.Body) == "r2" {
			return []byte(`{"run":`), nil
		}
		return []byte(`{"run":{"ID":"r1","ThreadID":"t1"},"thread":{"ID":"t1","ProjectID":"p1"}}`), nil
	})
	info, err := s.Run(t.Context(), "r1")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if info.Run.ID != "r1" || info.Run.ThreadID != "t1" || info.Thread.ID != "t1" || info.Thread.ProjectID != "p1" {
		t.Fatalf("run info = %+v, want the computer's rows", info)
	}
	if _, err := s.Run(t.Context(), "r2"); err == nil {
		t.Fatal("a cut answer was read as a run")
	}
	for _, id := range []string{"mine", "nobody's", ""} {
		_, err := s.Run(t.Context(), id)
		_ = wantCode(t, err, "not_found")
	}
}

func TestAppendGoesToTheComputerThatHoldsTheStream(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "m1")
	s.remember("thread", "t1", "m1")
	s.remember("thread", "mine", "")
	s.remember("thread", "away", "gone")
	ev := &pb.StreamEvent{Id: "e1", Kind: "screen.driver"}
	if !s.Append(t.Context(), "thread:t1", ev) {
		t.Fatal("a stream on a computer was called the broker's own")
	}
	eventually(t, "the event reached the computer", func() bool { return len(f.frames(tunnel.KindAppend)) == 1 })
	got := f.frames(tunnel.KindAppend)[0]
	if got.Stream != "thread:t1" || !bytes.Equal(got.Body, marshal(t, ev)) {
		t.Fatalf("frame = %v", got)
	}
	if s.Append(t.Context(), "thread:mine", ev) || s.Append(t.Context(), "inbox", ev) {
		t.Fatal("the broker's own stream was called a computer's")
	}
	// The stream is a computer's even while it is away: the broker must not append to its own log.
	if !s.Append(t.Context(), "thread:away", ev) {
		t.Fatal("a stream of a computer that is away was called the broker's own")
	}
	if n := len(f.frames(tunnel.KindAppend)); n != 1 {
		t.Fatalf("the computer took %d appends, want 1", n)
	}
}
