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
func (a *Auth) issueRecoveryCodes(ctx context.Context, userID string) []string {
	codes := make([]string, 0, recoveryCount)
	for range recoveryCount {
		code := ids.Token(10)
		code = code[:4] + "-" + code[4:8] + "-" + code[8:12]
		codes = append(codes, code)
		_ = a.q.AddRecoveryCode(ctx, store.AddRecoveryCodeParams{UserID: userID, CodeHash: hashToken(code)})
	}
	return codes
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
	writeJSON(w, map[string]any{"ok": true, "recoveryCodes": a.issueRecoveryCodes(ctx, id.UserID)})
}
