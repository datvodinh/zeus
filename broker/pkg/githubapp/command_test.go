package githubapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func keyPEM(t *testing.T) string {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
}

// fakeGitHub answers one conversion for code, with secrets the command must drop.
func fakeGitHub(t *testing.T, code, key string) *httptest.Server {
	t.Helper()
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		used := true
		once.Do(func() { used = false })
		if r.Method != http.MethodPost || r.URL.Path != "/app-manifests/"+code+"/conversions" || used {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 99, "slug": "zeus-acme", "pem": key, "owner": map[string]string{"login": "acme"},
			"webhook_secret": "whsec-SECRET", "client_id": "Iv1.x", "client_secret": "cs-SECRET",
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

var linkRE = regexp.MustCompile(`https?://\S+` + regexp.QuoteMeta(NewPath) + `\?state=(\S+)`)

func TestRunWritesTheKeyAndPrintsNoSecret(t *testing.T) {
	dir, key := t.TempDir(), keyPEM(t)
	gh := fakeGitHub(t, "code1", key)
	cfg := Config{DataDir: dir, PublicURL: "http://localhost:8080", APIURL: gh.URL, WebURL: "https://gh.example"}
	var out, msg bytes.Buffer
	var mu sync.Mutex
	done := make(chan error, 1)
	go func() {
		done <- Run(context.Background(), cfg, "acme", "", &out, lockedWriter{&mu, &msg})
	}()
	var state string
	for deadline := time.Now().Add(5 * time.Second); state == "" && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		if m := linkRE.FindStringSubmatch(msg.String()); m != nil {
			state, _ = url.QueryUnescape(m[1])
		}
		mu.Unlock()
	}
	if state == "" {
		t.Fatalf("no link in %q", msg.String())
	}
	if err := claim(dir, state, "code1", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, KeyFile))
	if err != nil || string(got) != key {
		t.Fatalf("key file: %v", err)
	}
	if fi, _ := os.Stat(filepath.Join(dir, KeyFile)); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	if out.String() != "id=99\nslug=zeus-acme\n" {
		t.Fatalf("out %q", out.String())
	}
	all := out.String() + msg.String()
	for _, secret := range []string{"PRIVATE KEY", "whsec-SECRET", "cs-SECRET", "code1"} {
		if strings.Contains(all, secret) {
			t.Fatalf("printed %s:\n%s", secret, all)
		}
	}
	if !strings.Contains(msg.String(), "https://gh.example/apps/zeus-acme/installations/new") || !strings.Contains(msg.String(), "Only select repositories") {
		t.Fatalf("no install link:\n%s", msg.String())
	}
	if _, err := readLink(dir); err == nil {
		t.Fatal("the link stayed")
	}
}

func TestRunRefusesWithAnApp(t *testing.T) {
	err := Run(context.Background(), Config{DataDir: t.TempDir(), Configured: true}, "", "", &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("%v", err)
	}
}

func TestRunRefusesBadNames(t *testing.T) {
	for _, c := range [][2]string{{"-acme", ""}, {"ac/me", ""}, {"", "<script>"}, {"", strings.Repeat("a", 35)}} {
		if err := Run(context.Background(), Config{DataDir: t.TempDir()}, c[0], c[1], &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Fatalf("%q %q accepted", c[0], c[1])
		}
	}
}

func TestRunStopsWhenTheLinkExpires(t *testing.T) {
	dir := t.TempDir()
	done := make(chan error, 1)
	go func() {
		done <- Run(context.Background(), Config{DataDir: dir, PublicURL: "http://localhost:8080"}, "", "", &bytes.Buffer{}, &bytes.Buffer{})
	}()
	var l link
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if l, err = readLink(dir); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal("no link")
	}
	l.Expires = time.Now().Add(-time.Second)
	b, _ := json.Marshal(l)
	if err := writeFile(filepath.Join(dir, linkFile), b); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "expired") {
			t.Fatalf("%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting after the link expired")
	}
}

func TestConvertRefusals(t *testing.T) {
	for name, body := range map[string]string{
		"no key":       `{"id":1,"slug":"a","pem":"nope"}`,
		"no id":        `{"slug":"a","pem":""}`,
		"bad slug":     `{"id":1,"slug":"../x","pem":""}`,
		"not json key": `{"id":1,"slug":"a","pem":"-----BEGIN RSA PRIVATE KEY-----` + "\n",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(body))
		}))
		_, err := convert(context.Background(), srv.URL, "c")
		srv.Close()
		if err == nil || strings.Contains(err.Error(), "PRIVATE KEY") {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestDefaultName(t *testing.T) {
	for in, want := range map[string]string{
		"https://zeus.acme.com":                     "broker zeus-acme-com",
		"http://localhost:8080":                     "broker localhost",
		"https://a.very-long-host-name.example.com": "broker a-very-long-host-name-examp",
	} {
		if got := defaultName(in); got != want || !nameRE.MatchString(got) {
			t.Fatalf("%s: %q", in, got)
		}
	}
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}
