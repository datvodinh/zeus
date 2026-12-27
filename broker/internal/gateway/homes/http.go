package homes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"example.com/app/shared/common/pieces"
	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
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
		http.Error(w, "the project's machine is offline", http.StatusServiceUnavailable)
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
	// Also when whoever asked goes away meanwhile: the computer keeps the request until it is told by name to drop it.
	name, err := h.tun.Call(context.WithoutCancel(ctx), &pb.HostFrame{Kind: tunnel.KindHTTPOpen, Body: body})
	if err != nil {
		http.Error(w, "the project's machine did not answer: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	id := string(name)
	drop := func() { // whoever asked has often gone by then, and ctx with them
		_ = h.tun.Send(context.WithoutCancel(ctx), &pb.HostFrame{Kind: tunnel.KindHTTPDrop, Stream: id})
	}
	piece := make([]byte, tunnel.HTTPPiece)
	for over, wants := false, true; wants && !over; {
		var n int
		if n, over, err = pieces.Next(r.Body, piece); err != nil {
			drop()
			http.Error(w, "the request stopped: "+err.Error(), http.StatusBadRequest)
			return
		}
		if n > 0 {
			took, err := h.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPWrite, Stream: id, Body: piece[:n]})
			if err != nil {
				drop()
				http.Error(w, "the project's machine went away: "+err.Error(), http.StatusBadGateway)
				return
			}
			wants = string(took) != "done"
		}
	}
	raw, err := h.tun.CallFor(ctx, &pb.HostFrame{Kind: tunnel.KindHTTPHead, Stream: id}, 2*time.Minute)
	var head tunnel.HTTPHead
	if err == nil {
		err = json.Unmarshal(raw, &head)
	}
	if err == nil && head.Status == 0 {
		err = errors.New("its answer has no status")
	}
	if err != nil {
		drop()
		http.Error(w, "the project's machine did not answer: "+err.Error(), http.StatusBadGateway)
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
			panic(http.ErrAbortHandler) // to whoever asked, an answer that just ends would be all of it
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
