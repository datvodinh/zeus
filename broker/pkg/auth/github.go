package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/db/gen/store"
)

// GitHubConfig turns on "Continue with GitHub" when ClientID is set. URLs default to github.com.
type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	// WebURL is https://github.com, APIURL https://api.github.com (tests point both at a fake).
	WebURL string
	APIURL string
}

// otherAccountCookie follows a sign-in with an account nobody linked: the next try asks GitHub which account to use,
// or GitHub would send the same one back at once.
const otherAccountCookie = "app_oauth_other"

// appUserToken starts the tokens GitHub gives for a GitHub App, which reach only what the App may do. The sign-in App
// may do nothing, so its token is no repository access and is not kept.
const appUserToken = "ghu_"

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
	a.linking(r, &st)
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
	if _, err := r.Cookie(otherAccountCookie); err == nil {
		q.Set("prompt", "select_account")
	}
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
	gid := strconv.FormatInt(user.ID, 10)
	if st.userID != "" {
		// Signed in already: link this GitHub account (and with connect, keep the token for repositories).
		if u, err := a.q.UserByGitHub(ctx, ptext(gid)); err == nil && u.ID != st.userID {
			a.back(w, r, "error:that GitHub account belongs to someone else")
			return
		}
		if !st.stepped {
			a.back(w, r, "error:"+notConfirmed)
			return
		}
		if err := a.q.LinkGitHub(ctx, store.LinkGitHubParams{ID: st.userID, GithubID: ptext(gid), GithubLogin: user.Login}); err != nil {
			a.back(w, r, "error:couldn't save the GitHub connection")
			return
		}
		if st.connect && a.OnGitHubToken != nil && !strings.HasPrefix(tok, appUserToken) {
			if err := a.OnGitHubToken(ctx, st.userID, tok); err != nil {
				a.back(w, r, "error:couldn't save the GitHub connection")
				return
			}
		}
		a.back(w, r, "linked:github")
		return
	}
	var uid string
	if u, err := a.q.UserByGitHub(ctx, ptext(gid)); err == nil {
		uid = u.ID
	} else if ws, ok := a.claim(ctx, st.setup); ok {
		name := user.Name
		if name == "" {
			name = user.Login
		}
		uid = ids.New("u")
		var email pgtype.Text
		if validEmail(user.Email) {
			email = ptext(strings.ToLower(user.Email))
		}
		if err := a.q.CreateUserWith(ctx, store.CreateUserWithParams{ID: uid, Name: name, Email: email, GithubID: ptext(gid), GithubLogin: user.Login, WorkspaceID: ws}); err != nil {
			a.back(w, r, "error:couldn't create the owner")
			return
		}
	} else {
		if a.ownerCount(ctx) == 0 {
			a.back(w, r, "error:open the setup link the server printed to set it up")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: otherAccountCookie, Value: "1", Path: "/v1/auth/", MaxAge: 600, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
		a.back(w, r, "error:the GitHub account "+user.Login+" isn't linked to the workspace owner")
		return
	}
	if err := a.startSession(w, r, uid, "github"); err != nil {
		a.back(w, r, "error:"+err.Error())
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
