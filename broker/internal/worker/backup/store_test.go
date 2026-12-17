package backup

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"

	"example.com/app/shared/common/sealstream"
	"example.com/app/shared/common/tunnel"
)

func TestDownloadAnswersARangeWithPartOfTheBackup(t *testing.T) {
	t.Parallel()
	s := offline(t)
	put(t, s, "p1", "sealed bytes")
	w := download(s, "p1", http.Header{"Range": {"bytes=7-11"}})
	if w.Code != http.StatusPartialContent || w.Body.String() != "bytes" {
		t.Fatalf("status %d body %q, want 206 with the range", w.Code, w.Body.String())
	}
	// A range past the store's first chunk, and two ranges in one answer, read from where they start.
	big := strings.Repeat("0123456789", 300_000)
	put(t, s, "p2", big)
	w = download(s, "p2", http.Header{"Range": {"bytes=2097150-2097159"}})
	if w.Code != http.StatusPartialContent || w.Body.String() != big[2097150:2097160] {
		t.Fatalf("a range in a later chunk: status %d body %q", w.Code, w.Body.String())
	}
	w = download(s, "p2", http.Header{"Range": {"bytes=2000000-2000003,5-8"}})
	if body := w.Body.String(); w.Code != http.StatusPartialContent || !strings.Contains(body, big[2000000:2000004]) || !strings.Contains(body, big[5:9]) {
		t.Fatalf("two ranges: status %d body %q", w.Code, body)
	}
}

func TestDownloadAnswers404ForNoBackupAndForANameThatIsNotAProjectID(t *testing.T) {
	t.Parallel()
	s := offline(t)
	if _, err := s.blobs.Put("p1", "outside", strings.NewReader("secret"), 0); err != nil {
		t.Fatal(err)
	}
	for name, project := range map[string]string{
		"no such backup":         "p2",
		"another blob's name":    "outside",
		"a path out of there":    "..%2Foutside",
		"an oversized name":      strings.Repeat("p", 65),
		"a backup's own blob id": "backup-p1",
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

func TestSealedKeyIsNilForABlobThatIsNotASealedStream(t *testing.T) {
	t.Parallel()
	s := offline(t)
	put(t, s, "p1", "not sealed")
	if got := s.sealedKey("p1"); got != nil {
		t.Fatalf("sealedKey of a plain blob = %x", got)
	}
	if got := s.sealedKey("p2"); got != nil {
		t.Fatalf("sealedKey of no blob = %x", got)
	}
}

func boxKey(t *testing.T) (raw []byte, b64 string) {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw = k.PublicKey().Bytes()
	return raw, base64.StdEncoding.EncodeToString(raw)
}

func sealedBackup(t *testing.T, project string, body []byte) []byte {
	t.Helper()
	key, _ := boxKey(t)
	var out bytes.Buffer
	sw, err := sealstream.NewWriter(&out, key, tunnel.BackupInfo(project))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := sw.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// from gives the pieces in turn, then the end; fail, when set, is given in place of the piece after the last.
func from(fail error, pieces ...[]byte) func() ([]byte, bool, error) {
	return func() ([]byte, bool, error) {
		if len(pieces) == 0 {
			return nil, fail == nil, fail
		}
		p := pieces[0]
		pieces = pieces[1:]
		return p, false, nil
	}
}

func stored(t *testing.T, s *Service, project string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := s.blobs.Get(project, Name(project), &buf); err != nil {
		t.Fatalf("the backup of %s: %v", project, err)
	}
	return buf.Bytes()
}

func TestABackupOverTheLimitKeepsTheOldOne(t *testing.T) {
	t.Parallel()
	s := offline(t)
	s.max = 2 << 20
	old := sealedBackup(t, "p1", []byte("the old one"))
	if _, err := s.keep("p1", from(nil, old)); err != nil {
		t.Fatal(err)
	}
	huge := bytes.Repeat([]byte("x"), 1<<20)
	if _, err := s.keep("p1", from(nil, huge, huge, huge)); !errors.Is(err, errTooBig) {
		t.Fatalf("keep over the limit = %v, want errTooBig", err)
	}
	if got := stored(t, s, "p1"); !bytes.Equal(got, old) {
		t.Fatal("a backup over the limit replaced the one before")
	}
	head, _ := sealstream.ReadHead(bytes.NewReader(old))
	if got := s.sealedKey("p1"); !bytes.Equal(got, head.Sealed) {
		t.Fatal("the refused backup changed the sealed key the apps are given")
	}
}
