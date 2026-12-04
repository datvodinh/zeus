package broker

import (
	"context"
	"net/http"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/db/gen/store"
)

// onItsComputer answers an HTTP request about a project, a thread or a run: from the broker's own records, or, when
// a computer holds them (ADR 0007), by passing the request to that computer. A request from one of your computers
// is passed on only once its certificate checked out, with the computer's id.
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
		home := s.homes.Owner(r.Context(), kind, id)
		if home == "" {
			done := s.homes.Own()
			if home = s.homes.Owner(r.Context(), kind, id); home == "" {
				defer done()
				own(w, r)
				return
			}
			done()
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
