package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/ids"
)

type oauthState struct {
	provider string
	setup    string
	connect  bool
	// userID is the signed-in owner who links the account, "" for a sign-in; stepped is whether they confirmed first.
	userID  string
	stepped bool
	// native is the app's URL scheme when an app started the sign-in in a browser sheet.
	native  string
	expires time.Time
}

// ---------- shared ----------

// finishSignIn starts a session for a user who passed a first factor. With a passkey on the account the session
// waits for it; the very first owner needs the setup token.
func (a *Auth) finishSignIn(w http.ResponseWriter, r *http.Request, uid, method string) (needPasskey bool, err error) {
	n, err := a.q.CountPasskeys(r.Context(), uid)
	if err != nil {
		return false, err
	}
	return n > 0, a.startSessionMFA(w, r, uid, method, n == 0)
}

// enteredCookie marks a browser sheet that opened an app's session with a ticket.
const enteredCookie = "app_entered"

// notConfirmed refuses to link an account to a session that did not confirm: whoever holds a stolen one could
// otherwise link their own account and keep the way in.
const notConfirmed = "confirm it's you, then connect again"

// linking makes st a link of an account to the signed-in owner, when that is what the browser asked for. An app's
// sign-in runs in the person's own browser, which may be signed in to this broker too: it is a link only when the
// app entered with its session.
func (a *Auth) linking(r *http.Request, st *oauthState) {
	id, ok := a.Check(r)
	if _, err := r.Cookie(enteredCookie); !ok || st.native != "" && err != nil {
		return
	}
	st.userID, st.stepped = id.UserID, a.SteppedUp(r.Context(), id)
}

// claim is the workspace a setup token claims, when it is one nobody signs in to yet.
func (a *Auth) claim(ctx context.Context, token string) (string, bool) {
	token = strings.TrimSpace(token)
	if token == "" || a.cfg.Claim == nil {
		return "", false
	}
	return a.cfg.Claim(ctx, token)
}

// unclaimed is whether nobody signs in to a workspace yet.
func (a *Auth) unclaimed(ctx context.Context, workspace string) bool {
	_, err := a.q.WorkspaceOwner(ctx, workspace)
	return workspace != "" && errors.Is(err, pgx.ErrNoRows)
}

func (a *Auth) ownerCount(ctx context.Context) int64 {
	n, _ := a.q.CountUsers(ctx)
	return n
}

func text(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

func ptext(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// ---------- email code ----------

func (a *Auth) newState(st oauthState) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.oauth {
		if now.After(v.expires) {
			delete(a.oauth, k)
		}
	}
	id := ids.Token(20)
	st.expires = now.Add(10 * time.Minute)
	a.oauth[id] = st
	return id
}

func (a *Auth) takeState(r *http.Request, id, provider string) (oauthState, bool) {
	ck, err := r.Cookie("app_oauth")
	if err != nil || subtle.ConstantTimeCompare([]byte(ck.Value), []byte(id)) != 1 {
		return oauthState{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st, ok := a.oauth[id]
	delete(a.oauth, id)
	return st, ok && st.provider == provider && time.Now().Before(st.expires)
}

func (a *Auth) stateCookie(w http.ResponseWriter, id string, sameSite http.SameSite) {
	http.SetCookie(w, &http.Cookie{Name: "app_oauth", Value: id, Path: "/v1/auth/", MaxAge: 600, HttpOnly: true, Secure: a.secure, SameSite: sameSite})
}

// back sends the browser to the app with a result in the fragment (never a token).
func (a *Auth) back(w http.ResponseWriter, r *http.Request, result string) {
	http.Redirect(w, r, strings.TrimRight(a.cfg.PublicURL, "/")+"/#auth="+url.QueryEscape(result), http.StatusSeeOther)
}

func (a *Auth) redirectURI(provider string) string {
	return strings.TrimRight(a.cfg.PublicURL, "/") + "/v1/auth/" + provider + "/callback"
}

// ---------- GitHub ----------
