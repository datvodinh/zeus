package backup

import (
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
)

// offline is a service with no database and no computers, on a store in memory: for what is decided before either
// is asked.
func offline(t *testing.T) *Service {
	t.Helper()
	return New(nil, nil, newMem(), time.Minute, 0, Hooks{}, slog.New(slog.DiscardHandler))
}

// put keeps body as the project's backup, as a pass would.
func put(t *testing.T, s *Service, project, body string) {
	t.Helper()
	if _, err := s.blobs.Put(project, Name(project), strings.NewReader(body), 0); err != nil {
		t.Fatal(err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func TestKeyIDIsTheStartOfTheKeysHashAndEmptyForNoKey(t *testing.T) {
	t.Parallel()
	if got := KeyID(nil); got != "" {
		t.Fatalf("KeyID(nil) = %q, want empty", got)
	}
	// sha256("abc") starts ba7816bf8f01cfea.
	if got := KeyID([]byte("abc")); got != "ba7816bf8f01cfea" {
		t.Fatalf("KeyID(abc) = %q", got)
	}
	if KeyID([]byte("abc")) == KeyID([]byte("abd")) {
		t.Fatal("two keys have one id")
	}
}

func TestSetKeyRefusesAKeyThatIsNot32BytesOfBase64(t *testing.T) {
	t.Parallel()
	s := offline(t)
	for name, key := range map[string]string{
		"not base64": "***",
		"too short":  "AAAA",
		"too long":   strings.Repeat("A", 48),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantCode(t, s.SetKey(t.Context(), key), "bad_request")
		})
	}
}

func TestRestoreRefusesARequestThatNamesNoProjectComputerOrKey(t *testing.T) {
	t.Parallel()
	s := offline(t)
	for name, c := range map[string]struct {
		project, machine string
		key              []byte
	}{
		"no project":         {"", "m1", []byte("k")},
		"a path as project":  {"../p1", "m1", []byte("k")},
		"an oversized id":    {strings.Repeat("p", 65), "m1", []byte("k")},
		"no computer":        {"p1", "", []byte("k")},
		"no key":             {"p1", "m1", nil},
		"a dash in the name": {"p-1", "m1", []byte("k")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantCode(t, s.Restore(t.Context(), c.project, c.machine, c.key), "bad_request")
		})
	}
}

func download(s *Service, project string, header http.Header) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/backups/{project}", s.Download)
	r := httptest.NewRequest(http.MethodGet, "/v1/backups/"+project, http.NoBody)
	maps.Copy(r.Header, header)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}
