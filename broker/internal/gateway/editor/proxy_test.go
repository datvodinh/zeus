package editor

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/shared/gen/protocolv1"
)

// computer is a daemon with an editor: it reports the editor up, and opens a connection back to the broker for
// every one it is asked for, joined to the editor's own server.
type computer struct {
	t       *testing.T
	hub     *Hub
	id      string
	link    *fakeLink
	report  *pb.EditorReport
	editor  *httptest.Server
	conns   *httptest.Server
	dials   atomic.Int32
	answers atomic.Bool
	// as is the computer the broker's listener takes each connection for (its certificate); refused keeps the
	// statuses of the connections that were not taken.
	as      func(conn string) string
	mu      sync.Mutex
	refused []int
	pipes   sync.WaitGroup
}

func newComputer(t *testing.T, hub *Hub, report *pb.EditorReport, editor http.Handler) *computer {
	t.Helper()
	const id = "m1"
	c := &computer{t: t, hub: hub, id: id, report: report, link: &fakeLink{}}
	c.answers.Store(true)
	c.as = func(string) string { return id }
	c.editor = httptest.NewServer(editor)
	c.conns = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.ServeConn(w, r, c.as(r.URL.Query().Get("conn")))
	}))
	c.link.on = func(ev *pb.Event) {
		switch k := ev.Kind.(type) {
		case *pb.Event_EditorStart:
			hub.Report(id, &pb.EditorReport{Session: k.EditorStart.Session, Folder: report.GetFolder(), StripBase: report.GetStripBase()})
		case *pb.Event_EditorDial:
			c.dials.Add(1)
			if c.answers.Load() {
				c.pipes.Go(func() { c.connect(k.EditorDial.Conn) })
			}
		}
	}
	t.Cleanup(func() {
		c.conns.CloseClientConnections()
		c.conns.Close()
		c.editor.Close()
		c.pipes.Wait()
	})
	return c
}

// connect opens one connection to the broker and joins it to the editor until either side closes.
func (c *computer) connect(conn string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ws, res, err := websocket.Dial(ctx, c.conns.URL+"/v1/editor/conn?conn="+conn, nil)
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err != nil {
		c.mu.Lock()
		if res != nil {
			c.refused = append(c.refused, res.StatusCode)
		}
		c.mu.Unlock()
		return
	}
	ws.SetReadLimit(-1)
	near := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	far, err := (&net.Dialer{}).DialContext(ctx, "tcp", c.editor.Listener.Addr().String())
	if err != nil {
		_ = near.Close()
		return
	}
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(far, near); done <- struct{}{} }()
	go func() { _, _ = io.Copy(near, far); done <- struct{}{} }()
	<-done
	_ = near.Close()
	_ = far.Close()
	<-done
}

func (c *computer) open() *pb.EditorSession {
	c.t.Helper()
	s, err := c.hub.Open(c.t.Context(), "u1", Target{ID: c.id, Offers: true, Link: c.link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		c.t.Fatalf("Open: %v", err)
	}
	return s
}

// get asks the editor's origin for a path and returns the answer with its body.
func get(t *testing.T, h *Hub, path string) (res *http.Response, body string) {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, path, http.NoBody)
	r.Host = "editor.example"
	h.ServeHTTP(rec, r)
	res = rec.Result()
	b, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, string(b)
}

func basePath(t *testing.T, s *pb.EditorSession) string {
	t.Helper()
	rest, ok := strings.CutPrefix(s.Url, testEditor)
	if !ok {
		t.Fatalf("url %q is not on the editor's origin", s.Url)
	}
	base, _, _ := strings.Cut(rest, "/?")
	return base
}

func wantBrokerHeaders(t *testing.T, hd http.Header) {
	t.Helper()
	if got := hd.Values("Content-Security-Policy"); len(got) == 0 || got[len(got)-1] != "frame-ancestors "+testApp {
		t.Errorf("Content-Security-Policy = %q, want the app as the only frame ancestor", got)
	}
	for _, p := range hd.Values("Content-Security-Policy")[:max(len(hd.Values("Content-Security-Policy"))-1, 0)] {
		if strings.Contains(strings.ToLower(p), "frame-ancestors") {
			t.Errorf("the editor's own frame rule stayed: %q", p)
		}
	}
	if hd.Get("X-Frame-Options") != "" {
		t.Errorf("X-Frame-Options = %q, want none", hd.Get("X-Frame-Options"))
	}
	for k, want := range map[string]string{"Referrer-Policy": "no-referrer", "X-Robots-Tag": "noindex", "X-Content-Type-Options": "nosniff"} {
		if got := hd.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func echo() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Add("Content-Security-Policy", "default-src 'self'; frame-ancestors 'self'")
		w.Header().Set("X-Seen-Host", r.Host)
		_, _ = io.WriteString(w, r.URL.RequestURI())
	})
}

func TestServeHTTPRefusesWhatIsNoEditor(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	c := newComputer(t, h, nil, echo())
	base := basePath(t, c.open())
	for _, path := range []string{"/", "/e/", "/e/unknown-token/", "/v1/health", "/x" + base + "/", base + "x/", "/e"} {
		res, body := get(t, h, path)
		if res.StatusCode != http.StatusNotFound || !strings.Contains(body, "no such editor") {
			t.Errorf("GET %s = %d %q, want 404", path, res.StatusCode, body)
		}
		wantBrokerHeaders(t, res.Header)
	}
	if n := c.dials.Load(); n != 0 {
		t.Fatalf("a refused request asked the computer for %d connections", n)
	}
}

func TestServeHTTPSaysTheEditorIsStartingUntilItsComputerReports(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	started := make(chan *pb.EditorStart, 1)
	link := &fakeLink{on: func(ev *pb.Event) {
		if s := ev.GetEditorStart(); s != nil {
			started <- s
		}
	}}
	done := make(chan error, 1)
	go func() {
		_, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
		done <- err
	}()
	st := <-started
	res, body := get(t, h, st.BasePath+"/")
	if res.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body, "starting") {
		t.Fatalf("GET before the report = %d %q, want 503", res.StatusCode, body)
	}
	wantBrokerHeaders(t, res.Header)
	h.Report("m1", &pb.EditorReport{Session: st.Session})
	if err := <-done; err != nil {
		t.Fatalf("Open: %v", err)
	}
}

func TestRequestsReachTheEditorOverConnectionsItsComputerOpens(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	c := newComputer(t, h, &pb.EditorReport{Folder: "/w"}, echo())
	base := basePath(t, c.open())
	res, body := get(t, h, base+"/static/app.js?v=1")
	if res.StatusCode != http.StatusOK || body != base+"/static/app.js?v=1" {
		t.Fatalf("answer = %d %q, want the editor's own for the whole path", res.StatusCode, body)
	}
	if got := res.Header.Get("X-Seen-Host"); got != "editor.example" {
		t.Fatalf("the editor saw host %q, want the one the browser asked", got)
	}
	wantBrokerHeaders(t, res.Header)
	if got := res.Header.Values("Content-Security-Policy"); len(got) != 2 || got[0] != "default-src 'self'" {
		t.Fatalf("Content-Security-Policy = %q, want the editor's other directives kept", got)
	}
	if n := c.dials.Load(); n < 1 {
		t.Fatal("the computer was never asked for a connection")
	}
}

func TestBasePathIsStrippedWhenTheComputerAsksForIt(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	c := newComputer(t, h, &pb.EditorReport{StripBase: true}, echo())
	base := basePath(t, c.open())
	for path, want := range map[string]string{base + "/a/b?x=1": "/a/b?x=1", base + "/": "/", base: "/"} {
		res, body := get(t, h, path)
		if res.StatusCode != http.StatusOK || body != want {
			t.Errorf("GET %s reached the editor as %q (%d), want %q", path, body, res.StatusCode, want)
		}
	}
}

func TestAComputerThatDoesNotConnectIsABadGateway(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{DialWait: 30 * time.Millisecond})
	c := newComputer(t, h, nil, echo())
	c.answers.Store(false)
	base := basePath(t, c.open())
	res, body := get(t, h, base+"/")
	if res.StatusCode != http.StatusBadGateway || !strings.Contains(body, "did not answer") {
		t.Fatalf("answer = %d %q, want 502", res.StatusCode, body)
	}
	if c.dials.Load() == 0 {
		t.Fatal("the computer was never asked")
	}
}

func TestAClosedEditorsAddressIsGone(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	c := newComputer(t, h, nil, echo())
	s := c.open()
	base := basePath(t, s)
	if res, _ := get(t, h, base+"/"); res.StatusCode != http.StatusOK {
		t.Fatalf("before close: %d", res.StatusCode)
	}
	if !h.Close("u1", s.Id) {
		t.Fatal("Close found no editor")
	}
	if res, _ := get(t, h, base+"/"); res.StatusCode != http.StatusNotFound {
		t.Fatalf("after close: %d, want 404", res.StatusCode)
	}
}

func TestServeConnTakesAConnectionOnlyFromTheComputerItWasAskedOfAndOnce(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	c := newComputer(t, h, nil, echo())
	var first sync.Once
	var stolen, replayed int
	c.as = func(conn string) string {
		wrong := false
		first.Do(func() { wrong = true })
		if !wrong {
			return "m1"
		}
		// Another computer offers the connection first, then the right one, then the right one again.
		stolen = connStatus(t, h, conn, "m2")
		return "m1"
	}
	base := basePath(t, c.open())
	res, _ := get(t, h, base+"/")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("answer = %d, want the editor's", res.StatusCode)
	}
	if stolen != http.StatusNotFound {
		t.Fatalf("another computer's connection = %d, want 404", stolen)
	}
	c.link.mu.Lock()
	var conn string
	for _, ev := range c.link.events {
		if d := ev.GetEditorDial(); d != nil {
			conn = d.Conn
		}
	}
	c.link.mu.Unlock()
	if replayed = connStatus(t, h, conn, "m1"); replayed != http.StatusNotFound {
		t.Fatalf("a connection offered a second time = %d, want 404", replayed)
	}
	for _, q := range []string{"", "ec_unknown"} {
		if got := connStatus(t, h, q, "m1"); got != http.StatusNotFound {
			t.Fatalf("conn %q = %d, want 404", q, got)
		}
	}
}

// connStatus is how the broker answers a plain request for a connection id from a computer.
func connStatus(t *testing.T, h *Hub, conn, machine string) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeConn(rec, httptest.NewRequest(http.MethodGet, "/v1/editor/conn?conn="+conn, http.NoBody), machine)
	return rec.Code
}

func TestServeConnRefusesARequestThatIsNoSocket(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{DialWait: 50 * time.Millisecond})
	asked := make(chan int, 1)
	link := &fakeLink{}
	link.on = func(ev *pb.Event) {
		switch k := ev.Kind.(type) {
		case *pb.Event_EditorStart:
			h.Report("m1", &pb.EditorReport{Session: k.EditorStart.Session})
		case *pb.Event_EditorDial:
			asked <- connStatus(t, h, k.EditorDial.Conn, "m1")
		}
	}
	s, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	res, _ := get(t, h, basePath(t, s)+"/")
	if got := <-asked; got < 400 || got >= 500 {
		t.Fatalf("a plain GET for a waiting connection = %d, want a refusal", got)
	}
	if res.StatusCode != http.StatusBadGateway {
		t.Fatalf("the request = %d, want 502 once no connection came", res.StatusCode)
	}
}
