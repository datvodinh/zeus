package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/who"
)

// Identity is the signed-in user.
type Identity = who.Identity

type ctxKey struct{}

// FromContext returns the identity set by Require.
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)
	return id, ok
}

// Check reads the session cookie.
func (a *Auth) Check(r *http.Request) (Identity, bool) {
	id, err := a.whose(r)
	return id, err == nil
}

// errSignedOut: a request is from nobody who is signed in.
var errSignedOut = errors.New("sign in first")

// whose is who a request is from. An error other than errSignedOut says that nobody can tell now.
func (a *Auth) whose(r *http.Request) (Identity, error) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return Identity{}, errSignedOut
	}
	h := hashToken(c.Value)
	row, err := a.q.GetWebSessionFull(r.Context(), h)
	switch {
	case errors.Is(err, pgx.ErrNoRows) || err == nil && !row.MfaOk:
		return Identity{}, errSignedOut
	case err != nil:
		return Identity{}, err
	}
	return Identity{UserID: row.UserID, Name: row.Name, Workspace: row.WorkspaceID, Session: h}, nil
}

// notNow answers when the database does not: an app that hears that nobody is signed in shows the sign-in page.
func notNow(w http.ResponseWriter) {
	http.Error(w, "the server's database does not answer", http.StatusServiceUnavailable)
}

// partial is a session that passed its first factor and still needs the passkey.
func (a *Auth) partial(r *http.Request) (string, []byte, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return "", nil, false
	}
	h := hashToken(c.Value)
	row, err := a.q.GetWebSessionFull(r.Context(), h)
	if err != nil || row.MfaOk {
		return "", nil, false
	}
	return row.UserID, h, true
}

// SteppedUp says the session confirmed with a passkey in the last two minutes, or the owner has no passkey yet.
func (a *Auth) SteppedUp(ctx context.Context, id Identity) bool {
	if n, err := a.q.CountPasskeys(ctx, id.UserID); err == nil && n == 0 {
		return true
	}
	row, err := a.q.GetWebSessionFull(ctx, id.Session)
	return err == nil && row.StepupAt.Valid && time.Since(row.StepupAt.Time) < 2*time.Minute
}

// Require wraps a handler so only a signed-in member reaches it.
func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := a.whose(r)
		switch {
		case errors.Is(err, errSignedOut):
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		case err != nil:
			notNow(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}
