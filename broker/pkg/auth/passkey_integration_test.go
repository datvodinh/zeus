//go:build integration

package auth

import (
	"net/http"
	"strings"
	"testing"
)

func TestAWorkspaceClaimedDuringACeremonyIsNotClaimedTwice(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	late := newPasskey(t)
	opts, ceremony := l.begin(t, "/v1/auth/register/begin", registerReq{Name: "Eve", SetupToken: testSetupToken})
	l.owner(t)

	rec := call(t, l.h, http.MethodPost, "/v1/auth/register/finish", late.attestation(t, opts), ceremony)
	wantRefusal(t, rec, http.StatusForbidden, "this workspace already has an owner")
	if n := l.count(t, "SELECT count(*) FROM users"); n != 1 {
		t.Fatalf("%d users, want only the first owner", n)
	}
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("the refused owner got a session")
	}
}

func TestRegisterFinishRefusesAnAttestationThatDoesNotMatchTheCeremony(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	forge := map[string]func(pk *passkey, opts, att map[string]any){
		"another origin":        func(pk *passkey, _, _ map[string]any) { pk.origin = "https://evil.example" },
		"another relying party": func(pk *passkey, _, _ map[string]any) { pk.rpID = "evil.example" },
		"another challenge":     func(_ *passkey, opts, _ map[string]any) { opts["challenge"] = b64([]byte("not the challenge issued")) },
		"no response":           func(_ *passkey, _, att map[string]any) { delete(att, "response") },
		"truncated attestation": func(_ *passkey, _, att map[string]any) {
			r := att["response"].(map[string]any)
			r["attestationObject"] = r["attestationObject"].(string)[:40]
		},
		"id that is not the credential's": func(_ *passkey, _, att map[string]any) { att["id"] = b64([]byte("another id")) },
	}
	for name, edit := range forge {
		t.Run(name, func(t *testing.T) {
			pk := newPasskey(t)
			opts, ceremony := l.begin(t, "/v1/auth/register/begin", registerReq{SetupToken: testSetupToken})
			var att map[string]any
			if name == "no response" || name == "truncated attestation" || name == "id that is not the credential's" {
				att = pk.attestation(t, opts)
				edit(pk, opts, att)
			} else {
				edit(pk, opts, nil)
				att = pk.attestation(t, opts)
			}
			rec := call(t, l.h, http.MethodPost, "/v1/auth/register/finish", att, ceremony)
			wantStatus(t, rec, http.StatusBadRequest)
			if !strings.HasPrefix(rec.Body.String(), "passkey not accepted: ") {
				t.Fatalf("reason = %q", rec.Body.String())
			}
		})
	}
	for name, body := range map[string]string{"empty body": "", "not json": "<xml/>", "truncated json": `{"id":"abc","response":{`} {
		t.Run(name, func(t *testing.T) {
			_, ceremony := l.begin(t, "/v1/auth/register/begin", registerReq{SetupToken: testSetupToken})
			rec := call(t, l.h, http.MethodPost, "/v1/auth/register/finish", body, ceremony)
			wantStatus(t, rec, http.StatusBadRequest)
		})
	}
	if n := l.count(t, "SELECT (SELECT count(*) FROM users) + (SELECT count(*) FROM passkeys) + (SELECT count(*) FROM web_sessions)"); n != 0 {
		t.Fatalf("refused registrations left %d rows behind", n)
	}
}

func TestARegistrationCeremonyFinishesOnce(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk := newPasskey(t)
	opts, ceremony := l.begin(t, "/v1/auth/register/begin", registerReq{SetupToken: testSetupToken})
	att := pk.attestation(t, opts)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/register/finish", att, ceremony), http.StatusOK)
	wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/register/finish", att, ceremony), http.StatusBadRequest, "start again")
}

func TestLoginFinishRefusesAnAssertionItCannotVerify(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, _, _ := l.owner(t)
	stranger := newPasskey(t)
	stranger.userID = pk.userID
	impostor := newPasskey(t)
	impostor.id, impostor.userID = pk.id, pk.userID
	phished := *pk
	phished.origin = "https://evil.example"
	unknownUser := *pk
	unknownUser.userID = "u_nobody"

	cases := map[string]*passkey{
		"a credential the owner never registered": stranger,
		"the owner's credential id, another key":  impostor,
		"signed for another origin":               &phished,
		"a user handle nobody has":                &unknownUser,
	}
	for name, with := range cases {
		t.Run(name, func(t *testing.T) {
			rec := l.login(t, with)
			wantRefusal(t, rec, http.StatusUnauthorized, "passkey not recognized")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused sign-in got a session")
			}
		})
	}
	t.Run("an assertion replayed on a new ceremony", func(t *testing.T) {
		opts, ceremony := l.begin(t, "/v1/auth/login/begin", nil)
		answer := pk.assertion(t, opts)
		wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/login/finish", answer, ceremony), http.StatusOK)
		wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/login/finish", answer, ceremony), http.StatusBadRequest, "start again")
		_, next := l.begin(t, "/v1/auth/login/begin", nil)
		wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/login/finish", answer, next), http.StatusUnauthorized, "passkey not recognized")
	})
	t.Run("a malformed body", func(t *testing.T) {
		for _, body := range []string{"", "{", `{"id":"x","rawId":"x","type":"public-key","response":{"clientDataJSON":"!!"}}`} {
			_, ceremony := l.begin(t, "/v1/auth/login/begin", nil)
			wantRefusal(t, call(t, l.h, http.MethodPost, "/v1/auth/login/finish", body, ceremony), http.StatusUnauthorized, "passkey not recognized")
		}
	})
	if n := l.count(t, "SELECT count(*) FROM web_sessions"); n != 2 {
		t.Fatalf("%d sessions, want the owner's first and the one good sign-in", n)
	}
}

func TestAPasskeyFinishesASessionThatPassedItsFirstFactor(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, _, _ := l.owner(t)
	partial := l.session(t, pk.userID, false)
	if _, ok := l.identity(t, partial); ok {
		t.Fatal("a session still owing its passkey is signed in")
	}
	st := l.state(t, partial)
	if st["signedIn"] != false || st["needPasskey"] != true {
		t.Fatalf("state = %v, want needPasskey", st)
	}

	rec := l.login(t, pk, partial)
	wantStatus(t, rec, http.StatusOK)
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("the passkey step replaced the session instead of finishing it")
	}
	if id, ok := l.identity(t, partial); !ok || id.UserID != pk.userID {
		t.Fatalf("identity = %+v, %v; want the same session signed in", id, ok)
	}
}

func TestAnotherPersonsPasskeyDoesNotFinishSomeoneElsesSession(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	pk, _, _ := l.owner(t)
	other := l.addUser(t, "Grace", "grace@example.com", "ws_second")
	partial := l.session(t, other, false)

	rec := l.login(t, pk, partial)
	wantStatus(t, rec, http.StatusOK)
	if _, ok := l.identity(t, partial); ok {
		t.Fatal("Ada's passkey finished Grace's session")
	}
	mine := setCookie(t, rec, CookieName)
	if id, ok := l.identity(t, mine); !ok || id.UserID != pk.userID {
		t.Fatalf("identity = %+v, %v; want Ada's own new session", id, ok)
	}
}

func TestTheFirstPasskeyOfAnOwnerWhoSignedUpAnotherWayComesWithRecoveryCodes(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Grace", "grace@example.com", testWorkspace)
	session := l.session(t, uid, true)
	pk := newPasskey(t)
	rec := l.register(t, pk, nil, session)
	wantStatus(t, rec, http.StatusOK)
	codes, _ := decodeBody(t, rec)["recoveryCodes"].([]any)
	if len(codes) != 8 || pk.userID != uid {
		t.Fatalf("recovery codes = %v for %q, want eight for %q", codes, pk.userID, uid)
	}
}

func TestAddingAPasskeyKeepsTheSessionSoItsStepUpCountsAtOnce(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	in := l.session(t, uid, true)
	before, _ := l.identity(t, in)
	pk := newPasskey(t)
	rec := l.register(t, pk, registerReq{Name: "Laptop"}, in)
	wantStatus(t, rec, http.StatusOK)
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("a new session started: an app that is open still speaks with the old one")
	}
	if l.a.SteppedUp(t.Context(), before) {
		t.Fatal("stepped up before the passkey confirmed")
	}
	opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, in)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), in, ceremony), http.StatusOK)
	if !l.a.SteppedUp(t.Context(), before) {
		t.Fatal("the open app's session is not stepped up after its passkey confirmed")
	}
}
