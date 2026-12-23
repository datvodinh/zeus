package editor

import (
	"context"
	"errors"
	"log/slog"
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
func reporting(h *Hub, report *pb.EditorReport) *fakeLink {
	l := &fakeLink{}
	l.on = func(ev *pb.Event) {
		if s := ev.GetEditorStart(); s != nil {
			r := &pb.EditorReport{Session: s.Session, Folder: report.GetFolder(), Error: report.GetError(), StripBase: report.GetStripBase(), Workspace: report.GetWorkspace()}
			h.Report("m1", r)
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
		{"the computer offers none", on, Target{ID: "m1", Link: link}, "unavailable", "none is turned on"},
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

func TestSweepEndsOnlyEditorsLeftIdle(t *testing.T) {
	t.Parallel()
	fresh := newHub(t, Config{IdleAfter: time.Hour})
	link := reporting(fresh, nil)
	s, err := fresh.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link}, &pb.EditorOpen{Project: "p1"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	fresh.Sweep()
	if len(link.stops()) != 0 || !fresh.Close("u1", s.Id) {
		t.Fatal("an editor used a moment ago was swept")
	}

	idle := newHub(t, Config{IdleAfter: time.Nanosecond})
	link = reporting(idle, nil)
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
