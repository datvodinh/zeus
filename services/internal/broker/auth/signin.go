package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/common/ids"
)

// GitHubConfig turns on "Continue with GitHub" when ClientID is set. URLs default to github.com.
type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	// WebURL is https://github.com, APIURL https://api.github.com (tests point both at a fake).
	WebURL string
	APIURL string
}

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

type oauthState struct {
	provider string
	setup    string
	connect  bool
	userID   string
	// native is the app's URL scheme when an app started the sign-in in a browser sheet.
	native  string
	expires time.Time
}

// ---------- shared ----------

// finishSignIn starts a session for a user who passed a first factor. With a passkey on the account the session
// waits for it; the very first owner needs the setup token.
func (a *Auth) finishSignIn(w http.ResponseWriter, r *http.Request, uid string) (needPasskey bool, err error) {
	n, err := a.q.CountPasskeys(r.Context(), uid)
	if err != nil {
		return false, err
	}
	return n > 0, a.startSessionMFA(w, r, uid, n == 0)
}

func (a *Auth) setupOK(token string) bool {
	return a.setupToken != "" && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(token)), []byte(a.setupToken)) == 1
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
	local := e[:strings.Index(e, "@")]
	local = strings.FieldsFunc(local, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })[0]
	if local == "" {
		return "Owner"
	}
	return strings.ToUpper(local[:1]) + local[1:]
}

// ---------- OAuth state ----------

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

func (g GitHubConfig) web() string {
	if g.WebURL != "" {
		return strings.TrimRight(g.WebURL, "/")
	}
	return "https://github.com"
}

func (g GitHubConfig) api() string {
	if g.APIURL != "" {
		return strings.TrimRight(g.APIURL, "/")
	}
	return "https://api.github.com"
}

// githubStart signs in, claims the workspace (?setup=), links GitHub to the signed-in owner, or with ?connect=1
// also grants repository access (stored as the github_token credential through OnGitHubToken).
func (a *Auth) githubStart(w http.ResponseWriter, r *http.Request) {
	g := a.cfg.GitHub
	if g.ClientID == "" {
		http.Error(w, "GitHub sign-in is not set up on this broker", http.StatusNotFound)
		return
	}
	st := oauthState{provider: "github", setup: r.URL.Query().Get("setup"), connect: r.URL.Query().Get("connect") == "1", native: a.scheme(r.URL.Query().Get("native"))}
	if id, ok := a.Check(r); ok {
		st.userID = id.UserID
	}
	scope := "read:user user:email"
	if st.connect {
		if st.userID == "" {
			http.Error(w, "sign in first", http.StatusUnauthorized)
			return
		}
		scope = "read:user user:email repo"
	}
	sid := a.newState(st)
	a.stateCookie(w, sid, http.SameSiteLaxMode)
	q := url.Values{"client_id": {g.ClientID}, "redirect_uri": {a.redirectURI("github")}, "scope": {scope}, "state": {sid}}
	http.Redirect(w, r, g.web()+"/login/oauth/authorize?"+q.Encode(), http.StatusFound)
}

func (a *Auth) githubCallback(w http.ResponseWriter, r *http.Request) {
	g := a.cfg.GitHub
	st, ok := a.takeState(r, r.URL.Query().Get("state"), "github")
	if !ok {
		a.back(w, r, "error:start again")
		return
	}
	w = a.nativeBack(w, st.native)
	ctx := r.Context()
	tok, err := a.githubToken(ctx, r.URL.Query().Get("code"))
	if err != nil {
		a.back(w, r, "error:GitHub didn't sign you in")
		return
	}
	var user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := getJSON(ctx, g.api()+"/user", tok, &user); err != nil || user.ID == 0 {
		a.back(w, r, "error:GitHub didn't sign you in")
		return
	}
	gid := fmt.Sprint(user.ID)
	switch {
	case st.userID != "":
		// Signed in already: link this GitHub account (and with connect, keep the token for repositories).
		if u, err := a.q.UserByGitHub(ctx, ptext(gid)); err == nil && u.ID != st.userID {
			a.back(w, r, "error:that GitHub account belongs to someone else")
			return
		}
		_ = a.q.LinkGitHub(ctx, store.LinkGitHubParams{ID: st.userID, GithubID: ptext(gid), GithubLogin: user.Login})
		if st.connect && a.OnGitHubToken != nil {
			if err := a.OnGitHubToken(ctx, st.userID, tok); err != nil {
				a.back(w, r, "error:couldn't save the GitHub connection")
				return
			}
		}
		a.back(w, r, "linked:github")
		return
	}
	uid := ""
	if u, err := a.q.UserByGitHub(ctx, ptext(gid)); err == nil {
		uid = u.ID
	} else if a.ownerCount(ctx) == 0 && a.setupOK(st.setup) {
		name := user.Name
		if name == "" {
			name = user.Login
		}
		uid = ids.New("u")
		var email pgtype.Text
		if validEmail(user.Email) {
			email = ptext(strings.ToLower(user.Email))
		}
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: email, GithubID: ptext(gid), GithubLogin: user.Login}); err != nil {
			a.back(w, r, "error:couldn't create the owner")
			return
		}
	} else {
		if a.ownerCount(ctx) == 0 {
			a.back(w, r, "error:open the setup link the broker printed to claim this workspace")
			return
		}
		a.back(w, r, "error:this GitHub account isn't linked to the workspace owner")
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

func (a *Auth) githubToken(ctx context.Context, code string) (string, error) {
	g := a.cfg.GitHub
	form := url.Values{"client_id": {g.ClientID}, "client_secret": {g.ClientSecret}, "code": {code}, "redirect_uri": {a.redirectURI("github")}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.web()+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("token exchange failed: %s", out.Error)
	}
	return out.AccessToken, nil
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

func getJSON(ctx context.Context, u, token string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", u, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(v)
}

// ---------- Apple ----------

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
	q := url.Values{"client_id": {c.ClientID}, "redirect_uri": {a.redirectURI("apple")}, "response_type": {"code"},
		"response_mode": {"form_post"}, "scope": {"name email"}, "state": {sid}}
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
	uid := ""
	if u, err := a.q.UserByApple(ctx, ptext(sub)); err == nil {
		uid = u.ID
	} else if a.ownerCount(ctx) == 0 && a.setupOK(st.setup) {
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
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: ptext(email), AppleSub: ptext(sub)}); err != nil {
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
		http.Error(w, "passkey not accepted", http.StatusUnauthorized)
		return
	}
	b, _ := json.Marshal(cred)
	_ = a.q.UpdatePasskey(r.Context(), store.UpdatePasskeyParams{ID: cred.ID, Credential: b})
	_ = a.q.SetSessionStepUp(r.Context(), id.Session)
	writeJSON(w, map[string]any{"ok": true})
}
