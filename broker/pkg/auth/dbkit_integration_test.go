//go:build integration

package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
)

// live is an Auth on a real, freshly migrated database, with what its mailer was asked to send.
type live struct {
	a    *Auth
	h    http.Handler
	pool *pgxpool.Pool
	mu   sync.Mutex
	// codes is the last sign-in code mailed to each address.
	codes map[string]string
	mails int
}

func newLive(t *testing.T, edit func(*Config)) *live {
	t.Helper()
	l := &live{pool: dbtest.Pool(t), codes: map[string]string{}}
	l.a, l.h = newTestAuth(t, l.pool, func(c *Config) {
		c.Mail = func(to, _, body string) error {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.mails++
			l.codes[to] = body[len("Your sign-in code is "):][:6]
			return nil
		}
		if edit != nil {
			edit(c)
		}
	})
	return l
}

func (l *live) code(t *testing.T, email string) string {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.codes[email]
	if !ok {
		t.Fatalf("no code was mailed to %s", email)
	}
	return c
}

func (l *live) mailed() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.mails
}

// addUser inserts a person who owns workspace and returns their id.
func (l *live) addUser(t *testing.T, name, email, workspace string) string {
	t.Helper()
	id := ids.New("u")
	err := l.a.q.CreateUserWith(t.Context(), store.CreateUserWithParams{ID: id, Name: name, Email: ptext(email), WorkspaceID: workspace})
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	return id
}

// session starts a session for uid the way a finished sign-in does and returns its cookie.
func (l *live) session(t *testing.T, uid string, mfaOK bool) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody)
	if err := l.a.startSessionMFA(rec, req, uid, "test", mfaOK); err != nil {
		t.Fatalf("start session: %v", err)
	}
	return setCookie(t, rec, CookieName)
}

// identity is who a cookie signs in as, through Check.
func (l *live) identity(t *testing.T, c *http.Cookie) (Identity, bool) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	if c != nil {
		req.AddCookie(c)
	}
	return l.a.Check(req)
}

func (l *live) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := l.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (l *live) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := l.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func (l *live) state(t *testing.T, cookies ...*http.Cookie) map[string]any {
	t.Helper()
	rec := call(t, l.h, http.MethodGet, "/v1/auth/state", nil, cookies...)
	wantStatus(t, rec, http.StatusOK)
	return decodeBody(t, rec)
}

// passkey is a software authenticator holding one discoverable ES256 credential.
type passkey struct {
	key    *ecdsa.PrivateKey
	id     []byte
	userID string
	// rpID and origin are what the authenticator and the browser claim; a test changes them to forge a ceremony.
	rpID   string
	origin string
}

func newPasskey(t *testing.T) *passkey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &passkey{key: k, id: id, rpID: testRPID, origin: testOrigin}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func cborBytes(b []byte) []byte {
	if len(b) < 24 {
		return append([]byte{0x40 | byte(len(b))}, b...)
	}
	if len(b) < 256 {
		return append([]byte{0x58, byte(len(b))}, b...)
	}
	return append([]byte{0x59, byte(len(b) >> 8), byte(len(b))}, b...)
}

func cborText(s string) []byte { return append([]byte{0x60 | byte(len(s))}, s...) }

func (p *passkey) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": p.origin, "crossOrigin": false})
	return b
}

func (p *passkey) authData(flags byte, attested []byte) []byte {
	rp := sha256.Sum256([]byte(p.rpID))
	out := append(rp[:], flags, 0, 0, 0, 0)
	return append(out, attested...)
}

// attestation answers the options of register/begin (their publicKey object) the way navigator.credentials.create does.
func (p *passkey) attestation(t *testing.T, publicKey map[string]any) map[string]any {
	t.Helper()
	u, _ := publicKey["user"].(map[string]any)
	handle, err := base64.RawURLEncoding.DecodeString(u["id"].(string))
	if err != nil {
		t.Fatalf("user.id: %v", err)
	}
	p.userID = string(handle)
	x, y := make([]byte, 32), make([]byte, 32)
	raw, err := p.key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	copy(x, raw[1:33])
	copy(y, raw[33:])
	// COSE_Key: kty EC2, alg ES256, crv P-256, x, y.
	cose := []byte{0xa5, 0x01, 0x02, 0x03, 0x26, 0x20, 0x01, 0x21}
	cose = append(cose, cborBytes(x)...)
	cose = append(cose, 0x22)
	cose = append(cose, cborBytes(y)...)
	attested := make([]byte, 16, 18+len(p.id)+len(cose))
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(p.id)))
	attested = append(attested, p.id...)
	attested = append(attested, cose...)
	// Flags: user present, user verified, attested credential data.
	authData := p.authData(0x45, attested)
	obj := []byte{0xa3}
	obj = append(obj, cborText("fmt")...)
	obj = append(obj, cborText("none")...)
	obj = append(obj, cborText("attStmt")...)
	obj = append(obj, 0xa0)
	obj = append(obj, cborText("authData")...)
	obj = append(obj, cborBytes(authData)...)
	return map[string]any{
		"id": b64(p.id), "rawId": b64(p.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64(p.clientData("webauthn.create", publicKey["challenge"].(string))),
			"attestationObject": b64(obj),
			"transports":        []string{"internal"},
		},
	}
}

// assertion answers the options of login/begin or stepup/begin the way navigator.credentials.get does.
func (p *passkey) assertion(t *testing.T, publicKey map[string]any) map[string]any {
	t.Helper()
	clientData := p.clientData("webauthn.get", publicKey["challenge"].(string))
	authData := p.authData(0x05, nil)
	cdHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(append([]byte{}, authData...), cdHash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{
		"id": b64(p.id), "rawId": b64(p.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON": b64(clientData), "authenticatorData": b64(authData),
			"signature": b64(sig), "userHandle": b64([]byte(p.userID)),
		},
	}
}

// begin posts to a begin route and returns the publicKey options and the ceremony cookie.
func (l *live) begin(t *testing.T, path string, body any, cookies ...*http.Cookie) (map[string]any, *http.Cookie) {
	t.Helper()
	rec := call(t, l.h, http.MethodPost, path, body, cookies...)
	wantStatus(t, rec, http.StatusOK)
	pk, ok := decodeBody(t, rec)["publicKey"].(map[string]any)
	c := setCookie(t, rec, "app_ceremony")
	if !ok || c == nil {
		t.Fatalf("%s: no options or no ceremony cookie (%s)", path, rec.Body.String())
	}
	return pk, c
}

// register runs the whole ceremony that makes pk a passkey and returns the finish response.
func (l *live) register(t *testing.T, pk *passkey, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	opts, ceremony := l.begin(t, "/v1/auth/register/begin", body, cookies...)
	return call(t, l.h, http.MethodPost, "/v1/auth/register/finish", pk.attestation(t, opts), append(cookies, ceremony)...)
}

// owner claims testWorkspace with a new passkey and returns it, the session cookie and the recovery codes.
func (l *live) owner(t *testing.T) (*passkey, *http.Cookie, []string) {
	t.Helper()
	pk := newPasskey(t)
	rec := l.register(t, pk, registerReq{Name: "Ada", SetupToken: testSetupToken})
	wantStatus(t, rec, http.StatusOK)
	var out struct {
		OK            bool     `json:"ok"`
		RecoveryCodes []string `json:"recoveryCodes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.OK {
		t.Fatalf("register/finish = %s (%v)", rec.Body.String(), err)
	}
	c := setCookie(t, rec, CookieName)
	if c == nil {
		t.Fatal("register/finish set no session cookie")
	}
	return pk, c, out.RecoveryCodes
}

// login runs a discoverable sign-in with pk and returns the finish response.
func (l *live) login(t *testing.T, pk *passkey, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	opts, ceremony := l.begin(t, "/v1/auth/login/begin", nil)
	return call(t, l.h, http.MethodPost, "/v1/auth/login/finish", pk.assertion(t, opts), append(cookies, ceremony)...)
}
