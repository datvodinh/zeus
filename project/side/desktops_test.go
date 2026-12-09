package side

import (
	"context"
	"errors"
	"testing"

	"example.com/app/project/desktops"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// fakeElsewhere is another place that holds records: the run and thread it has, and the streams it takes.
type fakeElsewhere struct {
	run      store.Run
	thread   store.Thread
	err      error
	takes    bool
	appended []string
}

func (e *fakeElsewhere) Run(context.Context, string) (store.Run, store.Thread, error) {
	return e.run, e.thread, e.err
}

func (e *fakeElsewhere) Append(_ context.Context, stream string, _ *pb.StreamEvent) bool {
	e.appended = append(e.appended, stream)
	return e.takes
}

func TestDesktopEventOfAThreadHeldElsewhereGoesThere(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	e := &fakeElsewhere{takes: true}
	s.elsewhere = e
	ev := &pb.StreamEvent{Id: "run_1:screen"}
	if got := (desktopsHost{s}).Emit(context.Background(), "thread:t1", ev); got != ev {
		t.Fatalf("got %v, want the event as it was sent", got)
	}
	if len(e.appended) != 1 || e.appended[0] != "thread:t1" {
		t.Fatalf("the other place was asked for %v", e.appended)
	}
}

func TestDesktopRunComesFromElsewhereWhenItIsNotHere(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	s.elsewhere = &fakeElsewhere{run: store.Run{ID: "run_1", ThreadID: "t1"}, thread: store.Thread{ID: "t1", Title: "Fix login"}}
	r, th, err := (desktopsHost{s}).Run(context.Background(), "run_1")
	if err != nil || r.ID != "run_1" || th.Title != "Fix login" {
		t.Fatalf("got %+v, %+v, %v", r.ID, th.Title, err)
	}
	boom := errors.New("no place holds it")
	s.elsewhere = &fakeElsewhere{err: boom}
	if _, _, err := (desktopsHost{s}).Run(context.Background(), "run_1"); !errors.Is(err, boom) {
		t.Fatalf("got %v, want the other place's error", err)
	}
}

func TestDesktopRunThatIsNowhereIsAnError(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	if _, _, err := (desktopsHost{s}).Run(context.Background(), "run_nowhere"); err == nil {
		t.Fatal("a run no place holds was found")
	}
}

func TestDesktopFactsReadTheScreenSwitches(t *testing.T) {
	t.Parallel()
	cases := []struct {
		facts string
		want  desktops.Facts
	}{
		{``, desktops.Facts{}},
		{`not json`, desktops.Facts{}},
		{`{"desktops":true}`, desktops.Facts{Desktops: true}},
		{`{"hostScreen":true}`, desktops.Facts{HostScreen: true}},
		{`{"hostOn":true,"agentsOnHost":true}`, desktops.Facts{}},
		{`{"hostScreen":true,"hostOn":true}`, desktops.Facts{HostScreen: true, HostOn: true}},
		{`{"hostScreen":true,"agentsOnHost":true}`, desktops.Facts{HostScreen: true}},
		{`{"desktops":true,"hostScreen":true,"hostOn":true,"agentsOnHost":true}`, desktops.Facts{Desktops: true, HostScreen: true, HostOn: true, AgentsOnHost: true}},
	}
	for _, c := range cases {
		if got := (desktopsHost{}).Facts(store.Machine{Facts: []byte(c.facts)}); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.facts, got, c.want)
		}
	}
}

func TestCaptionScreenNeedsAComputerStep(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	evs := []*pb.StreamEvent{
		{Body: &pb.StreamEvent_Step{Step: &pb.Step{Kind: "shell", Label: "ls"}}},
		{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "hi"}}},
		{},
	}
	s.captionScreen(context.Background(), store.Run{ID: "run_1", ThreadID: "t1"}, evs)
	s.captionScreen(context.Background(), store.Run{ID: "run_1", ThreadID: "t1"}, nil)
}
