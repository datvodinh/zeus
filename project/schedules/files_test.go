package schedules

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestRenderThenParseKeepsWhatSetKeeps(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC).UnixMilli()
	cases := []*pb.Schedule{
		{
			Id: "sch_1", Name: "Nightly: build & \"test\"", Kind: "script", Cron: "0 3 * * 1-5", Tz: "Europe/Paris", Run: "make test\nmake lint",
			Runtime: "host", Env: "staging", Machine: "m1", TimeoutS: 90, Retries: 4, Overlap: "queue", Catchup: "all:2h", Notify: "always",
			Secrets: []string{"A", "B"}, Egress: []string{"example.com"}, Commands: []string{"gh"}, State: "paused",
		},
		{Id: "sch_2", Name: "Every hour", Kind: "agent", Every: "1h", Goal: "Look at the queue", State: "active"},
		{Id: "sch_3", Name: "Once", Kind: "agent", AtMs: at, Goal: "Ship", State: "active"},
		{Id: "sch_4", Name: "No retries", Kind: "agent", Every: "1h", Goal: "Once only", Retries: 0, State: "active"},
	}
	for _, in := range cases {
		t.Run(in.Name, func(t *testing.T) {
			t.Parallel()
			got, err := parse(render(in))
			if err != nil {
				t.Fatalf("parse(render): %v\n%s", err, render(in))
			}
			if !proto.Equal(got, in) {
				t.Errorf("round trip changed the schedule:\n got %v\nwant %v", got, in)
			}
		})
	}
}

func TestRenderLeavesOutWhatTheFileDoesNotOwn(t *testing.T) {
	t.Parallel()
	body := string(render(&pb.Schedule{
		Id: "sch_1", Project: "p1", Name: "Nightly", Kind: "agent", Every: "1h", Goal: "x", State: "active", CreatedBy: "coordinator",
		ApprovedBy: "Ada", NextRunMs: 5, LastState: "failed", Label: "every hour", PausedMs: 9,
	}))
	for _, absent := range []string{"state:", "project", "approved", "next", "last", "label", "paused", "cron:", "at:"} {
		if strings.Contains(body, absent) {
			t.Errorf("file holds %q:\n%s", absent, body)
		}
	}
	for _, present := range []string{"id: sch_1", "name: Nightly", "by: coordinator", "retries: 0"} {
		if !strings.Contains(body, present) {
			t.Errorf("file lacks %q:\n%s", present, body)
		}
	}
}

func TestParseStateOnlyAFileCanPauseNeverLeavePending(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"": "active", "active": "active", "paused": "paused", "pending_approval": "active", "deleted": "active", "PAUSED": "active",
	}
	for in, want := range cases {
		sc, err := parse([]byte("name: n\nkind: agent\nstate: " + in + "\n"))
		if err != nil {
			t.Fatalf("state %q: %v", in, err)
		}
		if sc.State != want {
			t.Errorf("state %q read as %q, want %q", in, sc.State, want)
		}
	}
}

func TestParseRefusesWhatIsNotAScheduleFile(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"a tab for indent":       "name: n\n\tkind: agent\n",
		"an unclosed quote":      `name: "n` + "\n",
		"an unclosed list":       "secrets: [a, b\n",
		"a list for the name":    "name: [a, b]\n",
		"a map for the timeout":  "timeout: {a: 1}\n",
		"words for the timeout":  "timeout: soon\n",
		"a timeout too large":    "timeout: 99999999999999999999\n",
		"a scalar for a list":    "secrets: one\n",
		"a date that is no date": "name: n\nat: tomorrow at nine\n",
		"a date without a zone":  "name: n\nat: 2026-03-01 09:00\n",
		"a list at the top":      "- a\n- b\n",
		"a truncated document":   "name: n\nkind: agent\negress:\n  - [",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sc, err := parse([]byte(body))
			if err == nil {
				t.Errorf("accepted as %v", sc)
			}
			if sc != nil {
				t.Errorf("a refused file still gave %v", sc)
			}
		})
	}
}

func TestParseAnEmptyOrUnknownFileIsAnEmptySchedule(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "\n\n", "# only a comment\n", "color: blue\nshape: round\n"} {
		sc, err := parse([]byte(body))
		if err != nil {
			t.Fatalf("%q: %v", body, err)
		}
		if sc.Name != "" || sc.Kind != "" || sc.State != "active" {
			t.Errorf("%q gave %v", body, sc)
		}
	}
}

func TestParseAHugeFileDoesNotPanic(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("name: big\nkind: script\nrun: |\n")
	for range 20000 {
		b.WriteString("  echo " + strings.Repeat("x", 80) + "\n")
	}
	b.WriteString("secrets:\n")
	for range 5000 {
		b.WriteString("  - SECRET\n")
	}
	sc, err := parse([]byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Secrets) != 5000 || len(sc.Run) < 20000*80 {
		t.Errorf("secrets = %d, run = %d bytes", len(sc.Secrets), len(sc.Run))
	}
	if _, err := parse([]byte(strings.Repeat("[", 100000))); err == nil {
		t.Error("100000 open brackets were accepted")
	}
}

func TestNewPathIsTheNameUnlessItIsTaken(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	cases := []struct {
		name  string
		sc    *pb.Schedule
		taken []string
		want  string
	}{
		{"the name as a slug", &pb.Schedule{Id: "sch_abcdef123456", Name: "Nightly Build!"}, nil, Folder + "nightly-build.yaml"},
		{"taken: the id's tail is added", &pb.Schedule{Id: "sch_abcdef123456", Name: "Nightly Build!"}, []string{Folder + "nightly-build.yaml"}, Folder + "nightly-build-123456.yaml"},
		{"a name with no letters: the id's tail", &pb.Schedule{Id: "sch_abcdef123456", Name: "!!!"}, nil, Folder + "123456.yaml"},
		{"a short id is used whole", &pb.Schedule{Id: "s1", Name: ""}, nil, Folder + "s1.yaml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			taken := map[string]bool{}
			for _, p := range c.taken {
				taken[p] = true
			}
			if got := s.newPath(c.sc, taken); got != c.want {
				t.Errorf("newPath = %q, want %q", got, c.want)
			}
		})
	}
}

func TestLockLetsOneSyncAProjectRunAtATime(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	var inside, most atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			unlock := s.lock("p1")
			defer unlock()
			n := inside.Add(1)
			if n > most.Load() {
				most.Store(n)
			}
			inside.Add(-1)
		})
	}
	wg.Wait()
	if most.Load() != 1 {
		t.Errorf("%d syncs of one project ran together", most.Load())
	}
	unlock := s.lock("p1")
	done := make(chan struct{})
	go func() { s.lock("p2")(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("another project's sync waited on p1's")
	}
	unlock()
}

func TestWithoutAStateWriterTheFilePassesDoNothing(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	s.mirrorNow(context.Background(), "p1")
	done := make(chan struct{})
	go func() { s.FilesLoop(context.Background(), time.Hour); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("FilesLoop kept running with no files to keep")
	}
}
