package auth

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/app/services/internal/common/ids"
)

// Native apps sign in with the same endpoints as the web app. Two things differ:
//   - A provider sign-in runs in a browser sheet whose cookies are not the app's. The callback hands the session to
//     the app as a one-time redeem code on the app's URL scheme, and the app trades it for its cookie.
//   - Where the app cannot use passkeys itself (a broker host the build doesn't list), a one-time ticket carries the
//     app's session into the sheet, and a broker page runs the passkey step there.

type ticket struct {
	token   string
	expires time.Time
}

type redeem struct {
	token   string
	expires time.Time
}

// scheme returns s when it is the URL scheme of an app this broker serves, else "".
func (a *Auth) scheme(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	for _, id := range a.cfg.AppIDs {
		if i := strings.IndexByte(id, '.'); i > 0 && strings.ToLower(id[i+1:]) == s {
			return s
		}
	}
	return ""
}

// appSiteAssociation lets the apps use passkeys for this host and open its links.
func (a *Auth) appSiteAssociation(w http.ResponseWriter, _ *http.Request) {
	if len(a.cfg.AppIDs) == 0 {
		http.NotFound(w, nil)
		return
	}
	details := make([]map[string]any, 0, len(a.cfg.AppIDs))
	for _, id := range a.cfg.AppIDs {
		details = append(details, map[string]any{"appIDs": []string{id}, "components": []map[string]any{
			{"/": "/", "#": "setup=*"},
			{"/": "/p/*"},
			{"/": "/t/*"},
			{"/": "/inbox*"},
		}})
	}
	writeJSON(w, map[string]any{
		"webcredentials": map[string]any{"apps": a.cfg.AppIDs},
		"applinks":       map[string]any{"details": details},
	})
}

// nativeTicket gives the app a one-time ticket that opens its session in a browser sheet (five minutes).
// A session still waiting for its passkey can get one too, to finish that step.
func (a *Auth) nativeTicket(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	_, full := a.Check(r)
	_, _, partial := a.partial(r)
	if !full && !partial {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	a.mu.Lock()
	now := time.Now()
	for k, v := range a.tickets {
		if now.After(v.expires) {
			delete(a.tickets, k)
		}
	}
	id := ids.Token(20)
	a.tickets[id] = ticket{token: c.Value, expires: now.Add(5 * time.Minute)}
	a.mu.Unlock()
	writeJSON(w, map[string]any{"ticket": id})
}

func (a *Auth) takeTicket(id string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	t, ok := a.tickets[id]
	delete(a.tickets, id)
	return t.token, ok && time.Now().Before(t.expires)
}

func (a *Auth) sessionCookie(w http.ResponseWriter, tok string) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: tok, Path: "/", MaxAge: 600, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
}

// nativeEnter opens the app's session in the sheet, then goes on to an auth page (Connect GitHub, link Apple).
func (a *Auth) nativeEnter(w http.ResponseWriter, r *http.Request) {
	tok, ok := a.takeTicket(r.URL.Query().Get("ticket"))
	next := r.URL.Query().Get("next")
	if !ok || !strings.HasPrefix(next, "/v1/auth/") || strings.Contains(next, "//") {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	a.sessionCookie(w, tok)
	http.Redirect(w, r, next, http.StatusFound)
}

// nativeBack makes a provider callback hand its result to the app: the session it started becomes a redeem code
// on the app's scheme instead of a cookie in the sheet.
func (a *Auth) nativeBack(w http.ResponseWriter, scheme string) http.ResponseWriter {
	if scheme == "" {
		return w
	}
	return &nativeWriter{ResponseWriter: w, a: a, scheme: scheme}
}

type nativeWriter struct {
	http.ResponseWriter
	a      *Auth
	scheme string
	done   bool
}

func (n *nativeWriter) WriteHeader(code int) {
	if !n.done {
		n.done = true
		h := n.Header()
		prefix := strings.TrimRight(n.a.cfg.PublicURL, "/") + "/#auth="
		if loc := h.Get("Location"); strings.HasPrefix(loc, prefix) {
			result, _ := url.QueryUnescape(strings.TrimPrefix(loc, prefix))
			q := url.Values{"result": {result}}
			var keep []string
			for _, sc := range h.Values("Set-Cookie") {
				if c, err := http.ParseSetCookie(sc); err == nil && c.Name == CookieName && c.Value != "" {
					q.Set("redeem", n.a.saveRedeem(c.Value))
					continue
				}
				keep = append(keep, sc)
			}
			h.Del("Set-Cookie")
			for _, sc := range keep {
				h.Add("Set-Cookie", sc)
			}
			h.Set("Location", n.scheme+"://auth?"+q.Encode())
		}
	}
	n.ResponseWriter.WriteHeader(code)
}

func (n *nativeWriter) Write(b []byte) (int, error) {
	if !n.done {
		n.WriteHeader(http.StatusOK)
	}
	return n.ResponseWriter.Write(b)
}

func (a *Auth) saveRedeem(tok string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.redeems {
		if now.After(v.expires) {
			delete(a.redeems, k)
		}
	}
	id := ids.Token(20)
	a.redeems[id] = redeem{token: tok, expires: now.Add(2 * time.Minute)}
	return id
}

// nativeRedeem trades a redeem code for the session cookie, once.
func (a *Auth) nativeRedeem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Redeem string `json:"redeem"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	a.mu.Lock()
	rd, ok := a.redeems[req.Redeem]
	delete(a.redeems, req.Redeem)
	a.mu.Unlock()
	if !ok || time.Now().After(rd.expires) {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	row, err := a.q.GetWebSessionFull(r.Context(), hashToken(rd.token))
	if err != nil {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	exp := time.Now().Add(30 * 24 * time.Hour)
	if !row.MfaOk {
		exp = time.Now().Add(10 * time.Minute)
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: rd.token, Path: "/", Expires: exp, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	writeJSON(w, map[string]any{"ok": true, "needPasskey": !row.MfaOk})
}

// nativeHandback turns the session a passkey sign-in just started in the sheet into a redeem code for the app, and
// clears it from the sheet.
func (a *Auth) nativeHandback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(CookieName)
	if _, full := a.Check(r); err != nil || !full {
		http.Error(w, "sign in first", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
	writeJSON(w, map[string]any{"redeem": a.saveRedeem(c.Value)})
}

// pageTakesTicket says whether the passkey page must redeem a ticket before it opens. Only a first-factor sign-in
// that brings no ticket opens without one; step-up and adding a passkey always need the app's session.
func pageTakesTicket(mode, ticket string) bool { return ticket != "" || mode != "login" }

// webPasskey runs a passkey step for the app in the sheet: step-up before a production approval, the second factor
// of a sign-in, or adding a passkey, each with the app's session from a ticket. A first-factor sign-in (an owner with
// only a passkey) has no session yet: it runs without a ticket and hands the new session back as a redeem code. It
// ends on the app's scheme.
func (a *Auth) webPasskey(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	mode := q.Get("mode")
	scheme := a.scheme(q.Get("scheme"))
	if scheme == "" || (mode != "stepup" && mode != "login" && mode != "register") {
		http.Error(w, "start again", http.StatusBadRequest)
		return
	}
	handback := false
	if t := q.Get("ticket"); pageTakesTicket(mode, t) {
		tok, ok := a.takeTicket(t)
		if !ok {
			http.Error(w, "start again", http.StatusBadRequest)
			return
		}
		a.sessionCookie(w, tok)
	} else {
		handback = true
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
	_ = passkeyPage.Execute(w, map[string]any{"Mode": mode, "Back": scheme + "://passkey", "Handback": handback})
}

var passkeyPage = template.Must(template.New("p").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<style>
:root{color-scheme:dark}
body{margin:0;background:#141414;color:#f2f2f2;font:17px -apple-system,system-ui,sans-serif;display:grid;place-items:center;min-height:100vh}
main{display:grid;gap:16px;justify-items:center;padding:24px}
button{font:inherit;font-weight:600;border:0;border-radius:999px;padding:14px 28px;background:#f2f2f2;color:#141414}
p{margin:0;color:#a3a3a3;text-align:center}
</style></head>
<body><main><button id="go" type="button">Continue with Passkey</button><p id="msg"></p></main>
<script>
const mode = {{.Mode}}, back = {{.Back}}, handback = {{.Handback}};
const b2u = (s) => { const p = "=".repeat((4 - (s.length % 4)) % 4); const bin = atob((s + p).replace(/-/g, "+").replace(/_/g, "/")); return Uint8Array.from(bin, (c) => c.charCodeAt(0)).buffer; };
const u2b = (b) => btoa(String.fromCharCode(...new Uint8Array(b))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
async function post(path, body) {
  const r = await fetch(path, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: body === undefined ? undefined : JSON.stringify(body) });
  if (!r.ok) throw new Error((await r.text()).trim() || r.statusText);
  return r.json();
}
async function run() {
  const msg = document.getElementById("msg");
  msg.textContent = "";
  try {
    const out = new URLSearchParams({ ok: "1" });
    if (mode === "register") {
      const o = await post("/v1/auth/register/begin", {});
      const pk = o.publicKey;
      pk.challenge = b2u(pk.challenge);
      pk.user.id = b2u(pk.user.id);
      pk.excludeCredentials = (pk.excludeCredentials || []).map((c) => ({ ...c, id: b2u(c.id) }));
      const c = await navigator.credentials.create({ publicKey: pk });
      const res = await post("/v1/auth/register/finish", { id: c.id, rawId: u2b(c.rawId), type: c.type,
        response: { clientDataJSON: u2b(c.response.clientDataJSON), attestationObject: u2b(c.response.attestationObject), transports: c.response.getTransports ? c.response.getTransports() : [] } });
      if (res.recoveryCodes && res.recoveryCodes.length) out.set("codes", res.recoveryCodes.join(","));
    } else {
      const base = mode === "stepup" ? "/v1/auth/stepup/" : "/v1/auth/login/";
      const o = await post(base + "begin");
      if (!o.none) {
        const pk = o.publicKey;
        pk.challenge = b2u(pk.challenge);
        pk.allowCredentials = (pk.allowCredentials || []).map((c) => ({ ...c, id: b2u(c.id) }));
        const c = await navigator.credentials.get({ publicKey: pk });
        await post(base + "finish", { id: c.id, rawId: u2b(c.rawId), type: c.type,
          response: { clientDataJSON: u2b(c.response.clientDataJSON), authenticatorData: u2b(c.response.authenticatorData), signature: u2b(c.response.signature), userHandle: c.response.userHandle ? u2b(c.response.userHandle) : null } });
      }
      if (handback) out.set("redeem", (await post("/v1/auth/native/handback")).redeem);
    }
    location.href = back + "?" + out.toString();
  } catch (e) {
    msg.textContent = e.message;
  }
}
document.getElementById("go").onclick = run;
run();
</script></body></html>`))
