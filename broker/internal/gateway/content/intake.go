package content

import (
	"bytes"
	"io"
	"net/http"

	"example.com/app/shared/common/artifact"
)

// Intake reads a publish whole and passes it on to the project's computer only when no connector value of the
// workspace is in it. The worker checked its own run's values; these are every connection's, which a run may have
// read somewhere else.
func (s *Service) Intake(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, artifact.MaxBundle+1))
		if err != nil || len(body) > artifact.MaxBundle {
			http.Error(w, "an artifact's files are at most 16 MB together", http.StatusRequestEntityTooLarge)
			return
		}
		files, err := artifact.ReadTar(bytes.NewReader(body))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		known, err := s.values(r.Context())
		if err != nil {
			http.Error(w, "the broker could not check the artifact for secrets now: publish it again in a minute", http.StatusServiceUnavailable)
			return
		}
		if sec := artifact.FindSecret(files, known); sec != nil {
			http.Error(w, sec.Error(), http.StatusUnprocessableEntity)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		next.ServeHTTP(w, r)
	})
}
