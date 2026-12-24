package agents

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/agents/disk"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/desktops"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/harnesstest"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/link"
	"example.com/app/worker/daemon/logins"
	"example.com/app/worker/daemon/workplace"
)

// TestMain turns the bubblewrap probe off, so a program starts the same way on a computer with it and one without.
func TestMain(m *testing.M) {
	_ = os.Setenv("DAEMON_NO_SANDBOX", "1")
	os.Exit(m.Run())
}

// pc is a computer: what outlives every daemon there.
type pc struct {
	y     *story
	name  string
	dir   string
	now   *daemon  // that runs
	up    bool     // and is connected
	lasts []func() // each ends a keeper, and waits for it
	saved []byte   // its journals as they once were
	old   bool     // it lost those it had, and no stay began since
}

// daemon is one of them, one after another.
type daemon struct {
	c    *pc
	id   string
	s    *Service
	link *link.Link
	conn *wire.Conn
	dead bool // it was killed: nothing of it is heard any more
}

// server takes the connections of all daemons of a test.
type server struct {
	url string
	all sync.Map // daemons by id
}

func newServer(t *testing.T) *server {
	t.Helper()
	v := &server{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, is := strings.CutPrefix(r.URL.Path, "/socket/")
		if from, path, is := strings.Cut(strings.TrimPrefix(r.URL.Path, "/of/"), "/v1/"); is {
			r.URL.Path = "/v1/" + path
			d, _ := v.all.Load(from)
			if run, is := strings.CutPrefix(path, "checkpoints/"); is {
				d.(*daemon).c.y.folder(w, r, d.(*daemon), run)
				return
			}
			if strings.HasPrefix(path, "files/") {
				d.(*daemon).c.y.files(w)
				return
			}
		}
		if !is {
			if hear, is := v.all.Load("http"); is {
				hear.(func(r *http.Request))(r)
			}
			return
		}
		d, _ := v.all.Load(id)
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		ws.SetReadLimit(64 << 20)
		c := wire.New(ws)
		c.OnRequest = d.(*daemon).serve
		_ = c.Serve(r.Context())
	}))
	t.Cleanup(srv.Close)
	v.url = srv.URL
	return v
}

// next has another daemon go on in the place of the one that is there, which ends in order or is killed.
func (c *pc) next(killed bool) {
	c.stop(killed)
	c.boot()
}

func (c *pc) stop(killed bool) {
	if killed {
		c.kill()
		return
	}
	c.now.s.Close()
	c.drop()
}

// boot starts a daemon on the computer.
func (c *pc) boot() {
	y := c.y
	d := &daemon{c: c, id: ids.New("d")}
	y.v.all.Store(d.id, d)
	d.link = link.New(y.v.url+"/of/"+d.id, func() (*tls.Config, error) { return nil, nil })
	log := slog.New(slog.NewTextHandler(logged{y, d}, &slog.HandlerOptions{Level: slog.LevelError}))
	const beat = 2 * time.Millisecond
	co := coordinator.New(coordinator.Config{Home: filepath.Join(c.dir, "coordinator"), Self: "/opt/daemon"}, log, d.link)
	places := workplace.New(workplace.Config{Dir: c.dir, WorkDir: filepath.Join(c.dir, "work"), Self: "/opt/daemon", Beat: beat, Coordinator: co}, log,
		logins.New(c.dir, nil, log, d.link), desktops.New(desktops.Config{}, log, d.link), d.link)
	d.s = New(Config{
		Dir: c.dir, Self: "/opt/daemon", Limits: y.limits, Beat: beat, Reads: func(string) bool { return true }, Keep: c.keep,
	}, log, places, d.link)
	d.s.Open(context.Background())
	y.mu.Lock()
	c.now = d
	y.mu.Unlock()
	c.connect()
}

func (c *pc) connect() {
	y, d := c.y, c.now
	url := "ws" + strings.TrimPrefix(y.v.url, "http") + "/socket/" + d.id
	ws, _, err := websocket.Dial(context.Background(), url, nil) //nolint:bodyclose // the websocket owns the response body
	if err != nil {
		y.t.Fatalf("%v", err)
	}
	ws.SetReadLimit(64 << 20)
	conn := wire.New(ws)
	go func() { _ = conn.Serve(context.Background()) }()
	d.link.Connected(conn)
	y.mu.Lock()
	d.conn, c.up = conn, true
	y.mu.Unlock()
	d.s.Online()
}

// drop ends the connection. What was asked over it may have been done.
func (c *pc) drop() {
	c.y.mu.Lock()
	d := c.now
	c.up = false
	c.y.mu.Unlock()
	d.link.Dropped(d.conn)
	d.conn.Close("dropped")
}

// kill ends the daemon as a power cut does: nothing that it does from now on is on the disk or reaches anybody.
func (c *pc) kill() {
	d := c.now
	c.y.mu.Lock()
	d.dead = true
	c.y.mu.Unlock()
	d.s.opens.Lock()
	if d.s.db != nil {
		d.s.db.Close()
	}
	d.s.opens.Unlock()
	c.drop()
	d.s.Close()
}

// save keeps the journals as they are now, for a disk that is put back. No daemon has them open.
func (c *pc) save() {
	var err error
	if c.saved, err = os.ReadFile(filepath.Join(c.dir, "agents.db")); err != nil {
		c.saved = nil // there are none yet
	}
}

// lose has other journals in the place of those that are here.
func (c *pc) lose(journals []byte) {
	path := filepath.Join(c.dir, "agents.db")
	for _, end := range []string{"-wal", "-shm"} {
		_ = os.Remove(path + end)
	}
	if err := os.WriteFile(path, journals, 0o600); err != nil {
		c.y.t.Fatalf("%v", err)
	}
	c.y.mu.Lock()
	c.old = true
	c.y.mu.Unlock()
}

// keep makes a keeper that is a part of this process.
func (c *pc) keep(_ context.Context, root, owner, stay string) (*keeper.Box, error) {
	y := c.y
	y.mu.Lock()
	keeps := y.keeps
	y.mu.Unlock()
	if keeps != nil {
		if err := keeps(); err != nil {
			return nil, err
		}
	}
	ctx, kill := context.WithCancel(context.Background())
	get := func(string) (harness.Adapter, error) { return harnesstest.Fake{Said: y.hears, Ends: y.ends}, nil }
	b, over, err := keeper.Here(ctx, root, owner, stay, get, slog.New(slog.DiscardHandler))
	if err != nil {
		kill()
		return nil, err
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	c.lasts = append(c.lasts, func() { kill(); <-over })
	return b, nil
}

// stay is the one that is here.
func (c *pc) stay() *stay {
	c.y.t.Helper()
	ids := c.now.s.IDs()
	if len(ids) != 1 {
		c.y.t.Fatalf("%d agents are here", len(ids))
	}
	return c.now.s.find(ids[0])
}

// inside does something in the goroutine of the agent that is here, and waits for it. A life that ends does nothing more,
// so it is for the next one too.
func (c *pc) inside(do func(l *life)) {
	c.y.t.Helper()
	var once sync.Once
	done := make(chan struct{})
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); {
		c.stay().do(func(l *life) error {
			once.Do(func() { do(l); close(done) })
			return nil
		})
		select {
		case <-done:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	c.y.t.Fatalf("the agent does nothing")
}

// unplug has the line to the keeper break, if there is one.
func (c *pc) unplug() {
	for _, id := range c.now.s.IDs() {
		if y := c.now.s.find(id); y != nil {
			y.do(func(l *life) error {
				if l.box != nil {
					l.box.line.Close()
				}
				return nil
			})
		}
	}
}

// breaks does so when there is one, and waits until that ended the life that had it.
func (c *pc) breaks() {
	var last *life
	c.inside(func(l *life) { last = l; l.box.line.Close() })
	<-last.ctx.Done()
}

// kept: a keeper here has written down a word, and nobody has heard it yet.
func (c *pc) kept(word string) (yes bool) {
	all, _ := keeper.Boxes(filepath.Join(c.dir, "boxes"))
	for _, b := range all {
		_ = b.Rest(0, func(r *agent.Record) error { yes = yes || r.Event.GetAgentMessage().GetText() == word; return nil })
	}
	return yes
}

// boxes are those that are there.
func (c *pc) boxes() (names []string) {
	es, _ := os.ReadDir(filepath.Join(c.dir, "boxes"))
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

// left is what is left on the computer: no stay, no box, and what the project side has if the agent was here last.
func (c *pc) left() {
	t := c.y.t
	if left := c.boxes(); len(left) > 0 {
		t.Errorf("left of the boxes on %s: %v", c.name, left)
	}
	db, err := disk.Open(context.Background(), filepath.Join(c.dir, "agents.db"), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("%v", err)
	}
	defer db.Close()
	if stays, err := db.Stays(); err != nil || len(stays) > 0 {
		t.Errorf("stays that are left on %s: %d (%v)", c.name, len(stays), err)
	}
	if !c.last() || c.old {
		return
	}
	here, err := db.Agent(c.y.thread.Id).Lines(0, 0)
	if err != nil || len(here) != len(c.y.lines) {
		t.Errorf("%s has %d lines, and the project has %d (%v)", c.name, len(here), len(c.y.lines), err)
		return
	}
	for k := range here {
		if w, err := here[k].Wire(); err != nil || !proto.Equal(w, c.y.lines[k]) {
			t.Errorf("a line of %s is %s, and the project has %s (%v)", c.name, w, c.y.lines[k], err)
		}
	}
}

// last says that the last stay was here.
func (c *pc) last() bool {
	for _, w := range slices.Backward(c.y.lines) {
		if l := agentLine(w); l.Kind == agent.KindStay {
			return l.Computer == c.name
		}
	}
	return false
}
