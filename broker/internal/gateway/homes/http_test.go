package homes

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// handler is the computer's side of one HTTP request through the tunnel.
type handler struct {
	mu     sync.Mutex
	opened []tunnel.HTTPOpen
	pieces [][]byte
	// head and body are the answer; a nil head answers bytes that are no head.
	head *tunnel.HTTPHead
	body [][]byte
	// failAt names the step that fails; doneAfter is the number of pieces after which the handler wants no more.
	failAt    string
	doneAfter int
}

func (h *handler) serve(fr *pb.HostFrame) ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if fr.Kind == h.failAt {
		return nil, wire.Errf("unavailable", "gone")
	}
	switch fr.Kind {
	case tunnel.KindHTTPOpen:
		var o tunnel.HTTPOpen
		if err := json.Unmarshal(fr.Body, &o); err != nil {
			return nil, err
		}
		h.opened = append(h.opened, o)
		return []byte("req1"), nil
	case tunnel.KindHTTPWrite:
		if fr.Stream != "req1" {
			return nil, errors.New("a piece for another request")
		}
		h.pieces = append(h.pieces, fr.Body)
		if h.doneAfter > 0 && len(h.pieces) >= h.doneAfter {
			return []byte("done"), nil
		}
		return nil, nil
	case tunnel.KindHTTPHead:
		if h.head == nil {
			return []byte("{not a head"), nil
		}
		return json.Marshal(h.head)
	case tunnel.KindHTTPRead:
		if len(h.body) == 0 {
			return nil, nil
		}
		b := h.body[0]
		h.body = h.body[1:]
		if b == nil {
			return nil, wire.Errf("unavailable", "gone mid-answer")
		}
		return b, nil
	}
	return nil, nil
}

func (h *handler) taken() (opened []tunnel.HTTPOpen, body []byte, pieces int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.opened, bytes.Join(h.pieces, nil), len(h.pieces)
}

func pass(t *testing.T, s *Service, r *http.Request, home, machine string) (res *http.Response, body string) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Pass(rec, r, home, machine)
	res = rec.Result()
	b, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		t.Fatalf("read answer: %v", err)
	}
	return res, string(b)
}

func TestPassRefusesWhenTheProjectsComputerIsNotRunning(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	connect(t, s, "greeting")
	for _, home := range []string{"nobody", "greeting", ""} {
		res, body := pass(t, s, httptest.NewRequest(http.MethodGet, "/v1/files/x", http.NoBody), home, "")
		if res.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body, "offline") {
			t.Errorf("home %q: %d %q, want 503", home, res.StatusCode, body)
		}
	}
}

func TestPassCarriesTheRequestAndCopiesTheAnswer(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	h := &handler{
		head: &tunnel.HTTPHead{Status: http.StatusPartialContent, Header: map[string]string{"Content-Type": "text/plain", "Etag": `"v1"`}},
		body: [][]byte{[]byte("hello, "), []byte("world")},
	}
	f.answers(h.serve)
	sent := bytes.Repeat([]byte("0123456789abcdef"), (tunnel.HTTPPiece*2+1000)/16)
	r := httptest.NewRequest(http.MethodPut, "/v1/files/a%20b?rev=3&x=y", bytes.NewReader(sent))
	for k, v := range map[string]string{
		"Content-Type": "application/octet-stream", "Range": "bytes=0-4", "If-None-Match": `"v0"`, "X-Checkpoint-Meta": "m",
		"Cookie": "session=secret", "Authorization": "Bearer secret", "X-Forwarded-For": "10.0.0.1",
	} {
		r.Header.Set(k, v)
	}
	res, body := pass(t, s, r, "home", "worker")
	if res.StatusCode != http.StatusPartialContent || body != "hello, world" {
		t.Fatalf("answer = %d %q", res.StatusCode, body)
	}
	if res.Header.Get("Content-Type") != "text/plain" || res.Header.Get("ETag") != `"v1"` {
		t.Fatalf("answer headers = %v", res.Header)
	}
	opened, got, pieces := h.taken()
	if len(opened) != 1 {
		t.Fatalf("%d requests opened, want 1", len(opened))
	}
	o := opened[0]
	if o.Method != http.MethodPut || o.Path != "/v1/files/a b" || o.Query != "rev=3&x=y" || o.Length != int64(len(sent)) || o.Machine != "worker" {
		t.Fatalf("opened = %+v", o)
	}
	want := map[string]string{"Content-Type": "application/octet-stream", "Range": "bytes=0-4", "If-None-Match": `"v0"`, "X-Checkpoint-Meta": "m"}
	if len(o.Header) != len(want) {
		t.Fatalf("headers passed on = %v, want only %v", o.Header, want)
	}
	for k, v := range want {
		if o.Header[k] != v {
			t.Errorf("header %s = %q, want %q", k, o.Header[k], v)
		}
	}
	if !bytes.Equal(got, sent) {
		t.Fatalf("the computer took %d bytes of body, want the %d sent, unchanged", len(got), len(sent))
	}
	if pieces != 3 {
		t.Fatalf("the body went in %d pieces, want 3 of at most %d bytes", pieces, tunnel.HTTPPiece)
	}
	if n := len(f.frames(tunnel.KindHTTPDrop)); n != 0 {
		t.Fatalf("a request that ended well was dropped %d times", n)
	}
}

func TestPassOfARequestWithNoBodySendsNoPiece(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	h := &handler{head: &tunnel.HTTPHead{Status: http.StatusNoContent}}
	f.answers(h.serve)
	res, body := pass(t, s, httptest.NewRequest(http.MethodGet, "/v1/files/x", http.NoBody), "home", "")
	if res.StatusCode != http.StatusNoContent || body != "" {
		t.Fatalf("answer = %d %q", res.StatusCode, body)
	}
	opened, _, pieces := h.taken()
	if pieces != 0 || len(opened) != 1 || opened[0].Machine != "" || len(opened[0].Header) != 0 {
		t.Fatalf("opened = %+v with %d pieces", opened, pieces)
	}
}

func TestPassStopsSendingOnceTheHandlerAnswered(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	h := &handler{head: &tunnel.HTTPHead{Status: http.StatusRequestEntityTooLarge}, body: [][]byte{[]byte("too big")}, doneAfter: 1}
	f.answers(h.serve)
	sent := bytes.Repeat([]byte("x"), tunnel.HTTPPiece*3)
	res, body := pass(t, s, httptest.NewRequest(http.MethodPut, "/v1/files/x", bytes.NewReader(sent)), "home", "")
	if res.StatusCode != http.StatusRequestEntityTooLarge || body != "too big" {
		t.Fatalf("answer = %d %q", res.StatusCode, body)
	}
	if _, _, pieces := h.taken(); pieces != 1 {
		t.Fatalf("%d pieces sent after the handler said done at 1", pieces)
	}
}

// failing reads some of a body and then breaks.
type failing struct{ left int }

func (f *failing) Read(p []byte) (int, error) {
	if f.left == 0 {
		return 0, errors.New("the connection broke")
	}
	n := min(len(p), f.left)
	f.left -= n
	return n, nil
}

func TestPassFailures(t *testing.T) {
	t.Parallel()
	ok := &tunnel.HTTPHead{Status: http.StatusOK}
	cases := []struct {
		name   string
		h      *handler
		body   io.Reader
		status int
		says   string
		drops  bool
	}{
		{"the computer refuses to open", &handler{head: ok, failAt: tunnel.KindHTTPOpen}, strings.NewReader("x"), http.StatusServiceUnavailable, "did not answer", false},
		{"the computer goes away mid-body", &handler{head: ok, failAt: tunnel.KindHTTPWrite}, strings.NewReader("x"), http.StatusBadGateway, "went away", true},
		{"the app stops sending", &handler{head: ok}, &failing{left: 10}, http.StatusBadRequest, "request stopped", true},
		{"the computer never sends a head", &handler{head: ok, failAt: tunnel.KindHTTPHead}, strings.NewReader("x"), http.StatusBadGateway, "did not answer", true},
		{"the head is not JSON", &handler{}, strings.NewReader("x"), http.StatusBadGateway, "did not answer", true},
		{"the head has no status", &handler{head: &tunnel.HTTPHead{}}, strings.NewReader("x"), http.StatusBadGateway, "did not answer", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newService(t, noDatabase(t))
			f := ready(t, s, "home")
			f.answers(c.h.serve)
			res, body := pass(t, s, httptest.NewRequest(http.MethodPost, "/v1/files/x", c.body), "home", "")
			if res.StatusCode != c.status || !strings.Contains(body, c.says) {
				t.Fatalf("answer = %d %q, want %d saying %q", res.StatusCode, body, c.status, c.says)
			}
			if !c.drops {
				return
			}
			eventually(t, "the computer was told to drop the request", func() bool { return len(f.frames(tunnel.KindHTTPDrop)) == 1 })
			if got := f.frames(tunnel.KindHTTPDrop)[0].Stream; got != "req1" {
				t.Fatalf("dropped %q, want the request that was opened", got)
			}
		})
	}
}

func TestPassEndsTheAnswerWhereTheComputerWentAway(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	h := &handler{head: &tunnel.HTTPHead{Status: http.StatusOK}, body: [][]byte{[]byte("first "), nil, []byte("never")}}
	f.answers(h.serve)
	res, body := pass(t, s, httptest.NewRequest(http.MethodGet, "/v1/files/x", http.NoBody), "home", "")
	if res.StatusCode != http.StatusOK || body != "first " {
		t.Fatalf("answer = %d %q, want what arrived before the break", res.StatusCode, body)
	}
	eventually(t, "the computer was told to drop the request", func() bool { return len(f.frames(tunnel.KindHTTPDrop)) == 1 })
}
