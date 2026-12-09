package logins

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

// fakeHost records what logins asks of the broker and answers from its maps.
type fakeHost struct {
	mu       sync.Mutex
	events   []emitted
	calls    []string
	runs     map[string]store.Run
	threads  map[string]store.Thread
	replaced chan struct{}
}

func newHost() *fakeHost {
	return &fakeHost{runs: map[string]store.Run{}, threads: map[string]store.Thread{}, replaced: make(chan struct{}, 4)}
}

func (h *fakeHost) note(format string, args ...any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls = append(h.calls, fmt.Sprintf(format, args...))
}

func (h *fakeHost) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	h.note("audit %s %s %v", actor, action, detail)
}

func (h *fakeHost) MachineName(_ context.Context, id string) string { return "name of " + id }

func (h *fakeHost) BackOnPrimary(context.Context) { h.note("back on primary") }

func (h *fakeHost) OwnRun(_ context.Context, d *computers.Machine, run string) (store.Run, error) {
	r, ok := h.runs[d.ID+"/"+run]
	if !ok {
		return store.Run{}, errors.New("not this computer's run")
	}
	return r, nil
}

func (h *fakeHost) Thread(_ context.Context, id string) (store.Thread, error) {
	t, ok := h.threads[id]
	if !ok {
		return store.Thread{}, errors.New("no such thread")
	}
	return t, nil
}

func (h *fakeHost) SetThreadState(_ context.Context, id, state, reason, fix string) store.Thread {
	h.note("state %s %s %q %q", id, state, reason, fix)
	return store.Thread{ID: id, State: state}
}

func (h *fakeHost) SetThreadSignIn(_ context.Context, id, signIn string) {
	h.note("sign-in %s %s", id, signIn)
}

func (h *fakeHost) ReplacePaused(context.Context) { h.replaced <- struct{}{} }

func (h *fakeHost) has(call string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Contains(h.calls, call)
}

func (h *fakeHost) only(t *testing.T) (string, *pb.StreamEvent) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.events) != 1 {
		t.Fatalf("%d events were emitted, want 1", len(h.events))
	}
	return h.events[0].stream, h.events[0].ev
}

func machine() *computers.Machine { return computers.NewMachine("m_1", "laptop", nil) }

func TestReportOfACodeShowsItInTheInbox(t *testing.T) {
	t.Parallel()
	h := newHost()
	err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: "codex", Code: "ABCD-1234", Url: "https://example.com/device", ExpiresMs: 99})
	if err != nil {
		t.Fatal(err)
	}
	stream, ev := h.only(t)
	if stream != eventlog.InboxStream || ev.Id != "login:codex:m_1" || ev.Kind != "login.required" {
		t.Fatalf("emitted %q on %q as %q", ev.Id, stream, ev.Kind)
	}
	lr := ev.GetLoginRequired()
	if lr.Harness != "codex" || lr.Machine != "m_1" || lr.MachineName != "name of m_1" || lr.Code != "ABCD-1234" || lr.Url != "https://example.com/device" || lr.ExpiresMs != 99 {
		t.Fatalf("the Inbox row is %v", lr)
	}
	if !h.has("audit m_1 login.required map[harness:codex]") {
		t.Fatalf("no audit of the sign-in: %v", h.calls)
	}
}

func TestReportDoneEndsTheInboxRowWithoutItsCode(t *testing.T) {
	t.Parallel()
	for _, ok := range []bool{true, false} {
		h := newHost()
		err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: "claude-code", Done: true, Ok: ok, Code: "LEFT", Url: "https://left.example", Run: "r_ignored"})
		if err != nil {
			t.Fatal(err)
		}
		_, ev := h.only(t)
		lr := ev.GetLoginRequired()
		if ev.Id != "login:claude-code:m_1" || lr.ExpiresMs != 1 || lr.Code != "" || lr.Url != "" {
			t.Fatalf("ok=%v: the ended row is %v", ok, lr)
		}
		if !h.has(fmt.Sprintf("audit m_1 login.done map[harness:claude-code ok:%v]", ok)) {
			t.Fatalf("ok=%v: audit is %v", ok, h.calls)
		}
	}
}

func TestReportForARunOfAnotherComputerIsRefused(t *testing.T) {
	t.Parallel()
	h := newHost()
	h.runs["m_other/r_1"] = store.Run{ID: "r_1", ThreadID: "t_1"}
	h.threads["t_1"] = store.Thread{ID: "t_1", State: "working"}
	if err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: "codex", Run: "r_1"}); err == nil {
		t.Fatal("a computer reported a sign-in for a run that is not its own")
	}
	if len(h.events) != 0 || len(h.calls) != 0 {
		t.Fatalf("the refused report still did something: %v %v", h.events, h.calls)
	}
}

func TestReportForARunLeavesItsThreadNeedingYou(t *testing.T) {
	t.Parallel()
	names := map[string]string{"codex": "ChatGPT", "opencode": "ChatGPT", "grok-build": "Grok", "claude-code": "Claude", "other-cli": "other-cli"}
	for harness, shown := range names {
		for _, state := range []string{"working", "review_ready"} {
			h := newHost()
			h.runs["m_1/r_1"] = store.Run{ID: "r_1", ThreadID: "t_1"}
			h.threads["t_1"] = store.Thread{ID: "t_1", State: state}
			if err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: harness, Run: "r_1"}); err != nil {
				t.Fatal(err)
			}
			if want := fmt.Sprintf("state t_1 needs_you %q %q", "Waiting for you to sign in to "+shown, ""); !h.has(want) {
				t.Fatalf("%s/%s: calls are %v, want %s", harness, state, h.calls, want)
			}
			if want := "sign-in t_1 login:" + harness + ":m_1"; !h.has(want) {
				t.Fatalf("%s/%s: calls are %v, want %s", harness, state, h.calls, want)
			}
			<-h.replaced
			if len(h.events) != 0 {
				t.Fatalf("a run's sign-in made its own Inbox row: %v", h.events)
			}
		}
	}
}

func TestReportForARunOfAWaitingThread(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		thread store.Thread
		want   []string
	}{
		{"waiting on another sign-in takes the new one", store.Thread{ID: "t_1", State: "needs_you", SignIn: "login:grok-build:m_1"}, []string{"sign-in t_1 login:codex:m_1"}},
		{"waiting on this sign-in already changes nothing", store.Thread{ID: "t_1", State: "needs_you", SignIn: "login:codex:m_1"}, nil},
		{"a finished thread is left alone", store.Thread{ID: "t_1", State: "done"}, nil},
	}
	for _, c := range cases {
		h := newHost()
		h.runs["m_1/r_1"] = store.Run{ID: "r_1", ThreadID: "t_1"}
		h.threads["t_1"] = c.thread
		if err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: "codex", Run: "r_1"}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(h.calls, c.want) {
			t.Errorf("%s: calls are %v, want %v", c.name, h.calls, c.want)
		}
	}
}

func TestReportForARunWhoseThreadIsGoneIsNoError(t *testing.T) {
	t.Parallel()
	h := newHost()
	h.runs["m_1/r_1"] = store.Run{ID: "r_1", ThreadID: "t_gone"}
	if err := New(h).Report(context.Background(), machine(), &pb.LoginReport{Harness: "codex", Run: "r_1"}); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 0 {
		t.Fatalf("calls are %v, want none", h.calls)
	}
}

func TestCoordinatorReportShowsItsOwnInboxRow(t *testing.T) {
	t.Parallel()
	h := newHost()
	New(h).CoordinatorReport(context.Background(), &pb.LoginReport{Harness: "claude-code", Code: "WXYZ", Url: "https://example.com/d", ExpiresMs: 7})
	stream, ev := h.only(t)
	lr := ev.GetLoginRequired()
	if stream != eventlog.InboxStream || ev.Id != "login:claude-code:coordinator" || ev.Kind != "login.required" {
		t.Fatalf("emitted %q on %q as %q", ev.Id, stream, ev.Kind)
	}
	if lr.Machine != "coordinator" || lr.MachineName != "Coordinator" || lr.Code != "WXYZ" || lr.Url != "https://example.com/d" || lr.ExpiresMs != 7 {
		t.Fatalf("the Inbox row is %v", lr)
	}
	if !slices.Equal(h.calls, []string{"audit coordinator login.required map[harness:claude-code]"}) {
		t.Fatalf("calls are %v", h.calls)
	}
}

func TestCoordinatorReportDoneSendsProjectsBackOnlyWhenSignedIn(t *testing.T) {
	t.Parallel()
	for _, ok := range []bool{true, false} {
		h := newHost()
		New(h).CoordinatorReport(context.Background(), &pb.LoginReport{Harness: "codex", Done: true, Ok: ok, Code: "LEFT", Url: "https://left.example", ExpiresMs: 500})
		_, ev := h.only(t)
		lr := ev.GetLoginRequired()
		if lr.Code != "" || lr.Url != "" || lr.ExpiresMs != 1 {
			t.Fatalf("ok=%v: the ended row is %v", ok, lr)
		}
		want := []string{fmt.Sprintf("audit coordinator login.done map[harness:codex ok:%v]", ok)}
		if ok {
			want = append(want, "back on primary")
		}
		if !slices.Equal(h.calls, want) {
			t.Fatalf("ok=%v: calls are %v, want %v", ok, h.calls, want)
		}
	}
}
