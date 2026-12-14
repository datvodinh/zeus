package media

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxBody is the largest request the internal API reads: an SDP answer is a few kilobytes.
const maxBody = 64 << 10

type openRequest struct {
	Machine   string `json:"machine"`
	Workspace string `json:"workspace"`
	Codec     string `json:"codec"`
}

type offerRequest struct {
	TURNUsername string `json:"turn_username"`
	TURNPassword string `json:"turn_password"`
}

type sdpBody struct {
	SDP string `json:"sdp"`
}

type driverRequest struct {
	Viewer string `json:"viewer"`
}

// Handler is the internal API the broker drives, on the stack's network only and behind token.
func (m *Server) Handler(token string) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range m.routes() {
		mux.HandleFunc(rt.pattern, rt.handle)
	}
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "media: not the broker", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

type route struct {
	pattern string
	handle  http.HandlerFunc
}

// routes are the internal API's operations, as proto/openapi/media.yaml specifies them.
func (m *Server) routes() []route {
	return []route{
		{"GET /v1/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }},
		{"GET /v1/probe", func(w http.ResponseWriter, r *http.Request) { answer(w, m.Probe(r.Context()), nil) }},
		{"PUT /v1/sessions/{session}", func(w http.ResponseWriter, r *http.Request) {
			var req openRequest
			if read(w, r, &req) {
				answer(w, nil, m.Open(r.PathValue("session"), req.Machine, req.Workspace, req.Codec))
			}
		}},
		{"GET /v1/sessions/{session}", func(w http.ResponseWriter, r *http.Request) {
			st, err := m.State(r.PathValue("session"))
			answer(w, st, err)
		}},
		{"DELETE /v1/sessions/{session}", func(w http.ResponseWriter, r *http.Request) {
			m.Close(r.PathValue("session"))
			w.WriteHeader(http.StatusNoContent)
		}},
		{"PUT /v1/sessions/{session}/viewers/{viewer}", func(w http.ResponseWriter, r *http.Request) {
			var req offerRequest
			if read(w, r, &req) {
				sdp, err := m.Offer(r.PathValue("session"), r.PathValue("viewer"), req.TURNUsername, req.TURNPassword)
				answer(w, sdpBody{SDP: sdp}, err)
			}
		}},
		{"PUT /v1/sessions/{session}/viewers/{viewer}/answer", func(w http.ResponseWriter, r *http.Request) {
			var req sdpBody
			if read(w, r, &req) {
				answer(w, nil, m.Answer(r.PathValue("session"), r.PathValue("viewer"), req.SDP))
			}
		}},
		{"DELETE /v1/sessions/{session}/viewers/{viewer}", func(w http.ResponseWriter, r *http.Request) {
			m.Leave(r.PathValue("session"), r.PathValue("viewer"))
			w.WriteHeader(http.StatusNoContent)
		}},
		{"PUT /v1/sessions/{session}/driver", func(w http.ResponseWriter, r *http.Request) {
			var req driverRequest
			if read(w, r, &req) {
				answer(w, nil, m.Drive(r.PathValue("session"), req.Viewer))
			}
		}},
	}
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		http.Error(w, "media: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func answer(w http.ResponseWriter, body any, err error) {
	switch {
	case errors.Is(err, ErrNoSession), errors.Is(err, ErrNoViewer):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrViewer), errors.Is(err, ErrOpenElsewhere), errors.Is(err, errTURNUser), errors.Is(err, errAnswered):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
	case body == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
}
