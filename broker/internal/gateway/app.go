// Package gateway is the app socket: one signed-in connection, its requests routed to the features and its stream
// subscriptions.
package gateway

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"example.com/app/broker/internal/gateway/editor"
	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/internal/metrics"
	"example.com/app/broker/pkg/auth"
	"example.com/app/broker/pkg/credentials"
	"example.com/app/broker/pkg/logins"
	"example.com/app/broker/pkg/models"
	"example.com/app/project/desktops"
	"example.com/app/project/projects"
	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// App serves the app socket.
type App struct {
	q         *store.Queries
	log       Streams
	publicURL string
	host      Host
	Parts

	mu   sync.Mutex
	open map[*session]struct{}
}

// Parts are the control side's features the app's requests go to, and the project side.
type Parts struct {
	Credentials *credentials.Service
	Logins      *logins.Service
	Models      *models.Service
	Relay       *relay.Service
	Homes       *homes.Service
	Editor      *editor.Hub
	Project     Project
	// Logger notes each request that failed, with why; nil notes none.
	Logger *slog.Logger
}

// Project is the project side as the sockets see it: it answers the requests that are about projects and their
// work, and hears when an app or a computer comes or goes. The broker runs it in process today (side.Side).
type Project interface {
	Request(ctx context.Context, who auth.Identity, viewer desktops.Viewer, req *pb.Request) (res *pb.Response, ok bool, err error)
	ViewerGone(viewer desktops.Viewer)
	FromMachine(ctx context.Context, d *computers.Machine, req *pb.Request) (res *pb.Response, ok bool, err error)
	MachineOnline(ctx context.Context, d *computers.Machine)
	MachineGone(ctx context.Context, machine string)
}

// Host is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type Host interface {
	CreateSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error)
	Machines(ctx context.Context) ([]*pb.Machine, error)
	SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error
	SetRemoteDesktop(ctx context.Context, who auth.Identity, id string, on bool) error
	SetScreenSnapshots(ctx context.Context, who auth.Identity, id string, on bool) error
	SetMachineSettings(ctx context.Context, who auth.Identity, id string, want *pb.MachineSettings) error
	// RemoteWatch opens a computer's remote desktop for an app (ScreenLive) or leaves it (nil); RemoteAnswer
	// passes the app's answer.
	RemoteWatch(ctx context.Context, v desktops.Viewer, w *pb.RemoteWatch) (*pb.ScreenLive, error)
	RemoteAnswer(ctx context.Context, v desktops.Viewer, a *pb.RemoteAnswer) error
	ScopeMachine(ctx context.Context, who auth.Identity, id string, harnesses []string, hostScripts *bool) error
	DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error
	// SteppedUp says the session confirmed with its passkey a moment ago (or its owner has none yet).
	SteppedUp(ctx context.Context, who auth.Identity) bool
	SetMachineRole(ctx context.Context, who auth.Identity, id, role string) error
	// EditorOpen opens an editor on one of your computers. trees are the project's (nil when it names none).
	EditorOpen(ctx context.Context, who auth.Identity, req *pb.EditorOpen, trees []*pb.EditorTree) (*pb.EditorSession, error)
	// DescribeMachine sets what you wrote about a computer: nil leaves the description, or the labels, as they are.
	DescribeMachine(ctx context.Context, who auth.Identity, id string, description *string, labels *pb.MachineLabels) error
	RenameMachine(ctx context.Context, who auth.Identity, id, name string) error
	RepoList(ctx context.Context) (*pb.Repos, error)
	RegisterDevice(ctx context.Context, who auth.Identity, d *pb.DeviceRegister) error
	Settings(ctx context.Context) *pb.Settings
	// HostSignedIn says whether a computer that can host the coordinator may be signed in to this host's agent.
	HostSignedIn(ctx context.Context, h *pb.CoordinatorHost) bool
	SaveSettings(ctx context.Context, st *pb.Settings) error
	// SetBackupKey sets the key backups are sealed for; Backups lists them.
	SetBackupKey(ctx context.Context, who auth.Identity, key string) error
	Backups(ctx context.Context) (*pb.Backups, error)
	// BoxKey is the key a connected computer takes sealed messages on; RestoreBackup has a computer run a project
	// from its backup.
	BoxKey(machine string) (*pb.BoxKey, error)
	RestoreBackup(ctx context.Context, who auth.Identity, r *pb.BackupRestore) error
}

func New(q *store.Queries, log Streams, publicURL string, parts Parts, host Host) *App {
	return &App{q: q, log: log, publicURL: publicURL, host: host, Parts: parts, open: map[*session]struct{}{}}
}

func bad(format string, args ...any) error { return wire.Errf("bad_request", format, args...) }

// ViewerID, Who and Push make a session a desktops.Viewer.
func (a *session) ViewerID() string                             { return a.id }
func (a *session) Who() auth.Identity                           { return a.who }
func (a *session) Push(ctx context.Context, ev *pb.Event) error { return a.conn.Push(ctx, ev) }

// session is one signed-in app socket.
type session struct {
	id   string
	s    *App
	conn *wire.Conn
	who  auth.Identity
	mu   sync.Mutex
	subs map[string]*eventlog.Sub
	stop map[string]context.CancelFunc
}

func (s *App) Serve(w http.ResponseWriter, r *http.Request) {
	who, _ := auth.FromContext(r.Context())
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: originPatterns(s.publicURL)})
	if err != nil {
		return
	}
	a := &session{id: ids.New("v"), s: s, conn: wire.New(ws), who: who, subs: map[string]*eventlog.Sub{}, stop: map[string]context.CancelFunc{}}
	a.conn.OnRequest = a.answer
	s.mu.Lock()
	s.open[a] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.open, a)
		s.mu.Unlock()
	}()
	metrics.AppSocketOpen()
	defer metrics.AppSocketClosed()
	ctx := context.WithoutCancel(r.Context())
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = a.conn.Serve(ctx)
	a.closeAll()
}

// CloseAll ends every open app socket, as when the workspace they are in is removed.
func (s *App) CloseAll(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for a := range s.open {
		a.conn.Close(reason)
	}
}

func originPatterns(public string) []string {
	p := strings.TrimPrefix(strings.TrimPrefix(public, "https://"), "http://")
	return []string{strings.TrimRight(p, "/")}
}

func (a *session) closeAll() {
	a.mu.Lock()
	for st, ch := range a.subs {
		a.s.log.Unsubscribe(st, ch)
		a.stop[st]()
	}
	a.subs = map[string]*eventlog.Sub{}
	a.mu.Unlock()
	a.s.Project.ViewerGone(a)
}

func (a *session) subscribe(ctx context.Context, sub *pb.Subscribe) error {
	for _, c := range sub.Streams {
		if !validStream(c.Stream) {
			return bad("unknown stream %q", c.Stream)
		}
	}
	// The response follows each stream's replay, so a client knows when it has caught up.
	var ready []chan struct{}
	for _, c := range sub.Streams {
		a.unsubscribe([]string{c.Stream})
		ch := eventlog.NewSub(1024)
		a.s.log.Subscribe(c.Stream, ch)
		sctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		a.mu.Lock()
		a.subs[c.Stream] = ch
		a.stop[c.Stream] = cancel
		a.mu.Unlock()
		r := make(chan struct{})
		ready = append(ready, r)
		go a.pump(sctx, c.Stream, c.SinceSeq, ch, r)
	}
	for _, r := range ready {
		select {
		case <-r:
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
	return nil
}

func validStream(st string) bool {
	return st == eventlog.InboxStream || st == eventlog.FleetStream || st == projects.Stream || strings.HasPrefix(st, "chat:") || strings.HasPrefix(st, "thread:") || strings.HasPrefix(st, "schedules:") || strings.HasPrefix(st, "files:")
}

// replayWindow is how many stored events one replay query reads and folds.
const replayWindow = 5000

func (a *session) pump(ctx context.Context, stream string, since uint64, live *eventlog.Sub, ready chan struct{}) {
	last := since
	// The replay is folded (eventlog.Replay): one window of the stream at a time, up to the head as it stood when
	// the replay began. What came after that is on the live channel, or is a gap the loop below reads again.
	replay := func() {
		head, err := a.s.log.Head(ctx, stream)
		if err != nil {
			return
		}
		for last < head {
			upto := min(last+replayWindow, head)
			evs, err := a.s.log.Replay(ctx, stream, last, upto)
			if err != nil {
				return
			}
			for _, ev := range evs {
				if err := a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: ev}}); err != nil {
					return
				}
			}
			last = upto
		}
	}
	// A replay that fails is tried again at the next sign of life: the computer that keeps the stream may be away or
	// still connecting, and the app that follows it must get it once that computer is back.
	replay()
	close(ready)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.conn.Closed():
			return
		case <-live.Behind:
			// A live event was dropped while this app was slow, or the stream's computer is back: read what is
			// missing from the log.
			replay()
		case ev := <-live.C:
			if ev.Seq <= last {
				continue
			}
			if ev.Seq != last+1 {
				// A gap (dropped while busy): read it from the log.
				replay()
				continue
			}
			if err := a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: ev}}); err != nil {
				return
			}
			last = ev.Seq
		}
	}
}

func (a *session) unsubscribe(streams []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, st := range streams {
		if ch, ok := a.subs[st]; ok {
			a.s.log.Unsubscribe(st, ch)
			a.stop[st]()
			delete(a.subs, st)
			delete(a.stop, st)
		}
	}
}
