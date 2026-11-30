package homes

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
)

// passed are the request headers that go on to the computer; the rest are the broker's own business.
var passed = []string{"Content-Type", "Range", "If-Range", "If-None-Match", "If-Modified-Since", "If-Match", "Accept", "X-Checkpoint-Meta"}

// Pass hands an HTTP request to the computer whose records hold what it is about and copies that computer's answer
// back. machine is the computer that asked, whose certificate the caller checked; empty for a signed-in app.
func (s *Service) Pass(w http.ResponseWriter, r *http.Request, home, machine string) {
	s.mu.Lock()
	h := s.homes[home]
	s.mu.Unlock()
	if h == nil || !h.ready {
		http.Error(w, "the project's computer is offline", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	open := tunnel.HTTPOpen{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Header: map[string]string{}, Length: r.ContentLength, Machine: machine}
	for _, k := range passed {
		if v := r.Header.Get(k); v != "" {
			open.Header[k] = v
		}
	}
	body, _ := json.Marshal(open)
	name, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPOpen, Body: body})
	if err != nil {
		http.Error(w, "the project's computer did not answer", http.StatusServiceUnavailable)
		return
	}
	id := string(name)
	drop := func() { _ = h.tun.Send(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPDrop, Stream: id}) }
	piece := make([]byte, tunnel.HTTPPiece)
	for {
		n, rerr := io.ReadFull(r.Body, piece)
		if n > 0 {
			took, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPWrite, Stream: id, Body: piece[:n]})
			if err != nil {
				drop()
				http.Error(w, "the project's computer went away", http.StatusBadGateway)
				return
			}
			if string(took) == "done" {
				break
			}
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) && !errors.Is(rerr, io.ErrUnexpectedEOF) {
				drop()
				http.Error(w, "the request stopped", http.StatusBadRequest)
				return
			}
			break
		}
	}
	raw, err := h.tun.CallFor(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPHead, Stream: id}, 2*time.Minute)
	var head tunnel.HTTPHead
	if err != nil || json.Unmarshal(raw, &head) != nil || head.Status == 0 {
		drop()
		http.Error(w, "the project's computer did not answer", http.StatusBadGateway)
		return
	}
	for k, v := range head.Header {
		w.Header().Set(k, v)
	}
	w.WriteHeader(head.Status)
	for {
		b, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPRead, Stream: id})
		if err != nil {
			drop()
			return
		}
		if len(b) == 0 {
			return
		}
		if _, err := w.Write(b); err != nil {
			drop()
			return
		}
	}
}
