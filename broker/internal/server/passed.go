package server

import (
	"context"
	"net/http"

	"example.com/app/broker/internal/gateway/content"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// onItsComputer passes an HTTP request about a project, a thread or a run to the computer that holds its records;
// one that names none is the broker's own. A request from one of your computers is passed on only once its
// certificate checked out, with the computer's id.
func (s *Server) onItsComputer(fromMachine bool, own http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind, id := "project", r.PathValue("project")
		if v := r.PathValue("id"); v != "" {
			kind, id = "thread", v
		}
		if v := r.PathValue("run"); v != "" {
			kind, id = "run", v
		}
		if !s.homes.Settled(r.Context(), kind, id) {
			http.Error(w, "the project is moving to its computer", http.StatusServiceUnavailable)
			return
		}
		if id == "" {
			own(w, r)
			return
		}
		home := s.homes.Owner(r.Context(), kind, id)
		if home == "" {
			http.Error(w, "no such "+kind, http.StatusNotFound)
			return
		}
		machine := ""
		if fromMachine {
			m, _, code, why := s.pairing.CertMachine(r)
			if code != 0 {
				http.Error(w, why, code)
				return
			}
			machine = m.ID
		}
		s.homes.Pass(w, r, home, machine)
	})
}

// elsewhere reaches the records your computers hold, for the screens the broker shows (side.Elsewhere).
type elsewhere struct{ s *Server }

func (e elsewhere) Run(ctx context.Context, id string) (store.Run, store.Thread, error) {
	info, err := e.s.homes.Run(ctx, id)
	return info.Run, info.Thread, err
}

func (e elsewhere) Append(ctx context.Context, stream string, ev *pb.StreamEvent) bool {
	return e.s.homes.Append(ctx, stream, ev)
}

// checked is a computer's route with the broker's own look first: a publish from one of your computers is checked
// for every connector value of the workspace before it reaches the project's computer. Its body is read only once
// the certificate checked out.
func (s *Server) checked(pattern string, h http.Handler) http.Handler {
	if pattern != "PUT /v1/artifacts/{run}" {
		return h
	}
	intake := s.content.Intake(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, code, why := s.pairing.CertMachine(r); code != 0 {
			http.Error(w, why, code)
			return
		}
		intake.ServeHTTP(w, r)
	})
}

// Content serves one file of the artifact version a checked token opens.
func (s *Server) Content(c content.Claim, token, path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.content.Serve(w, r, c, token, path) })
}

// connectorValues are every value of every connection the workspace keeps, for the intake check. A broker with no
// vault keeps none.
func (s *Server) connectorValues(ctx context.Context) ([][]byte, error) {
	if !s.lease.On() {
		return nil, nil
	}
	names, err := s.q.ListCredentialNames(ctx)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for _, c := range names {
		vals, err := s.lease.Values(ctx, c.Kind, c.Name)
		if err != nil {
			return nil, err
		}
		for _, v := range vals {
			if len(v) >= 8 {
				out = append(out, []byte(v))
			}
		}
	}
	return out, nil
}
