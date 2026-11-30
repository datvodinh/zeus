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

	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/ids"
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

// emailStart sends a six-digit code. It answers the same whether or not the address belongs to the owner.
func (a *Auth) emailStart(w http.ResponseWriter, r *http.Request) {
	var req emailReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) {
		http.Error(w, "enter an email address", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	send := false
	if a.ownerCount(ctx) == 0 {
		if !a.setupOK(req.SetupToken) {
			http.Error(w, "open the setup link the broker printed to claim this workspace", http.StatusForbidden)
			return
		}
		send = true
	} else if _, err := a.q.UserByEmail(ctx, email); err == nil {
		send = true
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
	var req emailReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(req.Email))
	row, err := a.q.GetEmailCode(ctx, email)
	if err != nil || time.Now().After(row.ExpiresAt.Time) || row.Attempts >= 5 {
		http.Error(w, "that code expired; send a new one", http.StatusUnauthorized)
		return
	}
	if subtle.ConstantTimeCompare(row.CodeHash, hashToken(email+":"+strings.TrimSpace(req.Code))) != 1 {
		_ = a.q.BumpEmailCode(ctx, email)
		http.Error(w, "that code is not right", http.StatusUnauthorized)
		return
	}
	_ = a.q.DeleteEmailCode(ctx, email)
	var uid string
	if u, err := a.q.UserByEmail(ctx, email); err == nil {
		uid = u.ID
	} else if errors.Is(err, pgx.ErrNoRows) && a.ownerCount(ctx) == 0 {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = nameFromEmail(email)
		}
		uid = ids.New("u")
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: ptext(email)}); err != nil {
			httpErr(w, err)
			return
		}
	} else {
		http.Error(w, "that code is not right", http.StatusUnauthorized)
		return
	}
	need, err := a.finishSignIn(w, r, uid)
	if err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "needPasskey": need})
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
