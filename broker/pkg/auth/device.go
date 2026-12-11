package auth

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"example.com/app/shared/db/gen/store"
)

// A native app confirms (step-up) with a device key where it cannot use passkeys for the broker's host: Apple checks
// an app's passkey association from the public internet, so a broker reachable only on a private network never
// passes it. The key is P-256, made and kept in the device's secure hardware, and every signature takes Face ID,
// Touch ID or the device passcode. A session enrolls one key, once; nothing can replace it, so a copied session
// cookie cannot swap in a key of its own after the app enrolled. Signing a fresh challenge with it counts as the
// passkey step-up for that session for two minutes.

type deviceChallenge struct {
	nonce   []byte
	expires time.Time
}

// DeviceMessage is what the device signs (ECDSA, SHA-256, DER): bound to this use, this broker and one challenge.
func DeviceMessage(rpID, challenge string) []byte {
	return []byte("app-stepup-v1\n" + rpID + "\n" + challenge)
}

func parseDeviceKey(s string) (*ecdsa.PublicKey, []byte, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) != 65 {
		return nil, nil, false
	}
	k, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), raw)
	if err != nil {
		return nil, nil, false
	}
	return k, raw, true
}

// deviceEnroll stores the session's device key (X9.63 uncompressed P-256, base64url). Sending the same key again is
// fine; a different one is refused.
func (a *Auth) deviceEnroll(w http.ResponseWriter, r *http.Request) {
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	var req struct {
		PublicKey string `json:"publicKey"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	_, raw, ok := parseDeviceKey(req.PublicKey)
	if !ok {
		http.Error(w, "not a P-256 public key", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	n, err := a.q.SetSessionDeviceKey(ctx, store.SetSessionDeviceKeyParams{TokenHash: id.Session, DeviceKey: raw})
	if err != nil {
		httpErr(w, err)
		return
	}
	if n == 0 {
		if have, err := a.q.GetSessionDeviceKey(ctx, id.Session); err != nil || !bytes.Equal(have, raw) {
			http.Error(w, "this session already has a device key", http.StatusConflict)
			return
		}
	}
	writeJSON(w, map[string]any{"ok": true})
}

// deviceBegin hands the session a challenge for its device key (two minutes, one at a time).
func (a *Auth) deviceBegin(w http.ResponseWriter, r *http.Request) {
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	if key, err := a.q.GetSessionDeviceKey(r.Context(), id.Session); err != nil || len(key) == 0 {
		http.Error(w, "no device key", http.StatusConflict)
		return
	}
	nonce := make([]byte, 32)
	_, _ = rand.Read(nonce)
	now := time.Now()
	a.mu.Lock()
	for k, v := range a.deviceChallenges {
		if now.After(v.expires) {
			delete(a.deviceChallenges, k)
		}
	}
	a.deviceChallenges[string(id.Session)] = deviceChallenge{nonce: nonce, expires: now.Add(2 * time.Minute)}
	a.mu.Unlock()
	writeJSON(w, map[string]any{"challenge": base64.RawURLEncoding.EncodeToString(nonce), "rpId": a.cfg.RPID})
}

// deviceFinish checks the signature over the challenge and marks the session stepped up.
func (a *Auth) deviceFinish(w http.ResponseWriter, r *http.Request) {
	id, ok := a.Check(r)
	if !ok {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	var req struct {
		Signature string `json:"signature"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	a.mu.Lock()
	c, have := a.deviceChallenges[string(id.Session)]
	delete(a.deviceChallenges, string(id.Session))
	a.mu.Unlock()
	if !have || time.Now().After(c.expires) {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	raw, err := a.q.GetSessionDeviceKey(r.Context(), id.Session)
	if err != nil || len(raw) == 0 {
		http.Error(w, "no device key", http.StatusConflict)
		return
	}
	key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), raw)
	sig, sigErr := base64.RawURLEncoding.DecodeString(req.Signature)
	digest := sha256.Sum256(DeviceMessage(a.cfg.RPID, base64.RawURLEncoding.EncodeToString(c.nonce)))
	if err != nil || sigErr != nil || !ecdsa.VerifyASN1(key, digest[:], sig) {
		a.heard(r, id.UserID, ActRefused, "device", "device key not accepted")
		http.Error(w, "device key not accepted", http.StatusUnauthorized)
		return
	}
	_ = a.q.SetSessionStepUp(r.Context(), id.Session)
	a.heard(r, id.UserID, ActStepUp, "device", "")
	writeJSON(w, map[string]any{"ok": true})
}
