//go:build integration

package auth

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"testing"
	"time"
)

// deviceChallengeFor asks for a challenge and returns it with the rpId the broker names.
func (l *live) deviceChallengeFor(t *testing.T, session *http.Cookie) (challenge, rpID string) {
	t.Helper()
	rec := call(t, l.h, http.MethodPost, "/v1/auth/device/begin", nil, session)
	wantStatus(t, rec, http.StatusOK)
	out := decodeBody(t, rec)
	challenge, _ = out["challenge"].(string)
	rpID, _ = out["rpId"].(string)
	if raw, err := base64.RawURLEncoding.DecodeString(challenge); err != nil || len(raw) != 32 {
		t.Fatalf("challenge %q is not 32 bytes (%v)", challenge, err)
	}
	return challenge, rpID
}

func signDevice(t *testing.T, k *ecdsa.PrivateKey, rpID, challenge string) string {
	t.Helper()
	digest := sha256.Sum256(DeviceMessage(rpID, challenge))
	sig, err := ecdsa.SignASN1(rand.Reader, k, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(sig)
}

func TestADeviceKeyStepsItsSessionUp(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	_, session, _ := l.owner(t)
	id, _ := l.identity(t, session)
	key, _, pub := newDeviceKey(t)

	rec := call(t, l.h, http.MethodPost, "/v1/auth/device/enroll", map[string]string{"publicKey": pub}, session)
	wantStatus(t, rec, http.StatusOK)
	if decodeBody(t, rec)["ok"] != true || l.state(t, session)["deviceKey"] != true {
		t.Fatalf("enroll = %s, state = %v", rec.Body.String(), l.state(t, session))
	}
	challenge, rpID := l.deviceChallengeFor(t, session)
	if rpID != testRPID {
		t.Fatalf("rpId = %q, want %q", rpID, testRPID)
	}
	if l.a.SteppedUp(t.Context(), id) {
		t.Fatal("asking for a challenge stepped the session up")
	}
	rec = call(t, l.h, http.MethodPost, "/v1/auth/device/finish", map[string]string{"signature": signDevice(t, key, rpID, challenge)}, session)
	wantStatus(t, rec, http.StatusOK)
	if decodeBody(t, rec)["ok"] != true || !l.a.SteppedUp(t.Context(), id) {
		t.Fatalf("finish = %s; the session is not stepped up", rec.Body.String())
	}
}

func TestASessionEnrollsOneDeviceKeyAndNothingReplacesIt(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	_, session, _ := l.owner(t)
	_, raw, pub := newDeviceKey(t)
	_, _, other := newDeviceKey(t)
	enroll := func(key string) int {
		return call(t, l.h, http.MethodPost, "/v1/auth/device/enroll", map[string]string{"publicKey": key}, session).Code
	}
	if got := enroll(pub); got != http.StatusOK {
		t.Fatalf("first enroll = %d", got)
	}
	if got := enroll(pub); got != http.StatusOK {
		t.Fatalf("the same key again = %d, want 200", got)
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/device/enroll", map[string]string{"publicKey": other}, session)
	wantRefusal(t, rec, http.StatusConflict, "this session already has a device key")
	var stored []byte
	if err := l.pool.QueryRow(t.Context(), "SELECT device_key FROM web_sessions WHERE token_hash = $1", hashToken(session.Value)).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, raw) {
		t.Fatal("the refused key replaced the enrolled one")
	}
}

func TestDeviceEnrollRefusesWhatIsNotAP256Key(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	_, session, _ := l.owner(t)
	_, raw, _ := newDeviceKey(t)
	for name, body := range map[string]any{
		"no body":    nil,
		"malformed":  `{"publicKey":"`,
		"wrong type": `{"publicKey":5}`,
		"empty":      map[string]string{"publicKey": ""},
		"truncated":  map[string]string{"publicKey": base64.RawURLEncoding.EncodeToString(raw[:40])},
		"not a key":  map[string]string{"publicKey": base64.RawURLEncoding.EncodeToString(make([]byte, 65))},
	} {
		rec := call(t, l.h, http.MethodPost, "/v1/auth/device/enroll", body, session)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}
	if l.state(t, session)["deviceKey"] != false {
		t.Fatal("a refused key was enrolled")
	}
}

func TestDeviceStepUpRefusals(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, session, _ := l.owner(t)
	id, _ := l.identity(t, session)
	key, _, pub := newDeviceKey(t)
	finish := func(sig string, c *http.Cookie) (int, string) {
		rec := call(t, l.h, http.MethodPost, "/v1/auth/device/finish", map[string]string{"signature": sig}, c)
		return rec.Code, rec.Body.String()
	}

	wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/device/begin", nil, session), http.StatusConflict, "no device key")
	if code, _ := finish("AAAA", session); code != http.StatusBadRequest {
		t.Fatalf("finish before any challenge = %d, want 400", code)
	}
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/device/enroll", map[string]string{"publicKey": pub}, session), http.StatusOK)

	other, _, _ := newDeviceKey(t)
	bad := map[string]func(challenge string) string{
		"another device's key":   func(c string) string { return signDevice(t, other, testRPID, c) },
		"for another broker":     func(c string) string { return signDevice(t, key, "evil.example", c) },
		"over another challenge": func(string) string { return signDevice(t, key, testRPID, "AAAA") },
		"not base64url":          func(string) string { return "!!!" },
		"empty":                  func(string) string { return "" },
		"truncated":              func(c string) string { return signDevice(t, key, testRPID, c)[:20] },
	}
	for name, sign := range bad {
		challenge, _ := l.deviceChallengeFor(t, session)
		if code, body := finish(sign(challenge), session); code != http.StatusUnauthorized {
			t.Errorf("%s: %d %q, want 401", name, code, body)
		}
		if code, _ := finish(signDevice(t, key, testRPID, challenge), session); code != http.StatusBadRequest {
			t.Errorf("%s: the challenge stayed usable after a refused answer (%d)", name, code)
		}
	}

	t.Run("a challenge is answered once", func(t *testing.T) {
		challenge, _ := l.deviceChallengeFor(t, session)
		sig := signDevice(t, key, testRPID, challenge)
		if code, body := finish(sig, session); code != http.StatusOK {
			t.Fatalf("finish = %d %q", code, body)
		}
		if code, _ := finish(sig, session); code != http.StatusBadRequest {
			t.Fatalf("replayed signature = %d, want 400", code)
		}
		l.exec(t, "UPDATE web_sessions SET stepup_at = NULL")
	})
	t.Run("a new challenge replaces the last", func(t *testing.T) {
		first, _ := l.deviceChallengeFor(t, session)
		l.deviceChallengeFor(t, session)
		if code, _ := finish(signDevice(t, key, testRPID, first), session); code != http.StatusUnauthorized {
			t.Fatalf("answer to a replaced challenge = %d, want 401", code)
		}
	})
	t.Run("an expired challenge", func(t *testing.T) {
		challenge, _ := l.deviceChallengeFor(t, session)
		l.a.mu.Lock()
		c := l.a.deviceChallenges[string(id.Session)]
		c.expires = time.Now().Add(-time.Second)
		l.a.deviceChallenges[string(id.Session)] = c
		l.a.mu.Unlock()
		if code, _ := finish(signDevice(t, key, testRPID, challenge), session); code != http.StatusBadRequest {
			t.Fatalf("answer to an expired challenge = %d, want 400", code)
		}
	})
	t.Run("another session's challenge", func(t *testing.T) {
		laptop := l.session(t, pk.userID, true)
		challenge, _ := l.deviceChallengeFor(t, session)
		if code, _ := finish(signDevice(t, key, testRPID, challenge), laptop); code != http.StatusBadRequest {
			t.Fatalf("a session without a challenge finished one = %d, want 400", code)
		}
	})
	if l.a.SteppedUp(t.Context(), id) {
		t.Fatal("a refused device step-up stepped the session up")
	}
}
