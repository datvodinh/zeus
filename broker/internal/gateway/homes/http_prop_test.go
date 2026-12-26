package homes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: an upload whose connection broke reached the project's computer as a whole one, so half of a thread's saved work
// was kept as all of it. An answer that the computer could not end was a whole one to whoever had asked.
// Property: wherever one of them breaks, nobody takes a part for all of it.
func TestPropNobodyTakesAPartForTheWhole(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	servers := make([]*httptest.Server, 3) // the second speaks HTTP/2, which says sooner that somebody has gone; the third never does
	for k := range servers {
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if k == 2 {
				r = r.WithContext(context.WithoutCancel(r.Context()))
			}
			s.Pass(w, r, "home", "")
		}))
		srv.EnableHTTP2 = k == 1
		srv.StartTLS()
		srv.Client().Transport.(*http.Transport).ExpectContinueTimeout = 10 * time.Second
		t.Cleanup(srv.Close)
		servers[k] = srv
	}
	asked := 0
	rapid.Check(t, func(rt *rapid.T) {
		srv := rapid.SampledFrom(servers).Draw(rt, "server")
		part := func(what string) []byte {
			n := rapid.SampledFrom([]int{0, 1, tunnel.HTTPPiece - 1, tunnel.HTTPPiece, tunnel.HTTPPiece + 1}).Draw(rt, what)
			return bytes.Repeat([]byte{rapid.Byte().Draw(rt, "of")}, n)
		}
		body, answer := slices.Concat(part("body"), part("more")), [][]byte{part("answer"), part("more")}
		breaks := rapid.SampledFrom([]string{"", "body", "answer"}).Draw(rt, "breaks")
		want := bytes.Join(answer, nil)
		asked++
		h := &handler{id: fmt.Sprint("req", asked), head: &tunnel.HTTPHead{Status: http.StatusOK}}
		for _, b := range answer {
			if len(b) > 0 {
				h.body = append(h.body, b)
			}
		}
		if breaks == "answer" {
			h.body = append(h.body[:rapid.IntRange(0, len(h.body)).Draw(rt, "after")], nil)
		}
		f.mu.Lock()
		f.got, f.answer = nil, h.serve
		f.mu.Unlock()

		var up io.Reader = bytes.NewReader(body)
		if breaks == "body" {
			up = io.MultiReader(bytes.NewReader(body[:rapid.IntRange(0, len(body)).Draw(rt, "after")]), iotest.ErrReader(errors.New("the connection broke")))
		}
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, srv.URL, up)
		if err != nil {
			rt.Fatal(err)
		}
		if req.ContentLength = -1; rapid.Bool().Draw(rt, "it says how much") {
			req.ContentLength = int64(len(body)) + 1
			if breaks != "body" {
				req.ContentLength--
			}
		}
		req.Header.Set("Expect", "100-continue") // it is there before its body breaks
		var got []byte
		res, err := srv.Client().Do(req)
		if err == nil {
			got, err = io.ReadAll(res.Body)
			_ = res.Body.Close()
		}
		if breaks == "body" {
			eventually(t, "the computer heard how the request ended", func() bool {
				return f.told(tunnel.KindHTTPDrop, h.id)+f.told(tunnel.KindHTTPHead, h.id) > 0
			})
			if f.told(tunnel.KindHTTPHead, h.id) > 0 {
				rt.Fatalf("the computer has %d of %d bytes, and takes them for all", len(slices.Concat(h.pieces...)), len(body))
			}
			return
		}
		if !bytes.Equal(slices.Concat(h.pieces...), body) {
			rt.Fatalf("the computer gets %d of %d bytes", len(slices.Concat(h.pieces...)), len(body))
		}
		if whole := err == nil; whole != (breaks == "") || whole && !bytes.Equal(got, want) {
			rt.Fatalf("an answer of %d bytes is one of %d (%v)", len(want), len(got), err)
		}
	})
}

// Bug: the computer was not told when whoever asked went away while it took their request up. It kept the request and
// the start of its answer until its line to the broker ended.
// Property: whenever they go away, the computer has given its whole answer or hears that nobody wants the rest.
func TestPropARequestNobodyWaitsForIsDropped(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	f := ready(t, s, "home")
	asked := 0
	rapid.Check(t, func(rt *rapid.T) {
		asked++
		h := &handler{id: fmt.Sprint("req", asked), head: &tunnel.HTTPHead{Status: http.StatusOK}}
		body := make([]byte, rapid.IntRange(0, 2).Draw(rt, "pieces")*tunnel.HTTPPiece)
		h.body = slices.Repeat([][]byte{[]byte("a piece")}, rapid.IntRange(0, 2).Draw(rt, "pieces of the answer"))
		all := len(h.body) + 1 // the last one is empty, and says so

		ctx, goes := context.WithCancel(t.Context())
		defer goes()
		var steps atomic.Int32
		last := rapid.Int32Range(1, 7).Draw(rt, "they go at step")
		f.answers(func(fr *pb.HostFrame) ([]byte, error) {
			if steps.Add(1) == last {
				goes()
			}
			return h.serve(fr)
		})
		func() {
			defer func() { _ = recover() }() // how an answer that breaks ends
			s.Pass(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/files", bytes.NewReader(body)), "home", "")
		}()
		eventually(t, "the computer is done with the request", func() bool {
			return f.told(tunnel.KindHTTPRead, h.id) == all || f.told(tunnel.KindHTTPDrop, h.id) > 0
		})
	})
}
