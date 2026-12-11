package auth

import (
	"encoding/json"
	"net/http"

	"github.com/go-webauthn/webauthn/webauthn"

	"example.com/app/shared/db/gen/store"
)

func (a *Auth) stepUpBegin(w http.ResponseWriter, r *http.Request) {
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	u, err := a.loadUser(r.Context(), id.UserID)
	if err != nil {
		httpErr(w, err)
		return
	}
	if len(u.creds) == 0 {
		writeJSON(w, map[string]any{"none": true})
		return
	}
	opts, data, err := a.wa.BeginLogin(u, webauthn.WithUserVerification("required"))
	if err != nil {
		httpErr(w, err)
		return
	}
	a.ceremonyCookie(w, a.save(ceremony{data: *data, userID: u.id, stepUp: true}))
	writeJSON(w, opts)
}

func (a *Auth) stepUpFinish(w http.ResponseWriter, r *http.Request) {
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	c, ok := a.take(r)
	if !ok || !c.stepUp || c.userID != id.UserID {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	u, err := a.loadUser(r.Context(), id.UserID)
	if err != nil {
		httpErr(w, err)
		return
	}
	cred, err := a.wa.FinishLogin(u, c.data, r)
	if err != nil {
		a.heard(r, id.UserID, ActRefused, "passkey", "step-up passkey not accepted")
		http.Error(w, "passkey not accepted", http.StatusUnauthorized)
		return
	}
	b, _ := json.Marshal(cred)
	_ = a.q.UpdatePasskey(r.Context(), store.UpdatePasskeyParams{ID: cred.ID, Credential: b})
	_ = a.q.SetSessionStepUp(r.Context(), id.Session)
	a.heard(r, id.UserID, ActStepUp, "passkey", "")
	writeJSON(w, map[string]any{"ok": true})
}
