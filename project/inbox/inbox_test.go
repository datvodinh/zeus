package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"sync"
	"testing"
	"time"

	"example.com/app/project/policy"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

type emitted struct {
	stream string
	ev     *pb.StreamEvent
}

type call struct{ name, a, b, c string }

// fakeHost records what the inbox asks of the rest of the broker.
type fakeHost struct {
	mu       sync.Mutex
	events   []emitted
	calls    []call
	settings *pb.Settings
	rules    []policy.Rule
	egress   []string
	saved    [][]byte
	run      store.Run
	runErr   error
	// setState stands in for the thread hub: nil records only.
	setState func(id, state string)
	pushed   chan string
	// defaultBranch is what DefaultBranch answers.
	defaultBranch string
	// onAudit runs on each audit line; dead lists the calls made with a context already canceled.
	onAudit func()
	dead    []string
	// notStepped is a session that has not confirmed with its passkey lately.
	notStepped bool
}

func newHost() *fakeHost {
	return &fakeHost{settings: &pb.Settings{}, pushed: make(chan string, 16)}
}

func (h *fakeHost) record(name, a, b, c string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls = append(h.calls, call{name, a, b, c})
}

func (h *fakeHost) called(name string) []call {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []call
	for _, c := range h.calls {
		if c.name == name {
			out = append(out, c)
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

// live notes a call made with a canceled context, which a real host would drop.
func (h *fakeHost) live(ctx context.Context, name string) {
	if ctx.Err() != nil {
		h.mu.Lock()
		h.dead = append(h.dead, name)
		h.mu.Unlock()
	}
}

func (h *fakeHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	h.live(ctx, "emit "+stream)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, emitted{stream, ev})
	return ev
}

func (h *fakeHost) Audit(_ context.Context, actor, action string, detail any) {
	b, _ := json.Marshal(detail)
	h.record("audit", actor, action, string(b))
	if h.onAudit != nil {
		h.onAudit()
	}
}

func (h *fakeHost) Settings(context.Context) *pb.Settings {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.settings
}

func (h *fakeHost) AgentRules(context.Context) []policy.Rule { return h.rules }

func (h *fakeHost) Wake(_ context.Context, project, kind, env string) {
	h.record("wake", project, kind, env)
}

func (h *fakeHost) SetThreadState(ctx context.Context, id, state, _, _ string) store.Thread {
	h.live(ctx, "state")
	h.record("state", id, state, "")
	if h.setState != nil {
		h.setState(id, state)
	}
	return store.Thread{ID: id, State: state}
}

func (h *fakeHost) Deliver(ctx context.Context, thread, msg, trust string, _ bool) {
	h.live(ctx, "deliver")
	h.record("deliver", thread, msg, trust)
}

func (h *fakeHost) SaveRule(_ context.Context, rule []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.saved = append(h.saved, rule)
	return nil
}

func (h *fakeHost) savedRules(t *testing.T) []policy.Rule {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []policy.Rule
	for _, b := range h.saved {
		var r policy.Rule
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatalf("saved rule is not JSON: %v", err)
		}
		out = append(out, r)
	}
	return out
}

func (h *fakeHost) PushApproval(ap *pb.Approval) { h.pushed <- "approval:" + ap.Id }
func (h *fakeHost) PushQuestion(q *pb.Question)  { h.pushed <- "question:" + q.Id }

func (h *fakeHost) PushDecided(ctx context.Context, ap *pb.Approval, allowed bool) {
	h.live(ctx, "push_decided")
	h.record("push_decided", ap.Id, yes(allowed), "")
}

func (h *fakeHost) ConnectionAllowed(_ context.Context, ap *pb.Approval) {
	h.record("connection_allowed", ap.Id, ap.Thread, ap.Detail)
}

func (h *fakeHost) PeerDecided(ctx context.Context, ap *pb.Approval, allowed bool, scope string) {
	h.live(ctx, "peer_decided")
	h.record("peer_decided", ap.Id, yes(allowed), scope)
}

func (h *fakeHost) ThreadEgress(context.Context, string) []string { return h.egress }

func (h *fakeHost) DefaultBranch(_ context.Context, project string) string {
	h.record("default_branch", project, "", "")
	return h.defaultBranch
}

func (h *fakeHost) ScheduleDecided(ctx context.Context, pattern, status, by, asked string) {
	h.live(ctx, "schedule_decided")
	h.record("schedule_decided", pattern, status, by+"|"+asked)
}

func (h *fakeHost) RepositoryDecided(ctx context.Context, approval string, keep bool, by string) {
	h.live(ctx, "repository_decided")
	h.record("repository_decided", approval, strconv.FormatBool(keep), by)
}

func (h *fakeHost) DecideMachine(ctx context.Context, _ who.Identity, id, decision string) error {
	h.live(ctx, "decide_machine")
	h.record("decide_machine", id, decision, "")
	return nil
}

func (h *fakeHost) SteppedUp(context.Context, who.Identity) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return !h.notStepped
}

func (h *fakeHost) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	return &pb.Machine{Id: m.ID, Name: m.Name}
}

func (h *fakeHost) OwnRun(context.Context, *computers.Machine, string) (store.Run, error) {
	return h.run, h.runErr
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// newService is an inbox with no database: for what answers before the store is asked.
func newService(h *fakeHost) *Service {
	return New(Config{ApprovalTTL: time.Minute, QuestionWait: time.Minute}, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), h)
}

// wantCode fails unless err is a wire error with this code.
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

func waitPush(t *testing.T, h *fakeHost) string {
	t.Helper()
	select {
	case v := <-h.pushed:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("no push in 5s")
		return ""
	}
}

func TestEnvelopeIsJSONWithEveryField(t *testing.T) {
	t.Parallel()
	var got map[string]string
	if err := json.Unmarshal([]byte(envelope("question", "q_1", "thread", "relay", `Fix "it"`, "a\nb")), &got); err != nil {
		t.Fatalf("envelope is not JSON: %v", err)
	}
	want := map[string]string{"kind": "question", "id": "q_1", "from": "thread", "trust": "relay", "name": `Fix "it"`, "text": "a\nb"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("envelope has %d fields, want %d", len(got), len(want))
	}
}

func TestBadIsABadRequest(t *testing.T) {
	t.Parallel()
	err := bad("answer %d is empty", 2)
	wantCode(t, err, "bad_request")
	if err.Error() != "bad_request: answer 2 is empty" {
		t.Errorf("message = %q", err.Error())
	}
}
