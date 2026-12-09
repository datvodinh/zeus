package push

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// keyFile writes a .p8 as Apple hands it out (an EC P-256 key in PKCS#8) and returns its path and the key.
func keyFile(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return writeKey(t, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), k
}

func writeKey(t *testing.T, b []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "AuthKey.p8")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// got is one request as the fake APNs saw it.
type got struct {
	path   string
	header http.Header
	body   string
}

// fakeAPNs answers every push with status and body, and keeps what it was sent.
type fakeAPNs struct {
	srv    *httptest.Server
	mu     sync.Mutex
	status int
	body   string
	reqs   []got
}

func newFakeAPNs(t *testing.T) *fakeAPNs {
	t.Helper()
	f := &fakeAPNs{status: http.StatusOK}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.reqs = append(f.reqs, got{path: r.Method + " " + r.URL.Path, header: r.Header.Clone(), body: string(b)})
		status, body := f.status, f.body
		f.mu.Unlock()
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeAPNs) answer(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status, f.body = status, body
}

func (f *fakeAPNs) last(t *testing.T) got {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.reqs) == 0 {
		t.Fatal("APNs got no request")
	}
	return f.reqs[len(f.reqs)-1]
}

func client(t *testing.T, f *fakeAPNs) (*APNs, *ecdsa.PrivateKey) {
	t.Helper()
	path, key := keyFile(t)
	a, err := New(path, "KEY123", "TEAM456", f.srv.URL+"/")
	if err != nil || a == nil {
		t.Fatalf("New: %v, %v", a, err)
	}
	return a, key
}

func TestNewSendsNoPushesWithoutAKeyAndItsNames(t *testing.T) {
	t.Parallel()
	path, _ := keyFile(t)
	for name, args := range map[string][3]string{
		"no key file": {"", "KEY", "TEAM"}, "no key id": {path, "", "TEAM"}, "no team id": {path, "KEY", ""}, "nothing": {},
	} {
		a, err := New(args[0], args[1], args[2], "")
		if a != nil || err != nil {
			t.Errorf("%s: New gave %v, %v; want no client and no error", name, a, err)
		}
	}
}

func TestNewRefusesAKeyFileThatIsNotAnECKey(t *testing.T) {
	t.Parallel()
	_, edKey, _ := ed25519.GenerateKey(rand.Reader)
	edDER, _ := x509.MarshalPKCS8PrivateKey(edKey)
	good, _ := keyFile(t)
	goodPEM, _ := os.ReadFile(good)
	blk, _ := pem.Decode(goodPEM)
	cases := []struct {
		name, path, want string
	}{
		{"missing file", filepath.Join(t.TempDir(), "none.p8"), "no such file"},
		{"not PEM", writeKey(t, []byte("-----BEGIN nothing")), "not PEM"},
		{"empty", writeKey(t, nil), "not PEM"},
		{"PEM around bytes that are no key", writeKey(t, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}})), ""},
		{"a key cut short", writeKey(t, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: blk.Bytes[:len(blk.Bytes)/2]})), ""},
		{"an Ed25519 key", writeKey(t, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: edDER})), "not an EC key"},
	}
	for _, c := range cases {
		a, err := New(c.path, "KEY", "TEAM", "")
		if err == nil || a != nil {
			t.Errorf("%s: New gave %v, %v; want an error", c.name, a, err)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not say %q", c.name, err, c.want)
		}
	}
}

func TestSendPostsThePayloadWithAlertDefaults(t *testing.T) {
	t.Parallel()
	f := newFakeAPNs(t)
	a, key := client(t, f)
	payload := map[string]any{"aps": map[string]any{"alert": "Hello"}}
	before := time.Now().Unix()
	if err := a.Send(context.Background(), Message{Token: "abc123", Topic: "com.example.app", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	req := f.last(t)
	if req.path != "POST /3/device/abc123" {
		t.Fatalf("request %q, want POST /3/device/abc123", req.path)
	}
	for h, want := range map[string]string{
		"Apns-Topic": "com.example.app", "Apns-Push-Type": "alert", "Apns-Priority": "10", "Content-Type": "application/json",
	} {
		if got := req.header.Get(h); got != want {
			t.Errorf("%s: %q, want %q", h, got, want)
		}
	}
	if _, ok := req.header["Apns-Collapse-Id"]; ok {
		t.Error("a collapse id was sent although the message has none")
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(req.body), &sent); err != nil || sent["aps"].(map[string]any)["alert"] != "Hello" {
		t.Fatalf("body %q is not the payload (%v)", req.body, err)
	}
	auth := req.header.Get("Authorization")
	if !strings.HasPrefix(auth, "bearer ") {
		t.Fatalf("Authorization %q does not start with bearer", auth)
	}
	claims := jwt.MapClaims{}
	tok, err := jwt.ParseWithClaims(strings.TrimPrefix(auth, "bearer "), claims, func(*jwt.Token) (any, error) { return &key.PublicKey, nil },
		jwt.WithValidMethods([]string{"ES256"}))
	if err != nil {
		t.Fatalf("the provider token does not verify with the .p8 key: %v", err)
	}
	if tok.Header["kid"] != "KEY123" || claims["iss"] != "TEAM456" {
		t.Fatalf("token kid %v and iss %v, want KEY123 and TEAM456", tok.Header["kid"], claims["iss"])
	}
	if iat, _ := claims["iat"].(float64); int64(iat) < before || int64(iat) > time.Now().Unix() {
		t.Fatalf("token iat %v is not now", claims["iat"])
	}
}

func TestSendCarriesTypePriorityAndCollapseID(t *testing.T) {
	t.Parallel()
	f := newFakeAPNs(t)
	a, _ := client(t, f)
	err := a.Send(context.Background(), Message{Token: "t", Topic: "com.example.app.push-type.liveactivity", Type: "liveactivity", Priority: 5, CollapseID: "thread-1", Sandbox: true})
	if err != nil {
		t.Fatal(err)
	}
	req := f.last(t)
	for h, want := range map[string]string{"Apns-Push-Type": "liveactivity", "Apns-Priority": "5", "Apns-Collapse-Id": "thread-1"} {
		if got := req.header.Get(h); got != want {
			t.Errorf("%s: %q, want %q", h, got, want)
		}
	}
	if req.body != "null" {
		t.Errorf("a message with no payload sent %q, want null", req.body)
	}
}

func TestSendReusesTheProviderToken(t *testing.T) {
	t.Parallel()
	f := newFakeAPNs(t)
	a, _ := client(t, f)
	for range 3 {
		if err := a.Send(context.Background(), Message{Token: "t", Topic: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	first := f.reqs[0].header.Get("Authorization")
	for i, r := range f.reqs {
		if r.header.Get("Authorization") != first {
			t.Fatalf("push %d was signed with a new provider token; Apple refuses tokens made too often", i+1)
		}
	}
}

func TestSendTellsAGoneTokenFromOtherFailures(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		status int
		body   string
		gone   bool
		want   string
	}{
		{"410", http.StatusGone, `{"reason":"Unregistered"}`, true, ""},
		{"410 with no body", http.StatusGone, "", true, ""},
		{"400 BadDeviceToken", http.StatusBadRequest, `{"reason":"BadDeviceToken"}`, true, ""},
		{"400 DeviceTokenNotForTopic", http.StatusBadRequest, `{"reason":"DeviceTokenNotForTopic"}`, true, ""},
		{"400 Unregistered", http.StatusBadRequest, `{"reason":"Unregistered"}`, true, ""},
		{"400 BadTopic", http.StatusBadRequest, `{"reason":"BadTopic"}`, false, "apns: 400 BadTopic"},
		{"403 expired provider token", http.StatusForbidden, `{"reason":"ExpiredProviderToken"}`, false, "apns: 403 ExpiredProviderToken"},
		{"429", http.StatusTooManyRequests, `{"reason":"TooManyRequests"}`, false, "apns: 429 TooManyRequests"},
		{"500 with a body that is not JSON", http.StatusInternalServerError, "<html>", false, "apns: 500"},
		{"503 with JSON cut short", http.StatusServiceUnavailable, `{"reason":"Shut`, false, "apns: 503"},
		{"400 with a reason of another type", http.StatusBadRequest, `{"reason":410}`, false, "apns: 400"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newFakeAPNs(t)
			a, _ := client(t, f)
			f.answer(c.status, c.body)
			err := a.Send(context.Background(), Message{Token: "t", Topic: "x"})
			if err == nil {
				t.Fatal("Send gave no error")
			}
			if errors.Is(err, ErrGone) != c.gone {
				t.Fatalf("error %q: gone is %v, want %v", err, !c.gone, c.gone)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not say %q", err, c.want)
			}
		})
	}
}

func TestSendFailsOnWhatItCannotSend(t *testing.T) {
	t.Parallel()
	f := newFakeAPNs(t)
	a, _ := client(t, f)
	if err := a.Send(context.Background(), Message{Token: "t", Topic: "x", Payload: make(chan int)}); err == nil {
		t.Error("a payload that is not JSON was sent")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Send(ctx, Message{Token: "t", Topic: "x"}); !errors.Is(err, context.Canceled) {
		t.Errorf("with a cancelled context: %v, want context.Canceled", err)
	}
	f.srv.Close()
	if err := a.Send(context.Background(), Message{Token: "t", Topic: "x"}); err == nil || errors.Is(err, ErrGone) {
		t.Errorf("with APNs down: %v, want an error that is not ErrGone", err)
	}
}
