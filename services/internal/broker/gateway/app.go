// Package gateway is the app socket: one signed-in connection, its requests routed to the features and its stream
// subscriptions.
package gateway

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/chat"
	"example.com/app/services/internal/broker/credentials"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/desktops"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/files"
	"example.com/app/services/internal/broker/forge"
	"example.com/app/services/internal/broker/inbox"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/models"
	"example.com/app/services/internal/broker/nodes"
	"example.com/app/services/internal/broker/projects"
	"example.com/app/services/internal/broker/relay"
	"example.com/app/services/internal/broker/schedules"
	"example.com/app/services/internal/broker/sessions"
	"example.com/app/services/internal/broker/threads"
	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/common/wire"
)

// App serves the app socket.
type App struct {
	q         *store.Queries
	log       *eventlog.Log
	publicURL string
	host      Host
	Parts
}

// Parts are the broker's features the app's requests go to.
type Parts struct {
	Agents      *agents.Service
	Credentials *credentials.Service
	Desktops    *desktops.Service
	Files       *files.Service
	Forge       *forge.Service
	Hub         *threads.Hub
	Inbox       *inbox.Service
	Logins      *logins.Service
	Messages    *chat.Messages
	Models      *models.Service
	Nodes       *nodes.Service
	Projects    *projects.Service
	Relay       *relay.Service
	Schedules   *schedules.Service
	Sessions    *sessions.Service
	Steps       *threads.Steps
}

// Host is what the app socket needs from the rest of the broker: the requests no feature owns yet.
type Host interface {
	UserChat(ctx context.Context, who auth.Identity, project, text, replyTo string, atts ...*pb.ChatAttachment) (string, error)
	ThreadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error)
	ThreadDetail(ctx context.Context, id string) (*pb.ThreadDetail, error)
	AnswerDecision(ctx context.Context, who auth.Identity, ans *pb.DecisionAnswer) error
	CreateSetupCode(ctx context.Context, req *pb.SetupCodeCreate) (*pb.SetupCode, error)
	Machines(ctx context.Context) ([]*pb.Machine, error)
	SetHostScreen(ctx context.Context, who auth.Identity, id string, screen, agents *bool) error
	ScopeMachine(ctx context.Context, who auth.Identity, id, env string, harnesses []string, hostScripts *bool) error
	DecideMachine(ctx context.Context, who auth.Identity, id, decision string) error
	SetMachineRole(ctx context.Context, who auth.Identity, id, role string) error
	RepoList(ctx context.Context) ([]string, error)
	OutputList(ctx context.Context, project string) (*pb.Outputs, error)
	Usages(ctx context.Context) ([]*pb.Usage, error)
	RegisterDevice(ctx context.Context, who auth.Identity, d *pb.DeviceRegister) error
	Settings(ctx context.Context) *pb.Settings
	HostHasLogin(ctx context.Context, h *pb.CoordinatorHost) bool
	CheckHosts(ctx context.Context, hosts []*pb.CoordinatorHost) error
	SaveSettings(ctx context.Context, st *pb.Settings) error
}

func New(q *store.Queries, log *eventlog.Log, publicURL string, parts Parts, host Host) *App {
	return &App{q: q, log: log, publicURL: publicURL, host: host, Parts: parts}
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
	a.conn.OnRequest = a.handle
	ctx := context.WithoutCancel(r.Context())
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = a.conn.Serve(ctx)
	a.closeAll()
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
	keys, drove := a.s.Desktops.ViewerGone(a)
	for _, key := range keys {
		a.s.Desktops.UpdateWatch(context.Background(), key)
	}
	// The app went quiet: what you drove goes back after the grace time unless you come back.
	for _, key := range drove {
		a.s.Desktops.StartHandBack(key)
	}
}

func loginRes(l *pb.Login, err error) (*pb.Response, error) {
	if err != nil {
		return nil, err
	}
	return &pb.Response{Result: &pb.Response_Login{Login: l}}, nil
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
	replay := func() bool {
		head, err := a.s.log.Head(ctx, stream)
		if err != nil {
			return false
		}
		for last < head {
			upto := min(last+replayWindow, head)
			evs, err := a.s.log.Replay(ctx, stream, last, upto)
			if err != nil {
				return false
			}
			for _, ev := range evs {
				if err := a.conn.Push(ctx, &pb.Event{Kind: &pb.Event_StreamEvent{StreamEvent: ev}}); err != nil {
					return false
				}
			}
			last = upto
		}
		return true
	}
	ok := replay()
	close(ready)
	if !ok {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.conn.Closed():
			return
		case <-live.Behind:
			// A live event was dropped while this app was slow: read what is missing from the log.
			if !replay() {
				return
			}
		case ev := <-live.C:
			if ev.Seq <= last {
				continue
			}
			if ev.Seq != last+1 {
				// A gap (dropped while busy): read it from the log.
				if !replay() {
					return
				}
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
