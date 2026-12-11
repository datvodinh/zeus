package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
)

type emailReq struct {
	Email      string `json:"email"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	SetupToken string `json:"setupToken"`
}

func validEmail(e string) bool {
	at := strings.LastIndex(e, "@")
	return at > 0 && at < len(e)-3 && strings.Contains(e[at:], ".") && !strings.ContainsAny(e, " \t\r\n<>")
}

// emailOn says whether codes can reach anyone: through SMTP, or the outbox file the operator turned on.
func (a *Auth) emailOn() bool { return a.cfg.Mail != nil || a.cfg.MailOutbox != "" }

// emailOff refuses an email sign-in on a broker with no mail, before anything is read or written.
func (a *Auth) emailOff(w http.ResponseWriter) bool {
	if a.emailOn() {
		return false
	}
	http.Error(w, "email sign-in is not set up on this broker: sign in with your passkey", http.StatusNotFound)
	return true
}

// emailStart sends a six-digit code. It answers the same whether or not the address belongs to the owner.
func (a *Auth) emailStart(w http.ResponseWriter, r *http.Request) {
	if a.emailOff(w) {
		return
	}
	var req emailReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) {
		http.Error(w, "enter an email address", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	send := false
	if _, err := a.q.UserByEmail(ctx, email); err == nil {
		send = true
	} else if ws, ok := a.claim(ctx, req.SetupToken); ok {
		// The address is new and the link claims a workspace: the code's finish makes its owner.
		send = true
		a.mu.Lock()
		a.claimed[email] = ws
		a.mu.Unlock()
	} else if a.ownerCount(ctx) == 0 {
		http.Error(w, "open the setup link the broker printed to claim this workspace", http.StatusForbidden)
		return
	}
	if send {
		code := sixDigits()
		if err := a.q.PutEmailCode(ctx, store.PutEmailCodeParams{Lower: email, CodeHash: hashToken(email + ":" + code), ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(10 * time.Minute), Valid: true}}); err != nil {
			httpErr(w, err)
			return
		}
		if err := a.mail(email, "Your sign-in code", "Your sign-in code is "+code+". It works for 10 minutes."); err != nil {
			http.Error(w, "couldn't send the code", http.StatusBadGateway)
			return
		}
	}
	writeJSON(w, map[string]any{"ok": true})
}

func sixDigits() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return fmt.Sprintf("%06d", n.Int64())
}

func (a *Auth) mail(to, subject, body string) error {
	if a.cfg.Mail != nil {
		return a.cfg.Mail(to, subject, body)
	}
	if a.cfg.MailOutbox == "" {
		return errors.New("no mail configured")
	}
	f, err := os.OpenFile(a.cfg.MailOutbox, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	b, _ := json.Marshal(map[string]string{"to": to, "subject": subject, "body": body, "at": time.Now().UTC().Format(time.RFC3339)})
	_, err = f.Write(append(b, '\n'))
	return err
}

func (a *Auth) emailFinish(w http.ResponseWriter, r *http.Request) {
	if a.emailOff(w) {
		return
	}
	var req emailReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(req.Email))
	row, err := a.q.GetEmailCode(ctx, email)
	if err != nil || time.Now().After(row.ExpiresAt.Time) || row.Attempts >= 5 {
		a.emailRefused(r, email, "that code expired")
		http.Error(w, "that code expired; send a new one", http.StatusUnauthorized)
		return
	}
	if subtle.ConstantTimeCompare(row.CodeHash, hashToken(email+":"+strings.TrimSpace(req.Code))) != 1 {
		_ = a.q.BumpEmailCode(ctx, email)
		a.emailRefused(r, email, "that code is not right")
		http.Error(w, "that code is not right", http.StatusUnauthorized)
		return
	}
	_ = a.q.DeleteEmailCode(ctx, email)
	var uid string
	if u, err := a.q.UserByEmail(ctx, email); err == nil {
		uid = u.ID
	} else if ws := a.claimedBy(email); errors.Is(err, pgx.ErrNoRows) && a.unclaimed(ctx, ws) {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = nameFromEmail(email)
		}
		uid = ids.New("u")
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: ptext(email), WorkspaceID: ws}); err != nil {
			httpErr(w, err)
			return
		}
	} else {
		http.Error(w, "that code is not right", http.StatusUnauthorized)
		return
	}
	need, err := a.finishSignIn(w, r, uid, "email")
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "needPasskey": need})
}

// claimedBy takes the workspace an address claimed when its code was sent.
func (a *Auth) claimedBy(email string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	ws := a.claimed[email]
	delete(a.claimed, email)
	return ws
}

func nameFromEmail(e string) string {
	local, _, _ := strings.Cut(e, "@")
	parts := strings.FieldsFunc(local, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })
	if len(parts) == 0 {
		return "Owner"
	}
	local = parts[0]
	return strings.ToUpper(local[:1]) + local[1:]
}

// ---------- OAuth state ----------
