//go:build integration

package auth

import (
	"bytes"
	"net/http"
	"testing"
	"time"
)

func TestCheckAcceptsOnlyALiveFullySignedInSession(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	full := l.session(t, uid, true)
	partial := l.session(t, uid, false)
	expired := l.session(t, uid, true)
	l.exec(t, "UPDATE web_sessions SET expires_at = now() - interval '1 second' WHERE token_hash = $1", hashToken(expired.Value))

	id, ok := l.identity(t, full)
	if !ok || id.UserID != uid || id.Name != "Ada" || id.Workspace != testWorkspace || !bytes.Equal(id.Session, hashToken(full.Value)) {
		t.Fatalf("identity = %+v, %v", id, ok)
	}
	for name, c := range map[string]*http.Cookie{
		"owing its passkey":  partial,
		"expired":            expired,
		"the hash as cookie": {Name: CookieName, Value: string(hashToken(full.Value))},
		"a prefix":           {Name: CookieName, Value: full.Value[:len(full.Value)-1]},
	} {
		if id, ok := l.identity(t, c); ok {
			t.Errorf("a session %s signed in as %+v", name, id)
		}
	}
}

func TestSessionsLastThirtyDaysAndTenMinutesWhileOwingThePasskey(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "", testWorkspace)
	for _, tc := range []struct {
		mfa  bool
		want time.Duration
	}{{true, 30 * 24 * time.Hour}, {false, 10 * time.Minute}} {
		c := l.session(t, uid, tc.mfa)
		if d := time.Until(c.Expires); d < tc.want-time.Minute || d > tc.want+time.Minute {
			t.Errorf("mfa %v: the cookie lasts %v, want %v", tc.mfa, d, tc.want)
		}
		var stored time.Time
		if err := l.pool.QueryRow(t.Context(), "SELECT expires_at FROM web_sessions WHERE token_hash = $1", hashToken(c.Value)).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if d := time.Until(stored); d < tc.want-time.Minute || d > tc.want+time.Minute {
			t.Errorf("mfa %v: the stored session lasts %v, want %v", tc.mfa, d, tc.want)
		}
	}
}

func TestRequireHandsTheIdentityToTheHandler(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "", testWorkspace)
	var got Identity
	var had bool
	h := l.a.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, had = FromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	wantStatus(t, call(t, h, http.MethodGet, "/x", nil, l.session(t, uid, true)), http.StatusNoContent)
	if !had || got.UserID != uid || got.Workspace != testWorkspace {
		t.Fatalf("FromContext = %+v, %v", got, had)
	}
	had = false
	wantRefusal(t, call(t, h, http.MethodGet, "/x", nil, l.session(t, uid, false)), http.StatusUnauthorized, "sign in first")
	if had {
		t.Fatal("the handler ran for a session owing its passkey")
	}
}

func TestLogoutEndsOnlyThatSessionAndTellsTheBroker(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "", testWorkspace)
	var signedOut []string
	l.a.OnSignOut = func(userID string) { signedOut = append(signedOut, userID) }
	phone, laptop := l.session(t, uid, true), l.session(t, uid, true)

	rec := call(t, l.h, http.MethodPost, "/v1/auth/logout", nil, phone)
	wantStatus(t, rec, http.StatusOK)
	if c := setCookie(t, rec, CookieName); c == nil || c.Value != "" || c.MaxAge >= 0 {
		t.Fatalf("session cookie = %+v, want it cleared", c)
	}
	if _, ok := l.identity(t, phone); ok {
		t.Fatal("the session still signs in after logout")
	}
	if _, ok := l.identity(t, laptop); !ok {
		t.Fatal("logout ended the owner's other session too")
	}
	if len(signedOut) != 1 || signedOut[0] != uid {
		t.Fatalf("OnSignOut heard %q, want %q once", signedOut, uid)
	}
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/logout", nil, phone), http.StatusOK)
	if len(signedOut) != 1 {
		t.Fatalf("OnSignOut heard a session that was already gone: %q", signedOut)
	}
}

func TestStateShowsWhatTheSignedInOwnerHasLinked(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	l.exec(t, "UPDATE users SET github_id = '7', github_login = 'ada-gh', apple_sub = 'apple-1' WHERE id = $1", uid)
	st := l.state(t, l.session(t, uid, true))
	want := map[string]any{
		"setup": false, "signedIn": true, "name": "Ada", "passkeys": float64(0), "deviceKey": false,
		"email": "ada@example.com", "github": "ada-gh", "apple": true,
	}
	for k, v := range want {
		if st[k] != v {
			t.Errorf("state[%q] = %v, want %v", k, st[k], v)
		}
	}
	if _, has := st["needPasskey"]; has {
		t.Errorf("state = %v, want no needPasskey", st)
	}
	signedOut := l.state(t)
	for _, k := range []string{"passkeys", "email", "github", "apple", "deviceKey"} {
		if _, has := signedOut[k]; has {
			t.Errorf("a signed-out state carries %q", k)
		}
	}
}

func TestSteppedUpNeedsAPasskeyConfirmationInTheLastTwoMinutes(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, session, _ := l.owner(t)
	id, _ := l.identity(t, session)
	if l.a.SteppedUp(t.Context(), id) {
		t.Fatal("a session that never confirmed is stepped up")
	}

	opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
	if opts["userVerification"] != "required" {
		t.Fatalf("userVerification = %v, want required", opts["userVerification"])
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), session, ceremony)
	wantStatus(t, rec, http.StatusOK)
	if decodeBody(t, rec)["ok"] != true {
		t.Fatalf("stepup/finish = %s", rec.Body.String())
	}
	if !l.a.SteppedUp(t.Context(), id) {
		t.Fatal("the session is not stepped up after the passkey confirmed")
	}
	other, _ := l.identity(t, l.session(t, pk.userID, true))
	if l.a.SteppedUp(t.Context(), other) {
		t.Fatal("the owner's other session is stepped up too")
	}

	l.exec(t, "UPDATE web_sessions SET stepup_at = now() - interval '121 seconds' WHERE token_hash = $1", id.Session)
	if l.a.SteppedUp(t.Context(), id) {
		t.Fatal("a confirmation older than two minutes still counts")
	}
}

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
