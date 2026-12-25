// Package auth signs the workspace owner in with a passkey (WebAuthn), with one-time recovery codes.
// The first passkey needs the owner setup token the broker writes to its data folder, so nobody else can claim it.
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/who"
	"example.com/app/shared/db/gen/store"
)

// CookieName holds the web session token.
const CookieName = "app_session"

// Auth serves /v1/auth/*.
type Auth struct {
	q          *store.Queries
	wa         *webauthn.WebAuthn
	secure     bool
	cfg        Config
	mu         sync.Mutex
	ceremonies map[string]ceremony
	oauth      map[string]oauthState
	tickets    map[string]ticket
	redeems    map[string]redeem
	// deviceChallenges holds one open device-key challenge per session (key: the session's token hash).
	deviceChallenges map[string]deviceChallenge
	// claimed is the workspace an email address claims, from the code's start to its finish.
	claimed map[string]string
	// OnSignOut hears that a person signed out of a session (the broker ends the editors they opened).
	OnSignOut func(userID string)
	// OnSignIn hears every step of a known person signing in or out, for the workspace's audit.
	OnSignIn func(ctx context.Context, e SignIn)
	// OnGitHubToken stores the repository token from Connect GitHub (the broker puts it in the vault).
	OnGitHubToken func(ctx context.Context, userID, token string) error
}

type ceremony struct {
	// workspace is the one a new owner claims.
	workspace string
	data      webauthn.SessionData
	userID    string
	name      string
	expires   time.Time
	stepUp    bool
	// recover is the owner-link token a new passkey for the owner spends when it is made.
	recover string
}

// Config for the relying party.
type Config struct {
	RPID    string
	Origins []string
	// Claim is the workspace a setup link's token claims: one that nobody signs in to yet.
	Claim func(ctx context.Context, token string) (workspace string, ok bool)
	// Recover is the owner an owner-link token (`broker -cmd owner-link`) lets add a passkey; use spends the token.
	Recover func(ctx context.Context, token string, use bool) (userID string, ok bool)
	Secure  bool
	// PublicURL is the app origin, for OAuth redirects.
	PublicURL string
	// Mail sends sign-in codes. Nil writes them to MailOutbox (a 0600 file the operator reads); with neither,
	// email sign-in is off.
	Mail       func(to, subject, body string) error
	MailOutbox string
	GitHub     GitHubConfig
	Apple      AppleConfig
	// TrustedProxies are the addresses whose X-Forwarded-For names the person's address in the audit.
	TrustedProxies []netip.Prefix
	// AppIDs are the native apps ("TEAMID.bundle.id") this broker serves: the associated-domains file lists them,
	// and their bundle ids (lowercased) are the only URL schemes a sign-in hands back to.
	AppIDs []string
}

// New builds the auth service.
func New(q *store.Queries, cfg Config) (*Auth, error) {
	wa, err := webauthn.New(&webauthn.Config{RPID: cfg.RPID, RPDisplayName: "Workspace", RPOrigins: cfg.Origins})
	if err != nil {
		return nil, err
	}
	return &Auth{
		q: q, wa: wa, secure: cfg.Secure, claimed: map[string]string{}, cfg: cfg, ceremonies: map[string]ceremony{}, oauth: map[string]oauthState{},
		tickets: map[string]ticket{}, redeems: map[string]redeem{}, deviceChallenges: map[string]deviceChallenge{},
	}, nil
}

type user struct {
	id    string
	name  string
	creds []webauthn.Credential
}

func (u *user) WebAuthnID() []byte                         { return []byte(u.id) }
func (u *user) WebAuthnName() string                       { return u.name }
func (u *user) WebAuthnDisplayName() string                { return u.name }
func (u *user) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (a *Auth) loadUser(ctx context.Context, id string) (*user, error) {
	u, err := a.q.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	pks, err := a.q.ListPasskeys(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &user{id: u.ID, name: u.Name}
	for _, pk := range pks {
		var c webauthn.Credential
		if json.Unmarshal(pk.Credential, &c) == nil {
			out.creds = append(out.creds, c)
		}
	}
	return out, nil
}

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

// Routes mounts the auth endpoints.
func (a *Auth) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/auth/state", a.state)
	mux.HandleFunc("POST /v1/auth/register/begin", a.registerBegin)
	mux.HandleFunc("POST /v1/auth/register/finish", a.registerFinish)
	mux.HandleFunc("POST /v1/auth/login/begin", a.loginBegin)
	mux.HandleFunc("POST /v1/auth/login/finish", a.loginFinish)
	mux.HandleFunc("POST /v1/auth/recover", a.recover)
	mux.HandleFunc("POST /v1/auth/recovery/new", a.recoveryNew)
	mux.HandleFunc("POST /v1/auth/logout", a.logout)
	mux.HandleFunc("POST /v1/auth/email/start", a.emailStart)
	mux.HandleFunc("POST /v1/auth/email/finish", a.emailFinish)
	mux.HandleFunc("GET /v1/auth/github/start", a.githubStart)
	mux.HandleFunc("GET /v1/auth/github/callback", a.githubCallback)
	mux.HandleFunc("GET /v1/auth/apple/start", a.appleStart)
	mux.HandleFunc("POST /v1/auth/apple/callback", a.appleCallback)
	mux.HandleFunc("POST /v1/auth/stepup/begin", a.stepUpBegin)
	mux.HandleFunc("POST /v1/auth/stepup/finish", a.stepUpFinish)
	mux.HandleFunc("POST /v1/auth/device/enroll", a.deviceEnroll)
	mux.HandleFunc("POST /v1/auth/device/begin", a.deviceBegin)
	mux.HandleFunc("POST /v1/auth/device/finish", a.deviceFinish)
	mux.HandleFunc("GET /.well-known/apple-app-site-association", a.appSiteAssociation)
	mux.HandleFunc("POST /v1/auth/native/ticket", a.nativeTicket)
	mux.HandleFunc("GET /v1/auth/native/enter", a.nativeEnter)
	mux.HandleFunc("POST /v1/auth/native/redeem", a.nativeRedeem)
	mux.HandleFunc("POST /v1/auth/native/handback", a.nativeHandback)
	mux.HandleFunc("GET /v1/auth/web/passkey", a.webPasskey)
}

func (a *Auth) state(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	n, err := a.q.CountUsers(ctx)
	id, nobody := a.whose(r)
	if err != nil || nobody != nil && !errors.Is(nobody, errSignedOut) {
		notNow(w)
		return
	}
	ok := nobody == nil
	out := map[string]any{
		"setup": n == 0, "signedIn": ok, "name": id.Name,
		"providers": map[string]bool{"email": a.emailOn(), "github": a.cfg.GitHub.ClientID != "", "apple": a.cfg.Apple.ClientID != ""},
	}
	if uid, _, pending := a.partial(r); pending {
		out["needPasskey"] = true
		_ = uid
	}
	if ok {
		pk, _ := a.q.CountPasskeys(ctx, id.UserID)
		out["passkeys"] = pk
		out["recoveryCodes"] = a.unusedRecoveryCodes(ctx, id.UserID)
		key, _ := a.q.GetSessionDeviceKey(ctx, id.Session)
		out["deviceKey"] = len(key) > 0
		if u, err := a.q.GetUser(ctx, id.UserID); err == nil {
			out["email"] = text(u.Email)
			out["github"] = u.GithubLogin
			out["apple"] = u.AppleSub.Valid
		}
	}
	writeJSON(w, out)
}

type registerReq struct {
	Name         string `json:"name"`
	SetupToken   string `json:"setupToken"`
	RecoverToken string `json:"recoverToken"`
}

// registerBegin creates the owner (first run, with the setup token) or adds a passkey for the signed-in owner.
func (a *Auth) registerBegin(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	ctx := r.Context()
	var u *user
	var workspace, recoverTok string
	if id, ok := a.Check(r); ok {
		var err error
		if u, err = a.loadUser(ctx, id.UserID); err != nil {
			httpErr(w, err)
			return
		}
	} else if req.RecoverToken != "" {
		if u = a.recoverBegin(w, r, req.RecoverToken); u == nil {
			return
		}
		recoverTok = req.RecoverToken
	} else {
		var ok bool
		if workspace, ok = a.claim(ctx, req.SetupToken); !ok {
			if a.ownerCount(ctx) > 0 {
				http.Error(w, "this workspace already has an owner; sign in", http.StatusForbidden)
				return
			}
			http.Error(w, "the setup token is wrong", http.StatusForbidden)
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = "Owner"
		}
		u = &user{id: ids.New("u"), name: name}
	}
	opts, data, err := a.wa.BeginRegistration(u, webauthn.WithResidentKeyRequirement("required"))
	if err != nil {
		httpErr(w, err)
		return
	}
	cid := a.save(ceremony{data: *data, userID: u.id, name: u.name, workspace: workspace, recover: recoverTok})
	a.ceremonyCookie(w, cid)
	writeJSON(w, opts)
}

func (a *Auth) registerFinish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	c, ok := a.take(r)
	if !ok {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	existing, err := a.loadUser(ctx, c.userID)
	isNew := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !isNew {
		httpErr(w, err)
		return
	}
	u := existing
	if isNew {
		u = &user{id: c.userID, name: c.name}
	}
	cred, err := a.wa.FinishRegistration(u, c.data, r)
	if err != nil {
		http.Error(w, "passkey not accepted: "+err.Error(), http.StatusBadRequest)
		return
	}
	if !isNew && c.recover != "" && !a.recoverUse(ctx, c) {
		http.Error(w, ownerLinkRefused, http.StatusForbidden)
		return
	}
	var codes []string
	first := isNew
	if isNew {
		if !a.unclaimed(ctx, c.workspace) {
			http.Error(w, "this workspace already has an owner", http.StatusForbidden)
			return
		}
		if err := a.q.CreateUser(ctx, store.CreateUserParams{ID: u.id, Name: u.name, WorkspaceID: c.workspace}); err != nil {
			httpErr(w, err)
			return
		}
	} else if pks, err := a.q.ListPasskeys(ctx, u.id); err == nil && len(pks) == 0 {
		// The first passkey of an owner who signed up with GitHub, Apple or email comes with recovery codes, unless
		// onboarding gave them already (Not on This Device).
		first = a.unusedRecoveryCodes(ctx, u.id) == 0
	}
	if first {
		codes = a.issueRecoveryCodes(ctx, u.id)
	}
	b, _ := json.Marshal(cred)
	if err := a.q.AddPasskey(ctx, store.AddPasskeyParams{ID: cred.ID, UserID: u.id, Credential: b}); err != nil {
		httpErr(w, err)
		return
	}
	if id, in := a.Check(r); in && id.UserID == u.id {
		a.heard(r, u.id, ActKeyAdded, "passkey", "")
	} else if err := a.startSession(w, r, u.id, "passkey"); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "recoveryCodes": codes})
}

func (a *Auth) loginBegin(w http.ResponseWriter, _ *http.Request) {
	opts, data, err := a.wa.BeginDiscoverableLogin()
	if err != nil {
		httpErr(w, err)
		return
	}
	a.ceremonyCookie(w, a.save(ceremony{data: *data}))
	writeJSON(w, opts)
}

func (a *Auth) loginFinish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	c, ok := a.take(r)
	if !ok {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	var found *user
	cred, err := a.wa.FinishDiscoverableLogin(func(_, userHandle []byte) (webauthn.User, error) {
		u, err := a.loadUser(ctx, string(userHandle))
		found = u
		return u, err
	}, c.data, r)
	if err != nil || found == nil {
		if found != nil {
			a.heard(r, found.id, ActRefused, "passkey", "passkey not recognized")
		}
		http.Error(w, "passkey not recognized", http.StatusUnauthorized)
		return
	}
	b, _ := json.Marshal(cred)
	_ = a.q.UpdatePasskey(ctx, store.UpdatePasskeyParams{ID: cred.ID, Credential: b})
	if uid, h, pending := a.partial(r); pending && uid == found.id {
		_ = a.q.SetSessionMFA(ctx, h)
		a.heard(r, found.id, ActSignIn, "passkey", "")
		writeJSON(w, map[string]any{"ok": true, "name": found.name})
		return
	}
	if err := a.startSession(w, r, found.id, "passkey"); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "name": found.name})
}

func (a *Auth) recover(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	uid, err := a.q.UseRecoveryCode(r.Context(), hashToken(strings.ToLower(strings.TrimSpace(req.Code))))
	if err != nil {
		http.Error(w, "that recovery code is not valid", http.StatusUnauthorized)
		return
	}
	if err := a.startSession(w, r, uid, "recovery"); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		if s, err := a.q.GetWebSession(r.Context(), hashToken(c.Value)); err == nil {
			if a.OnSignOut != nil {
				a.OnSignOut(s.UserID)
			}
			a.heard(r, s.UserID, ActSignOut, "", "")
		}
		_ = a.q.DeleteWebSession(r.Context(), hashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	writeJSON(w, map[string]any{"ok": true})
}

func (a *Auth) save(c ceremony) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.ceremonies {
		if now.After(v.expires) {
			delete(a.ceremonies, k)
		}
	}
	id := ids.Token(16)
	c.expires = now.Add(5 * time.Minute)
	a.ceremonies[id] = c
	return id
}

func (a *Auth) take(r *http.Request) (ceremony, bool) {
	ck, err := r.Cookie("app_ceremony")
	if err != nil {
		return ceremony{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.ceremonies[ck.Value]
	delete(a.ceremonies, ck.Value)
	if !ok || time.Now().After(c.expires) {
		return ceremony{}, false
	}
	return c, true
}

func (a *Auth) ceremonyCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{Name: "app_ceremony", Value: id, Path: "/v1/auth/", MaxAge: 300, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteStrictMode})
}

func hashToken(t string) []byte {
	s := sha256.Sum256([]byte(t))
	return s[:]
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
