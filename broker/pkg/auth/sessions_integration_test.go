//go:build integration

package auth

import (
	"net/http"
	"testing"
)

func TestAnOwnerWithoutAPasskeyNeedsNoStepUp(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Grace", "grace@example.com", testWorkspace)
	session := l.session(t, uid, true)
	id, _ := l.identity(t, session)
	if !l.a.SteppedUp(t.Context(), id) {
		t.Fatal("an owner with no passkey cannot approve anything")
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/begin", nil, session)
	wantStatus(t, rec, http.StatusOK)
	if out := decodeBody(t, rec); out["none"] != true || out["publicKey"] != nil {
		t.Fatalf("stepup/begin = %v, want none", out)
	}
	if setCookie(t, rec, "app_ceremony") != nil {
		t.Fatal("a step-up with nothing to confirm started a ceremony")
	}
}

func TestStepUpFinishRefusals(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, session, _ := l.owner(t)
	id, _ := l.identity(t, session)
	grace := l.addUser(t, "Grace", "", "ws_second")
	graceSession := l.session(t, grace, true)

	t.Run("no ceremony", func(t *testing.T) {
		wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", `{}`, session), http.StatusBadRequest, "start again")
	})
	t.Run("a sign-in ceremony", func(t *testing.T) {
		opts, ceremony := l.begin(t, "/v1/auth/login/begin", nil)
		rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), session, ceremony)
		wantRefusal(t, rec, http.StatusBadRequest, "start again")
	})
	t.Run("a ceremony another owner started", func(t *testing.T) {
		opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
		rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), graceSession, ceremony)
		wantRefusal(t, rec, http.StatusBadRequest, "start again")
	})
	t.Run("another key", func(t *testing.T) {
		impostor := newPasskey(t)
		impostor.id, impostor.userID = pk.id, pk.userID
		opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
		rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", impostor.assertion(t, opts), session, ceremony)
		wantRefusal(t, rec, http.StatusUnauthorized, "passkey not accepted")
	})
	t.Run("a malformed body", func(t *testing.T) {
		_, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
		rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", `{"id":`, session, ceremony)
		wantRefusal(t, rec, http.StatusUnauthorized, "passkey not accepted")
	})
	t.Run("a session owing its passkey", func(t *testing.T) {
		partial := l.session(t, pk.userID, false)
		wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/begin", nil, partial), http.StatusUnauthorized, "sign in first")
		wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", `{}`, partial), http.StatusUnauthorized, "sign in first")
	})
	if l.a.SteppedUp(t.Context(), id) {
		t.Fatal("a refused step-up stepped the session up")
	}
}
