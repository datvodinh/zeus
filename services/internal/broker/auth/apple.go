package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"example.com/app/services/internal/common/ids"
	"example.com/app/services/internal/db/gen/store"
)

// AppleConfig turns on "Sign in with Apple" when ClientID (the Services ID) is set.
type AppleConfig struct {
	ClientID string
	TeamID   string
	KeyID    string
	// KeyFile is the .p8 signing key; its contents never leave this process.
	KeyFile string
	// URL is https://appleid.apple.com (tests point it at a fake).
	URL string
}

func (c AppleConfig) base() string {
	if c.URL != "" {
		return strings.TrimRight(c.URL, "/")
	}
	return "https://appleid.apple.com"
}

func (a *Auth) appleStart(w http.ResponseWriter, r *http.Request) {
	c := a.cfg.Apple
	if c.ClientID == "" {
		http.Error(w, "Sign in with Apple is not set up on this broker", http.StatusNotFound)
		return
	}
	st := oauthState{provider: "apple", setup: r.URL.Query().Get("setup"), native: a.scheme(r.URL.Query().Get("native"))}
	if id, ok := a.Check(r); ok {
		st.userID = id.UserID
	}
	sid := a.newState(st)
	// Apple posts the answer back cross-site, so this cookie must be SameSite=None (and needs https).
	http.SetCookie(w, &http.Cookie{Name: "app_oauth", Value: sid, Path: "/v1/auth/", MaxAge: 600, HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode})
	q := url.Values{
		"client_id": {c.ClientID}, "redirect_uri": {a.redirectURI("apple")}, "response_type": {"code"},
		"response_mode": {"form_post"}, "scope": {"name email"}, "state": {sid},
	}
	http.Redirect(w, r, c.base()+"/auth/authorize?"+q.Encode(), http.StatusFound)
}

func (a *Auth) appleCallback(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.back(w, r, "error:start again")
		return
	}
	st, ok := a.takeState(r, r.PostForm.Get("state"), "apple")
	if !ok {
		a.back(w, r, "error:start again")
		return
	}
	w = a.nativeBack(w, st.native)
	ctx := r.Context()
	sub, email, err := a.appleVerify(ctx, r.PostForm.Get("code"))
	if err != nil {
		a.back(w, r, "error:Apple didn't sign you in")
		return
	}
	if st.userID != "" {
		if u, err := a.q.UserByApple(ctx, ptext(sub)); err == nil && u.ID != st.userID {
			a.back(w, r, "error:that Apple ID belongs to someone else")
			return
		}
		_ = a.q.LinkApple(ctx, store.LinkAppleParams{ID: st.userID, AppleSub: ptext(sub)})
		a.back(w, r, "linked:apple")
		return
	}
	var uid string
	if u, err := a.q.UserByApple(ctx, ptext(sub)); err == nil {
		uid = u.ID
	} else if ws, ok := a.claim(ctx, st.setup); ok {
		name := "Owner"
		var user struct {
			Name struct {
				FirstName string `json:"firstName"`
			} `json:"name"`
		}
		if json.Unmarshal([]byte(r.PostForm.Get("user")), &user) == nil && user.Name.FirstName != "" {
			name = user.Name.FirstName
		}
		uid = ids.New("u")
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: ptext(email), AppleSub: ptext(sub), WorkspaceID: ws}); err != nil {
			a.back(w, r, "error:couldn't create the owner")
			return
		}
	} else {
		if a.ownerCount(ctx) == 0 {
			a.back(w, r, "error:open the setup link the broker printed to claim this workspace")
			return
		}
		a.back(w, r, "error:this Apple ID isn't linked to the workspace owner")
		return
	}
	need, err := a.finishSignIn(w, r, uid)
	if err != nil {
		a.back(w, r, "error:"+err.Error())
		return
	}
	if need {
		a.back(w, r, "passkey")
		return
	}
	a.back(w, r, "ok")
}

// appleVerify redeems the code with a client secret signed by the .p8 key, then checks the id_token against
// Apple's published keys.
func (a *Auth) appleVerify(ctx context.Context, code string) (sub, email string, err error) {
	c := a.cfg.Apple
	secret, err := a.appleClientSecret()
	if err != nil {
		return "", "", err
	}
	form := url.Values{"client_id": {c.ClientID}, "client_secret": {secret}, "code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {a.redirectURI("apple")}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/auth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = res.Body.Close() }()
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&tok); err != nil || tok.IDToken == "" {
		return "", "", errors.New("no id_token")
	}
	keys, err := appleKeys(ctx, c.base()+"/auth/keys")
	if err != nil {
		return "", "", err
	}
	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(tok.IDToken, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if k, ok := keys[kid]; ok {
			return k, nil
		}
		return nil, errors.New("unknown key")
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(c.base()), jwt.WithAudience(c.ClientID), jwt.WithExpirationRequired())
	if err != nil {
		return "", "", err
	}
	sub, _ = claims["sub"].(string)
	email, _ = claims["email"].(string)
	if sub == "" {
		return "", "", errors.New("no subject")
	}
	return sub, strings.ToLower(email), nil
}

func (a *Auth) appleClientSecret() (string, error) {
	c := a.cfg.Apple
	b, err := os.ReadFile(c.KeyFile)
	if err != nil {
		return "", errors.New("the Apple key file can't be read")
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return "", errors.New("the Apple key is not PEM")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return "", err
	}
	ek, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return "", errors.New("the Apple key is not an EC key")
	}
	now := time.Now()
	t := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": c.TeamID, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "aud": c.base(), "sub": c.ClientID,
	})
	t.Header["kid"] = c.KeyID
	return t.SignedString(ek)
}

func appleKeys(ctx context.Context, u string) (map[string]*rsa.PublicKey, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	var set struct {
		Keys []struct {
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(res.Body).Decode(&set); err != nil {
		return nil, err
	}
	out := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if err1 != nil || err2 != nil {
			continue
		}
		out[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	return out, nil
}

// ---------- step-up (Hold to Approve, then the passkey) ----------
