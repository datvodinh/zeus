package auth

import (
	"context"
	"net/http"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
)

// recoveryCount is how many recovery codes the owner has left.
const recoveryCount = 8

// issueRecoveryCodes makes the owner's recovery codes, stored hashed; the plain codes are shown once.
func (a *Auth) issueRecoveryCodes(ctx context.Context, userID string) ([]string, error) {
	codes, hashes := make([]string, recoveryCount), make([][]byte, recoveryCount)
	for i := range codes {
		code := ids.Token(10)
		codes[i] = code[:4] + "-" + code[4:8] + "-" + code[8:12]
		hashes[i] = hashToken(codes[i])
	}
	return codes, a.q.AddRecoveryCodes(ctx, store.AddRecoveryCodesParams{UserID: userID, CodeHashes: hashes})
}

// unusedRecoveryCodes is how many of the owner's recovery codes are still unused.
func (a *Auth) unusedRecoveryCodes(ctx context.Context, userID string) int32 {
	n, _ := a.q.CountRecoveryCodes(ctx, userID)
	return n
}

// recoveryNew gives an owner with no passkey their recovery codes, the step onboarding offers when this device makes
// no passkey. A passkey brings its own codes, and codes already given are never replaced, so this runs once.
func (a *Auth) recoveryNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	n, err := a.q.CountPasskeys(ctx, id.UserID)
	if err != nil {
		httpErr(w, err)
		return
	}
	if n > 0 {
		http.Error(w, "your recovery codes came with your passkey", http.StatusConflict)
		return
	}
	if a.unusedRecoveryCodes(ctx, id.UserID) > 0 {
		http.Error(w, "you have recovery codes already", http.StatusConflict)
		return
	}
	codes, err := a.issueRecoveryCodes(ctx, id.UserID)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "recoveryCodes": codes})
}

// ownerLinkRefused is the answer to an owner-link token that is wrong, used, replaced or past its ten minutes.
const ownerLinkRefused = "this owner link was used or has expired: run mise run owner-link on the server again"

// recoverBegin is the owner an owner-link token names, nil (with the refusal written) when it names none. The token is
// spent only when the new passkey is made.
func (a *Auth) recoverBegin(w http.ResponseWriter, r *http.Request, token string) *user {
	if a.cfg.Recover == nil {
		http.Error(w, ownerLinkRefused, http.StatusForbidden)
		return nil
	}
	uid, ok := a.cfg.Recover(r.Context(), token, false)
	if !ok {
		http.Error(w, ownerLinkRefused, http.StatusForbidden)
		return nil
	}
	u, err := a.loadUser(r.Context(), uid)
	if err != nil {
		httpErr(w, err)
		return nil
	}
	return u
}

// recoverUse spends a ceremony's owner-link token, if it still names the ceremony's owner.
func (a *Auth) recoverUse(ctx context.Context, c ceremony) bool {
	uid, ok := a.cfg.Recover(ctx, c.recover, true)
	return ok && uid == c.userID
}
