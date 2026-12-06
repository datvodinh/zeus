package editor

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/ids"
)

// proxyFor gives a session its way to the editor: every connection is one the session's computer opens back to the
// broker when asked (dial), so nothing on the computer listens for the network.
func (h *Hub) proxyFor(s *session) {
	s.transport = &http.Transport{
		DialContext:        func(ctx context.Context, _, _ string) (net.Conn, error) { return h.dial(ctx, s) },
		MaxIdleConns:       8,
		IdleConnTimeout:    time.Minute,
		DisableCompression: true,
	}
	s.proxy = &httputil.ReverseProxy{
		Transport: s.transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme, pr.Out.URL.Host = "http", "editor"
			// The editor checks a socket's origin against the host it was asked on.
			pr.Out.Host = pr.In.Host
			if s.strip {
				p := strings.TrimPrefix(pr.In.URL.Path, "/e/"+s.token)
				if p == "" {
					p = "/"
				}
				pr.Out.URL.Path, pr.Out.URL.RawPath = p, ""
			}
		},
		ModifyResponse: func(res *http.Response) error {
			h.headers(res.Header)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "the editor's computer did not answer", http.StatusBadGateway)
		},
	}
}

// headers are the broker's own on every answer from the editor's origin: only the app may frame it, its address
// (which is the key to it) goes to no other site, and no search engine keeps it.
func (h *Hub) headers(hd http.Header) {
	hd.Del("X-Frame-Options")
	hd["Content-Security-Policy"] = framedBy(hd.Values("Content-Security-Policy"), strings.TrimRight(h.cfg.AppURL, "/"))
	hd.Set("Referrer-Policy", "no-referrer")
	hd.Set("X-Robots-Tag", "noindex")
	hd.Set("X-Content-Type-Options", "nosniff")
}

// ServeHTTP serves the editor's origin: /e/<token>/... is the editor that token names, and nothing else is there.
// The token is the whole of the right to it; no cookie of the app's reaches this origin.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.headers(w.Header())
	rest, ok := strings.CutPrefix(r.URL.Path, "/e/")
	token, _, _ := strings.Cut(rest, "/")
	h.mu.Lock()
	s := h.tokens[token]
	h.mu.Unlock()
	if !ok || s == nil {
		http.Error(w, "no such editor: open it again from the app", http.StatusNotFound)
		return
	}
	select {
	case <-s.up:
	default:
		http.Error(w, "the editor is starting", http.StatusServiceUnavailable)
		return
	}
	s.active.Add(1)
	defer func() {
		s.used.Store(time.Now().UnixNano())
		s.active.Add(-1)
	}()
	// The broker's headers are set on the editor's answer (ModifyResponse); these were for a refusal.
	for k := range w.Header() {
		w.Header().Del(k)
	}
	s.proxy.ServeHTTP(w, r)
}

// dial asks the session's computer for one more connection and waits for it to arrive at ServeConn.
func (h *Hub) dial(ctx context.Context, s *session) (net.Conn, error) {
	id := ids.New("ec")
	wt := &waiting{machine: s.machine, got: make(chan net.Conn, 1)}
	h.mu.Lock()
	_, live := h.sessions[s.id]
	if live {
		h.conns[id] = wt
	}
	h.mu.Unlock()
	if !live {
		return nil, errors.New("the editor is closed")
	}
	defer func() {
		h.mu.Lock()
		delete(h.conns, id)
		h.mu.Unlock()
	}()
	if err := s.link.Push(ctx, &pb.Event{Kind: &pb.Event_EditorDial{EditorDial: &pb.EditorDial{Session: s.id, Conn: id}}}); err != nil {
		return nil, err
	}
	select {
	case c := <-wt.got:
		return c, nil
	case <-time.After(h.cfg.DialWait):
		return nil, errors.New("the computer did not connect")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// ServeConn takes a connection a computer opened for an editor (GET /v1/editor/conn?conn=, on the daemon listener).
// machine is the computer whose certificate the caller checked: a connection is taken only from the computer it
// was asked of, once.
func (h *Hub) ServeConn(w http.ResponseWriter, r *http.Request, machine string) {
	id := r.URL.Query().Get("conn")
	h.mu.Lock()
	wt := h.conns[id]
	if wt != nil && wt.machine == machine {
		delete(h.conns, id)
	} else {
		wt = nil
	}
	h.mu.Unlock()
	if wt == nil {
		http.Error(w, "no such connection", http.StatusNotFound)
		return
	}
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ws.SetReadLimit(-1)
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	wt.got <- &conn{Conn: websocket.NetConn(ctx, ws, websocket.MessageBinary), closed: cancel}
	// The request lives as long as the connection it became.
	<-ctx.Done()
}

// conn tells ServeConn when the proxy is done with it.
type conn struct {
	net.Conn
	closed context.CancelFunc
}

func (c *conn) Close() error {
	err := c.Conn.Close()
	c.closed()
	return err
}
