package gateway

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"

	"example.com/app/broker/internal/gateway/editor"
	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/common/relaytoken"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

var ada = auth.Identity{UserID: "u_ada", Name: "Ada", Workspace: "w_1"}

func wantCode(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("err = %v, want a %s", err, code)
	}
	return we
}

// calls is what a fake was asked, in order.
type calls struct {
	mu   sync.Mutex
	list []string
	// fail is the error each named call returns.
	fail map[string]error
}

func (c *calls) did(name, format string, args ...any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	line := name
	if format != "" {
		line += " " + fmt.Sprintf(format, args...)
	}
	c.list = append(c.list, line)
	return c.fail[name]
}

func (c *calls) all() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.list)
}

func deref[T any](p *T) any {
	if p == nil {
		return "-"
	}
	return *p
}

// fakeHost is the rest of the broker as the app socket sees it.
type fakeHost struct {
	calls
	settings *pb.Settings
	signedIn map[string]bool
	// notStepped is a session that has not confirmed with its passkey lately.
	notStepped bool
}

func (h *fakeHost) SteppedUp(context.Context, auth.Identity) bool { return !h.notStepped }

func (h *fakeHost) CreateSetupCode(_ context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error) {
	return &pb.SetupCode{Code: "code-for-" + req.Name}, h.did("CreateSetupCode", "%s", req.Name)
}

func (h *fakeHost) Machines(context.Context) ([]*pb.Machine, error) {
	return []*pb.Machine{{Id: "m_1"}, {Id: "m_2"}}, h.did("Machines", "")
}

func (h *fakeHost) SetHostScreen(_ context.Context, who auth.Identity, id string, screen, agents *bool) error {
	return h.did("SetHostScreen", "%s %s screen=%v agents=%v", who.UserID, id, deref(screen), deref(agents))
}

func (h *fakeHost) SetMachineSettings(_ context.Context, who auth.Identity, id string, want *pb.MachineSettings) error {
	return h.did("SetMachineSettings", "%s %s editor=%s", who.UserID, id, want.GetEditor())
}

func (h *fakeHost) SetScreenSnapshots(_ context.Context, who auth.Identity, id string, on bool) error {
	return h.did("SetScreenSnapshots", "%s %s on=%v", who.UserID, id, on)
}

func (h *fakeHost) SetRemoteDesktop(_ context.Context, who auth.Identity, id string, on bool) error {
	return h.did("SetRemoteDesktop", "%s %s on=%v", who.UserID, id, on)
}

func (h *fakeHost) RemoteWatch(context.Context, desktops.Viewer, *pb.RemoteWatch) (*pb.ScreenLive, error) {
	return nil, nil
}

func (h *fakeHost) RemoteAnswer(context.Context, desktops.Viewer, *pb.RemoteAnswer) error { return nil }

func (h *fakeHost) ScopeMachine(_ context.Context, who auth.Identity, id string, harnesses []string, hostScripts *bool) error {
	return h.did("ScopeMachine", "%s %s harnesses=%v scripts=%v", who.UserID, id, harnesses, deref(hostScripts))
}

func (h *fakeHost) DecideMachine(_ context.Context, who auth.Identity, id, decision string) error {
	return h.did("DecideMachine", "%s %s %s", who.UserID, id, decision)
}

func (h *fakeHost) SetMachineRole(_ context.Context, who auth.Identity, id, role string) error {
	return h.did("SetMachineRole", "%s %s %s", who.UserID, id, role)
}

func (h *fakeHost) EditorOpen(_ context.Context, who auth.Identity, req *pb.EditorOpen, _ []*pb.EditorTree) (*pb.EditorSession, error) {
	return &pb.EditorSession{Id: "ed_1", Machine: req.Machine}, h.did("EditorOpen", "%s %s", who.UserID, req.Machine)
}

func (h *fakeHost) DescribeMachine(_ context.Context, who auth.Identity, id string, description *string, labels *pb.MachineLabels) error {
	return h.did("DescribeMachine", "%s %s description=%v labels=%v", who.UserID, id, deref(description), labels != nil)
}

func (h *fakeHost) RenameMachine(_ context.Context, who auth.Identity, id, name string) error {
	return h.did("RenameMachine", "%s %s %s", who.UserID, id, name)
}

func (h *fakeHost) RepoList(context.Context) (*pb.Repos, error) {
	return &pb.Repos{}, h.did("RepoList", "")
}

func (h *fakeHost) RegisterDevice(_ context.Context, who auth.Identity, d *pb.DeviceRegister) error {
	return h.did("RegisterDevice", "%s %s", who.UserID, d.Token)
}

func (h *fakeHost) Settings(context.Context) *pb.Settings {
	_ = h.did("Settings", "")
	return h.settings
}

func (h *fakeHost) HostSignedIn(_ context.Context, c *pb.CoordinatorHost) bool {
	return h.signedIn[c.Harness]
}

func (h *fakeHost) SaveSettings(_ context.Context, st *pb.Settings) error {
	return h.did("SaveSettings", "%s", st.TimeZone)
}

func (h *fakeHost) SetBackupKey(_ context.Context, who auth.Identity, key string) error {
	return h.did("SetBackupKey", "%s %s", who.UserID, key)
}

func (h *fakeHost) Backups(context.Context) (*pb.Backups, error) {
	return &pb.Backups{PublicKey: "age1key"}, h.did("Backups", "")
}

func (h *fakeHost) BoxKey(machine string) (*pb.BoxKey, error) {
	return &pb.BoxKey{Machine: machine}, h.did("BoxKey", "%s", machine)
}

func (h *fakeHost) RestoreBackup(_ context.Context, who auth.Identity, r *pb.BackupRestore) error {
	return h.did("RestoreBackup", "%s %s on %s", who.UserID, r.Project, r.Machine)
}

// fakeProject is the project side. request and fromMachine answer; nil means "not mine".
type fakeProject struct {
	calls
	request     func(who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error)
	fromMachine func(d *computers.Machine, req *pb.Request) (*pb.Response, bool, error)
	gone        chan desktops.Viewer
}

func (p *fakeProject) Request(_ context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
	_ = p.did("Request", "%s", wire.MethodName(req))
	if p.request == nil {
		return nil, false, nil
	}
	return p.request(who, viewer, req)
}

func (p *fakeProject) ViewerGone(viewer desktops.Viewer) {
	_ = p.did("ViewerGone", "")
	if p.gone != nil {
		p.gone <- viewer
	}
}

func (p *fakeProject) FromMachine(_ context.Context, d *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
	_ = p.did("FromMachine", "%s %s", d.ID, wire.MethodName(req))
	if p.fromMachine == nil {
		return nil, false, nil
	}
	return p.fromMachine(d, req)
}

func (p *fakeProject) MachineOnline(_ context.Context, d *computers.Machine) {
	_ = p.did("MachineOnline", "%s", d.ID)
}

func (p *fakeProject) MachineGone(_ context.Context, machine string) {
	_ = p.did("MachineGone", "%s", machine)
}

func (p *fakeProject) MachineLost(_ context.Context, machine, why string) {
	_ = p.did("MachineLost", "%s: %s", machine, why)
}

// fakeSigner signs nothing real: no test here reads the token.
type fakeSigner struct{}

func (fakeSigner) RelayToken(c relaytoken.Claims) (string, error) { return "token-" + c.ID, nil }

// fakeLink is a computer's socket that keeps what was pushed to it.
type fakeLink struct {
	mu     sync.Mutex
	events []*pb.Event
	closed []string
}

func (l *fakeLink) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, ev)
	return nil
}

func (l *fakeLink) Close(reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = append(l.closed, reason)
}

// rig is an app socket's App over fakes, with no database: what a test touches must not reach one.
type rig struct {
	app     *App
	host    *fakeHost
	project *fakeProject
	streams *fakeStreams
	online  *computers.Online
}

func newRig(t *testing.T) *rig {
	t.Helper()
	hub, err := editor.New(editor.Config{}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{host: &fakeHost{}, project: &fakeProject{}, streams: newFakeStreams(), online: computers.NewOnline()}
	parts := Parts{
		Relay:   relay.New(fakeSigner{}, r.online, 0),
		Homes:   homes.New(nil, r.online, eventlog.New(nil), eventlog.InboxStream, "projects", nil, quiet()),
		Editor:  hub,
		Project: r.project,
	}
	r.app = New(store.New(nil), r.streams, "https://app.example.com/", parts, r.host)
	return r
}

// as is a signed-in session with no socket: enough for every request that pushes nothing.
func (r *rig) as(who auth.Identity) *session {
	return &session{id: "v_test", s: r.app, who: who, subs: map[string]*eventlog.Sub{}, stop: map[string]context.CancelFunc{}}
}

// fakeStreams is the event log as the app socket reads it.
type fakeStreams struct {
	mu      sync.Mutex
	stored  map[string][]*pb.StreamEvent
	head    map[string]uint64
	headErr error
	replays []string
	subs    map[string][]*eventlog.Sub
	left    chan string
}

func newFakeStreams() *fakeStreams {
	return &fakeStreams{stored: map[string][]*pb.StreamEvent{}, head: map[string]uint64{}, subs: map[string][]*eventlog.Sub{}, left: make(chan string, 64)}
}

// store keeps events seq from..to on a stream.
func (f *fakeStreams) store(stream string, from, to uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for seq := from; seq <= to; seq++ {
		f.stored[stream] = append(f.stored[stream], &pb.StreamEvent{Stream: stream, Seq: seq, Kind: "test"})
	}
}

func (f *fakeStreams) Head(_ context.Context, stream string) (uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.headErr != nil {
		return 0, f.headErr
	}
	if h, ok := f.head[stream]; ok {
		return h, nil
	}
	var head uint64
	for _, ev := range f.stored[stream] {
		head = max(head, ev.Seq)
	}
	return head, nil
}

func (f *fakeStreams) Replay(_ context.Context, stream string, after, upto uint64) ([]*pb.StreamEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replays = append(f.replays, fmt.Sprintf("%s %d-%d", stream, after, upto))
	var out []*pb.StreamEvent
	for _, ev := range f.stored[stream] {
		if ev.Seq > after && ev.Seq <= upto {
			out = append(out, ev)
		}
	}
	return out, nil
}

func (f *fakeStreams) Subscribe(stream string, sub *eventlog.Sub) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs[stream] = append(f.subs[stream], sub)
}

func (f *fakeStreams) Unsubscribe(stream string, sub *eventlog.Sub) {
	f.mu.Lock()
	f.subs[stream] = slices.DeleteFunc(f.subs[stream], func(s *eventlog.Sub) bool { return s == sub })
	f.mu.Unlock()
	f.left <- stream
}

func (f *fakeStreams) following(stream string) []*eventlog.Sub {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.subs[stream])
}
