//go:build integration

package auth

import (
	"net/http"
	"testing"
)

func TestAnOwnerWithNoPasskeyTakesRecoveryCodesOnce(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	session := l.session(t, uid, true)
	if st := l.state(t, session); st["passkeys"] != float64(0) || st["recoveryCodes"] != float64(0) {
		t.Fatalf("state = %v", st)
	}

	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recovery/new", nil), http.StatusUnauthorized)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recovery/new", nil, l.session(t, uid, false)), http.StatusUnauthorized)

	rec := call(t, l.h, http.MethodPost, "/v1/auth/recovery/new", nil, session)
	wantStatus(t, rec, http.StatusOK)
	codes, _ := decodeBody(t, rec)["recoveryCodes"].([]any)
	if len(codes) != 8 || l.count(t, "SELECT count(*) FROM recovery_codes WHERE user_id = $1", uid) != 8 {
		t.Fatalf("recovery codes = %v", codes)
	}
	if st := l.state(t, session); st["recoveryCodes"] != float64(8) {
		t.Fatalf("state = %v", st)
	}
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recovery/new", nil, session), http.StatusConflict)

	// The first passkey keeps the codes already given and makes no more.
	reg := l.register(t, newPasskey(t), registerReq{}, session)
	wantStatus(t, reg, http.StatusOK)
	if more, _ := decodeBody(t, reg)["recoveryCodes"].([]any); len(more) != 0 {
		t.Fatalf("a passkey after recovery codes made more: %v", more)
	}
	if n := l.count(t, "SELECT count(*) FROM recovery_codes WHERE user_id = $1", uid); n != 8 {
		t.Fatalf("recovery codes stored = %d", n)
	}
}

func TestAnOwnerWithAPasskeyIsRefusedMoreRecoveryCodes(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	_, session, codes := l.owner(t)
	if len(codes) != 8 {
		t.Fatalf("codes = %v", codes)
	}
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recovery/new", nil, session), http.StatusConflict)
	if n := l.count(t, "SELECT count(*) FROM recovery_codes"); n != 8 {
		t.Fatalf("recovery codes stored = %d", n)
	}
}
