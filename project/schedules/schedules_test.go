package schedules

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

// fakeHost records what schedules ask of the rest of the broker.
type fakeHost struct {
	mu       sync.Mutex
	events   []emitted
	audits   []string
	started  []StartArgs
	canceled []string
	asked    []string
	tz       string
	startErr error
	// startedCh gets a value each time a thread is started, so a test can wait for a run that fires on its own.
	startedCh chan StartArgs
}

func newHost() *fakeHost { return &fakeHost{tz: "UTC", startedCh: make(chan StartArgs, 16)} }

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, _ any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, actor+" "+action)
}

func (h *fakeHost) TimeZone(context.Context) string { return h.tz }

func (h *fakeHost) ConnectionsSaved(context.Context, *pb.Schedule) {}

func (h *fakeHost) MachineName(_ context.Context, id string) string {
	if id == "" {
		return ""
	}
	return "name of " + id
}

func (h *fakeHost) StartThread(_ context.Context, a StartArgs) (*pb.Thread, error) {
	h.mu.Lock()
	h.started = append(h.started, a)
	err := h.startErr
	h.mu.Unlock()
	h.startedCh <- a
	if err != nil {
		return nil, err
	}
	return &pb.Thread{Id: "thr_for_" + a.ScheduleRun}, nil
}

func (h *fakeHost) AskSchedule(_ context.Context, sc *pb.Schedule, what string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked = append(h.asked, sc.Id+" "+what)
}

func (h *fakeHost) CancelRun(_ context.Context, machine, run, reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.canceled = append(h.canceled, machine+" "+run+" "+reason)
}

// kinds is the kinds of the events on a stream, in order.
func (h *fakeHost) kinds(stream string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events {
		if e.stream == stream {
			out = append(out, e.ev.Kind)
		}
	}
	return out
}

func (h *fakeHost) on(stream string) []*pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*pb.StreamEvent
	for _, e := range h.events {
		if e.stream == stream {
			out = append(out, e.ev)
		}
	}
	return out
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// newService is schedules with no database: for what answers before the store is asked.
func newService(h *fakeHost) *Service {
	return New(Config{}, nil, nil, nil, h, nil, quiet())
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
	if we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func TestOfTakesIdProjectStateAndNextRunFromTheRow(t *testing.T) {
	t.Parallel()
	next := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	sc := Of(store.Schedule{
		ID: "sch_row", ProjectID: "p_row", State: "paused", NextRunAt: pgval.Tsz(next),
		Body: []byte(`{"id":"sch_body","project":"p_body","state":"active","nextRunMs":"5","name":"Nightly","cron":"0 3 * * *","aFieldFromLater":true}`),
	})
	if sc.Id != "sch_row" || sc.Project != "p_row" || sc.State != "paused" || sc.NextRunMs != next.UnixMilli() {
		t.Errorf("row fields lost: %v", sc)
	}
	if sc.Name != "Nightly" || sc.Cron != "0 3 * * *" {
		t.Errorf("body fields lost: %v", sc)
	}
}

func TestOfABrokenBodyStillAnswersTheRow(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "{", `{"name":`, "[]", `{"timeoutS":"many"}`} {
		sc := Of(store.Schedule{ID: "sch_1", ProjectID: "p1", State: "active", Body: []byte(body)})
		if sc == nil || sc.Id != "sch_1" || sc.Project != "p1" || sc.NextRunMs != 0 {
			t.Errorf("body %q gave %v", body, sc)
		}
	}
}

func TestUpcomingListsAtMostFourFireTimesInTwoDays(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 1, 8, 30, 0, 0, time.UTC)
	at := func(day, hour int) int64 { return time.Date(2026, 3, day, hour, 0, 0, 0, time.UTC).UnixMilli() }
	cases := []struct {
		name string
		sc   *pb.Schedule
		want []int64
	}{
		{"hourly stops at four", &pb.Schedule{State: "active", Every: "1h", NextRunMs: at(1, 9)}, []int64{at(1, 9), at(1, 10), at(1, 11), at(1, 12)}},
		{"daily stops at two days", &pb.Schedule{State: "active", Cron: "0 9 * * *", Tz: "UTC", NextRunMs: at(1, 9)}, []int64{at(1, 9), at(2, 9)}},
		{"once fires once", &pb.Schedule{State: "active", AtMs: at(1, 9), NextRunMs: at(1, 9)}, []int64{at(1, 9)}},
		{"first run past two days", &pb.Schedule{State: "active", Every: "1h", NextRunMs: at(4, 9)}, nil},
		{"paused", &pb.Schedule{State: "paused", Every: "1h", NextRunMs: at(1, 9)}, nil},
		{"waiting for approval", &pb.Schedule{State: "pending_approval", Every: "1h", NextRunMs: at(1, 9)}, nil},
		{"no next run", &pb.Schedule{State: "active", Every: "1h"}, nil},
		{"a trigger that does not parse", &pb.Schedule{State: "active", Cron: "not cron", NextRunMs: at(1, 9)}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := upcoming(c.sc, now)
			if len(got) != len(c.want) {
				t.Fatalf("upcoming = %v, want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("upcoming[%d] = %v, want %v", i, time.UnixMilli(got[i]).UTC(), time.UnixMilli(c.want[i]).UTC())
				}
			}
		})
	}
}

func TestProto2IsACopyTheCallerCanChange(t *testing.T) {
	t.Parallel()
	in := &pb.Schedule{Id: "sch_1", Name: "Nightly", Secrets: []string{"A"}, Retries: 3}
	out := proto2(in)
	if !proto.Equal(in, out) {
		t.Fatalf("copy = %v, want %v", out, in)
	}
	out.Name, out.Secrets[0] = "Changed", "B"
	if in.Name != "Nightly" || in.Secrets[0] != "A" {
		t.Errorf("changing the copy changed the original: %v", in)
	}
	if got := proto2(nil); got == nil || got.Name != "" {
		t.Errorf("proto2(nil) = %v, want an empty schedule", got)
	}
}

func TestTriggerOfRefusesAScheduleWithNoTimeOrTwo(t *testing.T) {
	t.Parallel()
	bad := []*pb.Schedule{
		{},
		{Cron: "0 9 * * *", Every: "1h"},
		{Cron: "0 9 * *"},
		{Every: "10s"},
		{Every: "1h", Tz: "Mars/Olympus"},
	}
	for _, sc := range bad {
		if _, err := triggerOf(sc); err == nil {
			t.Errorf("%v was accepted", sc)
		}
	}
	if _, err := triggerOf(&pb.Schedule{Every: "15m"}); err != nil {
		t.Errorf("every 15m refused: %v", err)
	}
}

func TestRequestRefusesWhatIsNotAScheduleRequest(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	res, err := s.Request(context.Background(), "u1", &pb.Request{})
	wantCode(t, err, "bad_request")
	if res != nil {
		t.Errorf("response = %v", res)
	}
}

func TestSetRefusesAScheduleWithNoName(t *testing.T) {
	t.Parallel()
	h := newHost()
	s := newService(h)
	for _, in := range []*pb.Schedule{nil, {}, {Name: " \t\n", Kind: "agent", Goal: "x", Every: "1h"}} {
		sc, err := s.Set(context.Background(), "u1", in)
		wantCode(t, err, "bad_request")
		if sc != nil {
			t.Errorf("schedule = %v", sc)
		}
	}
	if len(h.events) != 0 {
		t.Errorf("a refused schedule emitted %d events", len(h.events))
	}
}
