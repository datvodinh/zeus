package backup

import (
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
)

// offline is a service with no database and no computers: for what is decided before either is asked.
func offline(t *testing.T) *Service {
	t.Helper()
	return New(nil, nil, t.TempDir(), time.Minute, Hooks{}, slog.New(slog.DiscardHandler))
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

func TestDownloadSendsTheSealedBytesAsAnAttachment(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if err := os.WriteFile(filepath.Join(s.dir, "p1"), []byte("sealed bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := download(s, "p1", nil)
	if w.Code != http.StatusOK || w.Body.String() != "sealed bytes" {
		t.Fatalf("status %d body %q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); cd != `attachment; filename="p1.backup"` {
		t.Fatalf("Content-Disposition = %q", cd)
	}
}

func TestDownloadAnswersARangeWithPartOfTheBackup(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if err := os.WriteFile(filepath.Join(s.dir, "p1"), []byte("sealed bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := download(s, "p1", http.Header{"Range": {"bytes=7-11"}})
	if w.Code != http.StatusPartialContent || w.Body.String() != "bytes" {
		t.Fatalf("status %d body %q, want 206 with the range", w.Code, w.Body.String())
	}
}

func TestDownloadAnswers404ForNoBackupAndForANameThatIsNotAProjectID(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if err := os.WriteFile(filepath.Join(s.dir, ".make-1"), []byte("half written"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.dir), "outside"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, project := range map[string]string{
		"no such backup":      "p2",
		"a file being made":   ".make-1",
		"a path out of there": "..%2Foutside",
		"an oversized name":   strings.Repeat("p", 65),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := download(s, project, nil)
			if w.Code != http.StatusNotFound || strings.TrimSpace(w.Body.String()) != "no such backup" {
				t.Fatalf("status %d body %q, want 404 no such backup", w.Code, w.Body.String())
			}
		})
	}
}

func TestSealedKeyIsNilForAFileThatIsNotASealedStream(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if err := os.WriteFile(filepath.Join(s.dir, "p1"), []byte("not sealed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := s.sealedKey("p1"); got != nil {
		t.Fatalf("sealedKey of a plain file = %x", got)
	}
	if got := s.sealedKey("p2"); got != nil {
		t.Fatalf("sealedKey of no file = %x", got)
	}
}
