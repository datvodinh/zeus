// Package editor shows the editor (VS Code's server) a computer's daemon runs, over connections the daemon opens
// back to the broker. It runs that computer's code in the browser, so it has an origin of its own where the app's
// cookie is never sent and whose requests the app refuses (docs/product/infrastructure/security.md, The editor).
package editor

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

type Config struct {
	// URL is the editor's own origin, e.g. https://editor.example.com: another host name than the app's that reaches
	// the same listener. Empty: the broker shows no editor.
	URL string
	// AppURL is the app's origin, the only page that may frame an editor.
	AppURL string
	// StartWait is how long a computer has to start its editor, IdleAfter how long an editor nobody uses lives, and
	// DialWait how long a computer has to open a connection. 0 takes 2 minutes, 30 minutes and 20 seconds.
	StartWait, IdleAfter, DialWait time.Duration
}

// Hub is every editor open through this broker, across its workspaces: the address of one names no workspace.
type Hub struct {
	cfg  Config
	host string
	log  *slog.Logger

	mu       sync.Mutex
	sessions map[string]*session // by id
	tokens   map[string]*session // by the secret in its address
	conns    map[string]*waiting // connections asked of a computer, by conn id
}

type session struct {
	id, token     string
	user, machine string
	project       string
	thread        string
	trees         []*pb.EditorTree
	link          computers.Link
	proxy         *httputil.ReverseProxy
	transport     *http.Transport
	// up is closed when the computer reported; err and strip are what it said.
	up     chan struct{}
	err    string
	strip  bool
	folder string
	// workspace: the computer opened the trees as a workspace, and folder is its file.
	workspace bool
	// active counts requests in flight; used is when the last one ended.
	active atomic.Int32
	used   atomic.Int64
}

type waiting struct {
	machine string
	got     chan net.Conn
}

// New checks the editor's origin: it must be another host than the app's, or the app's cookie would reach it.
func New(cfg Config, log *slog.Logger) (*Hub, error) {
	h := &Hub{cfg: cfg, log: log, sessions: map[string]*session{}, tokens: map[string]*session{}, conns: map[string]*waiting{}}
	if h.cfg.StartWait == 0 {
		h.cfg.StartWait = 2 * time.Minute
	}
	if h.cfg.IdleAfter == 0 {
		h.cfg.IdleAfter = 30 * time.Minute
	}
	if h.cfg.DialWait == 0 {
		h.cfg.DialWait = 20 * time.Second
	}
	if cfg.URL == "" {
		return h, nil
	}
	eu, err := url.Parse(cfg.URL)
	if err != nil || eu.Host == "" || (eu.Scheme != "http" && eu.Scheme != "https") {
		return nil, errors.New("editor-url is not an http(s) origin")
	}
	au, err := url.Parse(cfg.AppURL)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(eu.Hostname(), au.Hostname()) {
		return nil, errors.New("editor-url must be another host name than public-url: a browser sends the app's cookie to every port of the app's host")
	}
	h.cfg.URL = strings.TrimRight(cfg.URL, "/")
	h.host = strings.ToLower(eu.Host)
	return h, nil
}

// On: the broker has an origin for editors.
func (h *Hub) On() bool { return h.host != "" }

// Origin is the editor's origin, "" when there is none.
func (h *Hub) Origin() string { return h.cfg.URL }

// Is: the request came to the editor's origin.
func (h *Hub) Is(r *http.Request) bool { return h.On() && strings.EqualFold(r.Host, h.host) }

// FromEditor: the request was made by a page of the editor's origin. The app takes none of those.
func (h *Hub) FromEditor(r *http.Request) bool {
	return h.On() && strings.EqualFold(strings.TrimRight(r.Header.Get("Origin"), "/"), h.cfg.URL)
}

// Target is the computer an editor is asked of, as the caller found it.
type Target struct {
	ID string
	// Offers: the computer's daemon was started with an editor.
	Offers bool
	// Link is the computer's connection; nil while it is off.
	Link computers.Link
	// Trees are the threads' work folders to open (Pick); none opens the computer's folder.
	Trees []*pb.EditorTree
}

// sameTrees: two editors open the same threads.
func sameTrees(a, b []*pb.EditorTree) bool {
	return slices.EqualFunc(a, b, func(x, y *pb.EditorTree) bool { return x.Thread == y.Thread })
}

// Open starts an editor on a computer for a person, or hands back the one they already have for the same folder.
func (h *Hub) Open(ctx context.Context, user string, t Target, req *pb.EditorOpen) (*pb.EditorSession, error) {
	switch {
	case !h.On():
		return nil, wire.Errf("unavailable", "this broker has no address for editors (editor-url)")
	case !t.Offers:
		return nil, wire.Errf("unavailable", "that computer offers no editor: start its daemon with -editor")
	case t.Link == nil:
		return nil, wire.Errf("unavailable", "that computer is offline")
	}
	h.mu.Lock()
	for _, s := range h.sessions {
		if s.user == user && s.machine == t.ID && s.project == req.Project && s.thread == req.Thread && sameTrees(s.trees, t.Trees) && s.link == t.Link {
			h.mu.Unlock()
			return h.wait(ctx, s)
		}
	}
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	s := &session{
		id: ids.New("ed"), token: base64.RawURLEncoding.EncodeToString(raw), user: user, machine: t.ID, project: req.Project, thread: req.Thread,
		trees: t.Trees, link: t.Link, up: make(chan struct{}),
	}
	s.used.Store(time.Now().UnixNano())
	h.proxyFor(s)
	h.sessions[s.id], h.tokens[s.token] = s, s
	h.mu.Unlock()
	start := &pb.EditorStart{Session: s.id, BasePath: "/e/" + s.token, Project: req.Project, Thread: req.Thread, Trees: t.Trees}
	if err := t.Link.Push(ctx, &pb.Event{Kind: &pb.Event_EditorStart{EditorStart: start}}); err != nil {
		h.end(s, false)
		return nil, wire.Errf("unavailable", "that computer is offline")
	}
	return h.wait(ctx, s)
}

// wait is the session once its computer said the editor is up.
func (h *Hub) wait(ctx context.Context, s *session) (*pb.EditorSession, error) {
	select {
	case <-s.up:
	case <-time.After(h.cfg.StartWait):
		h.end(s, true)
		return nil, wire.Errf("unavailable", "the editor did not start in time")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if s.err != "" {
		return nil, wire.Errf("unavailable", "the editor did not start: %s", s.err)
	}
	// VS Code for the Web picks its startup page before it reads any server setting: the payload is how the
	// address tells it to open no Welcome page.
	open := "/?payload=" + url.QueryEscape(`[["skipWelcome","true"]]`) + "&folder="
	if s.workspace {
		open = "/?payload=" + url.QueryEscape(`[["skipWelcome","true"]]`) + "&workspace="
	}
	return &pb.EditorSession{
		Id: s.id, Url: h.cfg.URL + "/e/" + s.token + open + url.QueryEscape(s.folder), Machine: s.machine, Folder: s.folder,
		IdleMs: h.cfg.IdleAfter.Milliseconds(), Workspace: s.workspace,
	}, nil
}

// Report is a computer saying its editor is up, or why not. Only the session's own computer is heard.
func (h *Hub) Report(machine string, r *pb.EditorReport) {
	h.mu.Lock()
	s := h.sessions[r.Session]
	if s == nil || s.machine != machine {
		h.mu.Unlock()
		return
	}
	select {
	case <-s.up:
		h.mu.Unlock()
		return
	default:
	}
	s.err, s.strip, s.folder, s.workspace = r.Error, r.StripBase, r.Folder, r.Workspace && len(s.trees) > 0
	close(s.up)
	h.mu.Unlock()
	if r.Error != "" {
		h.end(s, false)
	}
}

// Opened is who opened a computer's editor session and the threads whose trees it shows; ok is false when that
// computer runs no such session.
func (h *Hub) Opened(machine, id string) (user string, threads []string, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[id]
	if s == nil || s.machine != machine {
		return "", nil, false
	}
	for _, t := range s.trees {
		threads = append(threads, t.Thread)
	}
	return s.user, threads, true
}

// Close ends an editor its own person opened. It reports whether there was one.
func (h *Hub) Close(user, id string) bool {
	h.mu.Lock()
	s := h.sessions[id]
	h.mu.Unlock()
	if s == nil || s.user != user {
		return false
	}
	h.end(s, true)
	return true
}

// MachineGone ends the editors of a computer that went off or was removed.
func (h *Hub) MachineGone(machine string) {
	for _, s := range h.all() {
		if s.machine == machine {
			h.end(s, true)
		}
	}
}

// UserGone ends a person's editors: they signed out.
func (h *Hub) UserGone(user string) {
	for _, s := range h.all() {
		if s.user == user {
			h.end(s, true)
		}
	}
}

// Sweep ends the editors nobody used for IdleAfter. An open page keeps its editor: it holds a socket to it.
func (h *Hub) Sweep() {
	for _, s := range h.all() {
		if s.active.Load() == 0 && time.Since(time.Unix(0, s.used.Load())) > h.cfg.IdleAfter {
			h.end(s, true)
		}
	}
}

func (h *Hub) all() []*session {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]*session, 0, len(h.sessions))
	for _, s := range h.sessions {
		out = append(out, s)
	}
	return out
}

// end forgets a session and, with tell, has its computer stop the editor.
func (h *Hub) end(s *session, tell bool) {
	h.mu.Lock()
	_, was := h.sessions[s.id]
	delete(h.sessions, s.id)
	delete(h.tokens, s.token)
	h.mu.Unlock()
	if !was {
		return
	}
	s.transport.CloseIdleConnections()
	if tell {
		_ = s.link.Push(context.Background(), &pb.Event{Kind: &pb.Event_EditorStop{EditorStop: &pb.EditorStop{Session: s.id}}})
	}
	h.log.Info("editor closed", "session", s.id, "machine", s.machine)
}
