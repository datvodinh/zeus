package auth

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/db/gen/store"
)

// What OnSignIn hears, as the workspace's audit names it.
const (
	ActSignIn      = "auth.sign_in"
	ActFirstFactor = "auth.first_factor"
	ActKeyAdded    = "auth.passkey_added"
	ActRefused     = "auth.refused"
	ActStepUp      = "auth.step_up"
	ActSignOut     = "auth.sign_out"
)

// SignIn is one step of a known person signing in or out.
type SignIn struct {
	UserID, Action string
	// Method is passkey, email, github, apple, recovery or device; empty for a sign-out.
	Method, Reason, IP, UserAgent string
}

// Detail is the audit row's detail: what this kind of step has.
func (e SignIn) Detail() map[string]string {
	out := map[string]string{"ip": e.IP}
	if e.Method != "" {
		out["method"] = e.Method
	}
	if e.Action != ActStepUp && e.Action != ActSignOut {
		out["user_agent"] = e.UserAgent
	}
	if e.Reason != "" {
		out["reason"] = e.Reason
	}
	return out
}

// heard tells OnSignIn about a step of uid; a try for nobody known is not told, since it has no workspace.
func (a *Auth) heard(r *http.Request, uid, action, method, reason string) {
	if a.OnSignIn == nil || uid == "" {
		return
	}
	a.OnSignIn(r.Context(), SignIn{
		UserID: uid, Action: action, Method: method, Reason: reason,
		IP: clientAddress(r, a.cfg.TrustedProxies), UserAgent: r.UserAgent(),
	})
}

// clientAddress is the connection's address, or the first X-Forwarded-For hop when the connection comes from a
// trusted proxy: anyone else can write that header.
func clientAddress(r *http.Request, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	for _, p := range trusted {
		if !p.Contains(peer.Unmap()) {
			continue
		}
		first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ",")
		if hop, err := netip.ParseAddr(strings.TrimSpace(first)); err == nil {
			return hop.String()
		}
		break
	}
	return peer.String()
}

// emailRefused tells OnSignIn about a wrong or expired code for an address someone holds.
func (a *Auth) emailRefused(r *http.Request, email, reason string) {
	if u, err := a.q.UserByEmail(r.Context(), email); err == nil {
		a.heard(r, u.ID, ActRefused, "email", reason)
	}
}

// sessionLife is how long a session lasts without use, the longest a browser keeps a cookie. Opening an app renews it.
const sessionLife = 400 * 24 * time.Hour

// renewEvery keeps an app that opens often from writing its session each time.
const renewEvery = 24 * time.Hour

// renew gives a session that is in use its whole life again. It is no reason to fail a request when it cannot.
func (a *Auth) renew(w http.ResponseWriter, r *http.Request, session []byte) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return
	}
	exp := time.Now().Add(sessionLife)
	n, err := a.q.RenewWebSession(r.Context(), store.RenewWebSessionParams{
		TokenHash: session, ExpiresAt: pgtype.Timestamptz{Time: exp, Valid: true},
		Before: pgtype.Timestamptz{Time: exp.Add(-renewEvery), Valid: true},
	})
	if err == nil && n > 0 {
		a.keepSession(w, c.Value, exp)
	}
}

// keepSession sets the cookie of a session until exp.
func (a *Auth) keepSession(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: token, Path: "/", Expires: exp, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
}

func (a *Auth) startSession(w http.ResponseWriter, r *http.Request, uid, method string) error {
	return a.startSessionMFA(w, r, uid, method, true)
}

// startSessionMFA starts a session; with mfaOK false it only lets the passkey step finish it.
func (a *Auth) startSessionMFA(w http.ResponseWriter, r *http.Request, uid, method string, mfaOK bool) error {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	tok := base64.RawURLEncoding.EncodeToString(b)
	exp := time.Now().Add(sessionLife)
	if !mfaOK {
		exp = time.Now().Add(10 * time.Minute)
	}
	if err := a.q.CreateWebSessionMFA(r.Context(), store.CreateWebSessionMFAParams{
		TokenHash: hashToken(tok), UserID: uid, ExpiresAt: pgtype.Timestamptz{Time: exp, Valid: true}, MfaOk: mfaOK,
	}); err != nil {
		return err
	}
	a.keepSession(w, tok, exp)
	action := ActSignIn
	if !mfaOK {
		action = ActFirstFactor
	}
	a.heard(r, uid, action, method, "")
	return nil
}
