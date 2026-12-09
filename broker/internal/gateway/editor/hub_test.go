package editor

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	testApp    = "https://app.example"
	testEditor = "https://editor.example"
)

// fakeLink is a computer's connection: it keeps what was pushed and may answer each event.
type fakeLink struct {
	mu     sync.Mutex
	events []*pb.Event
	err    error
	on     func(ev *pb.Event)
}

func (l *fakeLink) Push(_ context.Context, ev *pb.Event) error {
	l.mu.Lock()
	err, on := l.err, l.on
	if err == nil {
		l.events = append(l.events, ev)
	}
	l.mu.Unlock()
	if err != nil {
		return err
	}
	if on != nil {
		on(ev)
	}
	return nil
}

func (*fakeLink) Close(string) {}

func (l *fakeLink) starts() []*pb.EditorStart {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []*pb.EditorStart
	for _, ev := range l.events {
		if s := ev.GetEditorStart(); s != nil {
			out = append(out, s)
		}
	}
	return out
}

func (l *fakeLink) stops() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for _, ev := range l.events {
		if s := ev.GetEditorStop(); s != nil {
			out = append(out, s.Session)
		}
	}
	return out
}

func newHub(t *testing.T, cfg Config) *Hub {
	t.Helper()
	if cfg.URL == "" {
		cfg.URL = testEditor
	}
	if cfg.AppURL == "" {
		cfg.AppURL = testApp
	}
	h, err := New(cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return h
}

// reporting is a computer that says its editor is up as soon as it is asked to start one.
func reporting(h *Hub, machine string, report *pb.EditorReport) *fakeLink {
	l := &fakeLink{}
	l.on = func(ev *pb.Event) {
		if s := ev.GetEditorStart(); s != nil {
			r := &pb.EditorReport{Session: s.Session, Folder: report.GetFolder(), Error: report.GetError(), StripBase: report.GetStripBase()}
			h.Report(machine, r)
		}
	}
	return l
}

func wantCode(t *testing.T, err error, code string) *wire.Error {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
	return we
}

func TestNewRefusesAnEditorOriginThatCouldGetTheAppsCookie(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, url, app string
		ok             bool
	}{
		{"another host", "https://editor.example", "https://app.example", true},
		{"no editor at all", "", "https://app.example", true},
		{"the app's own host", "https://app.example", "https://app.example", false},
		{"the app's host on another port", "https://app.example:8443", "https://app.example", false},
		{"the app's host in another case", "https://APP.example", "https://app.example", false},
		{"not http", "ftp://editor.example", "https://app.example", false},
		{"no host", "https://", "https://app.example", false},
		{"not a URL", "://x", "https://app.example", false},
		{"an app URL that does not parse", "https://editor.example", "://x", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := New(Config{URL: c.url, AppURL: c.app}, slog.New(slog.DiscardHandler))
			if (err == nil) != c.ok {
				t.Fatalf("New(%q, %q) error = %v, want ok %v", c.url, c.app, err, c.ok)
			}
		})
	}
}

func TestOriginIsTheEditorURLWithoutATrailingSlash(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{URL: "https://Editor.example:9443/"})
	if !h.On() || h.Origin() != "https://Editor.example:9443" {
		t.Fatalf("On = %v, Origin = %q", h.On(), h.Origin())
	}
	off, err := New(Config{AppURL: testApp}, slog.New(slog.DiscardHandler))
	if err != nil || off.On() || off.Origin() != "" {
		t.Fatalf("a hub with no URL: On = %v, Origin = %q, err = %v", off.On(), off.Origin(), err)
	}
}

func TestIsMatchesOnlyRequestsToTheEditorsHost(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{URL: "https://editor.example:9443"})
	off, _ := New(Config{AppURL: testApp}, slog.New(slog.DiscardHandler))
	cases := []struct {
		host string
		want bool
	}{
		{"editor.example:9443", true},
		{"EDITOR.Example:9443", true},
		{"editor.example", false},
		{"app.example", false},
		{"", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		r.Host = c.host
		if got := h.Is(r); got != c.want {
			t.Errorf("Is(host %q) = %v, want %v", c.host, got, c.want)
		}
		if off.Is(r) {
			t.Errorf("a hub with no editor origin took host %q", c.host)
		}
	}
}

func TestFromEditorMatchesOnlyTheEditorsOrigin(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	off, _ := New(Config{AppURL: testApp}, slog.New(slog.DiscardHandler))
	cases := []struct {
		origin string
		want   bool
	}{
		{testEditor, true},
		{testEditor + "/", true},
		{"HTTPS://EDITOR.EXAMPLE", true},
		{testApp, false},
		{"http://editor.example", false},
		{"", false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/v1/x", http.NoBody)
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if got := h.FromEditor(r); got != c.want {
			t.Errorf("FromEditor(origin %q) = %v, want %v", c.origin, got, c.want)
		}
		if off.FromEditor(r) {
			t.Errorf("a hub with no editor origin matched origin %q", c.origin)
		}
	}
}

func TestOpenRefusals(t *testing.T) {
	t.Parallel()
	on := newHub(t, Config{})
	off, _ := New(Config{AppURL: testApp}, slog.New(slog.DiscardHandler))
	link := &fakeLink{}
	down := &fakeLink{err: errors.New("gone")}
	cases := []struct {
		name string
		hub  *Hub
		t    Target
		code string
		says string
	}{
		{"the broker has no editor origin", off, Target{ID: "m1", Offers: true, Link: link}, "unavailable", "editor-url"},
		{"the computer offers none", on, Target{ID: "m1", Link: link}, "unavailable", "-editor"},
		{"a production computer", on, Target{ID: "m1", Env: "prod", Offers: true, Link: link}, "forbidden", "production"},
		{"the computer is off", on, Target{ID: "m1", Offers: true}, "unavailable", "offline"},
		{"the computer's connection fails", on, Target{ID: "m1", Offers: true, Link: down}, "unavailable", "offline"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := c.hub.Open(t.Context(), "u1", c.t, &pb.EditorOpen{Project: "p1"})
			if we := wantCode(t, err, c.code); !strings.Contains(we.Message, c.says) {
				t.Fatalf("message %q does not say %q", we.Message, c.says)
			}
		})
	}
	if n := len(link.starts()); n != 0 {
		t.Fatalf("a refused open still asked the computer %d times", n)
	}
	if n := len(on.all()); n != 0 {
		t.Fatalf("%d sessions left after refusals", n)
	}
}

func TestOpenAsksTheComputerAndAnswersWithItsAddress(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{IdleAfter: 7 * time.Minute})
	link := reporting(h, "m1", &pb.EditorReport{Folder: "/home/me/my repo"})
	got, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1", Thread: "t1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	starts := link.starts()
	if len(starts) != 1 {
		t.Fatalf("the computer was asked %d times, want 1", len(starts))
	}
	st := starts[0]
	if st.Session != got.Id || st.Project != "p1" || st.Thread != "t1" || !strings.HasPrefix(st.BasePath, "/e/") || len(st.BasePath) < 40 {
		t.Fatalf("start = %v for session %q", st, got.Id)
	}
	if want := testEditor + st.BasePath + "/?folder=%2Fhome%2Fme%2Fmy+repo"; got.Url != want {
		t.Fatalf("url = %q, want %q", got.Url, want)
	}
	if got.Machine != "m1" || got.Folder != "/home/me/my repo" || got.IdleMs != (7*time.Minute).Milliseconds() {
		t.Fatalf("session = %v", got)
	}
}

func TestOpenHandsBackTheSameEditorForTheSameFolder(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{Folder: "/w"})
	target := Target{ID: "m1", Offers: true, Link: link}
	first, err := h.Open(t.Context(), "u1", target, &pb.EditorOpen{Project: "p1", Thread: "t1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	again, err := h.Open(t.Context(), "u1", target, &pb.EditorOpen{Project: "p1", Thread: "t1"})
	if err != nil || again.Id != first.Id || again.Url != first.Url {
		t.Fatalf("second open = %v, %v; want session %q again", again, err, first.Id)
	}
	others := []struct {
		name   string
		user   string
		target Target
		req    *pb.EditorOpen
	}{
		{"another person", "u2", target, &pb.EditorOpen{Project: "p1", Thread: "t1"}},
		{"another thread", "u1", target, &pb.EditorOpen{Project: "p1", Thread: "t2"}},
		{"another project", "u1", target, &pb.EditorOpen{Project: "p2", Thread: "t1"}},
		{"another computer", "u1", Target{ID: "m2", Offers: true, Link: reporting(h, "m2", &pb.EditorReport{})}, &pb.EditorOpen{Project: "p1", Thread: "t1"}},
		{"a new connection of the computer", "u1", Target{ID: "m1", Offers: true, Link: reporting(h, "m1", &pb.EditorReport{})}, &pb.EditorOpen{Project: "p1", Thread: "t1"}},
	}
	seen := map[string]bool{first.Id: true}
	for _, o := range others {
		got, err := h.Open(t.Context(), o.user, o.target, o.req)
		if err != nil {
			t.Fatalf("%s: %v", o.name, err)
		}
		if seen[got.Id] || got.Url == first.Url {
			t.Fatalf("%s got an editor that was someone else's: %v", o.name, got)
		}
		seen[got.Id] = true
	}
}

func TestOpenFailsWithTheComputersReason(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{Error: "code is not installed"})
	_, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if we := wantCode(t, err, "unavailable"); !strings.Contains(we.Message, "code is not installed") {
		t.Fatalf("message = %q", we.Message)
	}
	if n := len(h.all()); n != 0 {
		t.Fatalf("%d sessions kept after a failed start", n)
	}
	if stops := link.stops(); len(stops) != 0 {
		t.Fatalf("the computer was told to stop an editor it never started: %v", stops)
	}
}

func TestOpenGivesUpWhenTheComputerNeverReports(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{StartWait: 20 * time.Millisecond})
	link := &fakeLink{}
	_, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if we := wantCode(t, err, "unavailable"); !strings.Contains(we.Message, "in time") {
		t.Fatalf("message = %q", we.Message)
	}
	starts, stops := link.starts(), link.stops()
	if len(starts) != 1 || len(stops) != 1 || stops[0] != starts[0].Session {
		t.Fatalf("starts = %v, stops = %v: the late editor must be told to stop", starts, stops)
	}
	if n := len(h.all()); n != 0 {
		t.Fatalf("%d sessions kept after the wait ran out", n)
	}
}

func TestOpenStopsWaitingWhenTheCallerLeaves(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	ctx, cancel := context.WithCancel(t.Context())
	link := &fakeLink{on: func(*pb.Event) { cancel() }}
	_, err := h.Open(ctx, "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestReportIsHeardOnlyFromTheSessionsComputerAndOnlyOnce(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := &fakeLink{}
	link.on = func(ev *pb.Event) {
		s := ev.GetEditorStart()
		if s == nil {
			return
		}
		h.Report("m2", &pb.EditorReport{Session: s.Session, Folder: "/from-another-computer"})
		h.Report("m1", &pb.EditorReport{Session: "ed_unknown", Folder: "/no-such-session"})
		h.Report("m1", &pb.EditorReport{Session: s.Session, Folder: "/first"})
		h.Report("m1", &pb.EditorReport{Session: s.Session, Folder: "/second", Error: "late"})
	}
	got, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil || got.Folder != "/first" {
		t.Fatalf("session = %v, %v; want the folder of the first report from m1", got, err)
	}
}

func TestCloseEndsOnlyThePersonsOwnEditor(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{})
	s, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if h.Close("u2", s.Id) {
		t.Fatal("another person closed the editor")
	}
	if h.Close("u1", "ed_unknown") {
		t.Fatal("closing an editor that is not there said there was one")
	}
	if len(link.stops()) != 0 {
		t.Fatalf("a refused close stopped the editor: %v", link.stops())
	}
	if !h.Close("u1", s.Id) {
		t.Fatal("the person could not close their own editor")
	}
	if stops := link.stops(); len(stops) != 1 || stops[0] != s.Id {
		t.Fatalf("stops = %v, want [%s]", stops, s.Id)
	}
	if h.Close("u1", s.Id) {
		t.Fatal("a closed editor was closed again")
	}
	if len(link.stops()) != 1 {
		t.Fatalf("the computer was told twice: %v", link.stops())
	}
}

func TestGoneEndsTheEditorsOfThatComputerOrPersonOnly(t *testing.T) {
	t.Parallel()
	open := func(h *Hub, user, machine string, link *fakeLink) string {
		s, err := h.Open(t.Context(), user, Target{ID: machine, Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		return s.Id
	}
	t.Run("a computer went off", func(t *testing.T) {
		t.Parallel()
		h := newHub(t, Config{})
		l1, l2 := reporting(h, "m1", nil), reporting(h, "m2", nil)
		gone, kept := open(h, "u1", "m1", l1), open(h, "u1", "m2", l2)
		h.MachineGone("m1")
		if stops := l1.stops(); len(stops) != 1 || stops[0] != gone {
			t.Fatalf("m1 stops = %v", stops)
		}
		if len(l2.stops()) != 0 || h.Close("u1", gone) || !h.Close("u1", kept) {
			t.Fatal("the other computer's editor did not outlive m1")
		}
	})
	t.Run("a person signed out", func(t *testing.T) {
		t.Parallel()
		h := newHub(t, Config{})
		link := reporting(h, "m1", nil)
		gone, kept := open(h, "u1", "m1", link), open(h, "u2", "m1", link)
		h.UserGone("u1")
		if stops := link.stops(); len(stops) != 1 || stops[0] != gone {
			t.Fatalf("stops = %v, want [%s]", stops, gone)
		}
		if h.Close("u1", gone) || !h.Close("u2", kept) {
			t.Fatal("the other person's editor did not outlive the sign-out")
		}
	})
}

func TestSweepEndsOnlyEditorsLeftIdle(t *testing.T) {
	t.Parallel()
	fresh := newHub(t, Config{IdleAfter: time.Hour})
	link := reporting(fresh, "m1", nil)
	s, err := fresh.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	fresh.Sweep()
	if len(link.stops()) != 0 || !fresh.Close("u1", s.Id) {
		t.Fatal("an editor used a moment ago was swept")
	}

	idle := newHub(t, Config{IdleAfter: time.Nanosecond})
	link = reporting(idle, "m1", nil)
	s, err = idle.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for _, x := range idle.all() {
		x.used.Store(time.Now().Add(-time.Minute).UnixNano())
	}
	idle.Sweep()
	if stops := link.stops(); len(stops) != 1 || stops[0] != s.Id {
		t.Fatalf("stops = %v, want the idle editor %s", stops, s.Id)
	}
	if idle.Close("u1", s.Id) {
		t.Fatal("the swept editor was still there")
	}
}
