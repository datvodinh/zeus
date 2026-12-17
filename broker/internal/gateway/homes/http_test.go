package homes

import (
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
