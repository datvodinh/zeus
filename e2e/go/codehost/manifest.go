package codehost

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
)

// AppFlow is GitHub's side of the App manifest flow: the page that makes an App from a posted manifest and sends
// the browser to its redirect_url with a code, and the one-use exchange of that code for the App. The App it makes
// is this Host's own App, so a broker that takes it reaches the stand-in repositories.
type AppFlow struct {
	Mu sync.Mutex
	// Manifests are the manifests posted, with the account they were posted for ("" for a person's own).
	Manifests []Manifest
	// Codes are the codes handed out, true once exchanged.
	Codes map[string]bool
	// Slug is the made App's slug.
	Slug string
}

// Manifest is one posted manifest.
type Manifest struct {
	Org, State string
	Body       map[string]any
}

// Secrets are what a conversion answers beside the id and key, for tests that check they go nowhere.
var Secrets = []string{"whsec_stand_in_webhook", "stand_in_client_secret"}

func addAppFlow(g *Host, mux *http.ServeMux) *AppFlow {
	f := &AppFlow{Codes: map[string]bool{}, Slug: "broker-stand-in"}
	create := func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		if err := json.Unmarshal([]byte(r.PostFormValue("manifest")), &m); err != nil {
			http.Error(w, "Invalid manifest", http.StatusUnprocessableEntity)
			return
		}
		redirect, _ := m["redirect_url"].(string)
		state := r.URL.Query().Get("state")
		f.Mu.Lock()
		f.Manifests = append(f.Manifests, Manifest{Org: r.PathValue("org"), State: state, Body: m})
		code := "manifest-code-" + strconv.Itoa(len(f.Codes)+1)
		f.Codes[code] = false
		f.Mu.Unlock()
		http.Redirect(w, r, redirect+"?"+url.Values{"code": {code}, "state": {state}}.Encode(), http.StatusFound)
	}
	mux.HandleFunc("POST /settings/apps/new", create)
	mux.HandleFunc("POST /organizations/{org}/settings/apps/new", create)
	mux.HandleFunc("POST /app-manifests/{code}/conversions", func(w http.ResponseWriter, r *http.Request) {
		f.Mu.Lock()
		used, ok := f.Codes[r.PathValue("code")]
		if ok {
			f.Codes[r.PathValue("code")] = true
		}
		f.Mu.Unlock()
		if !ok || used {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		key := g.KeyPEM()
		id, _ := strconv.Atoi(g.appID)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": id, "slug": f.Slug, "name": f.Slug, "pem": string(key),
			"owner":          map[string]string{"login": g.Owner, "type": "Organization"},
			"html_url":       fmt.Sprintf("%s/apps/%s", g.Web(), f.Slug),
			"webhook_secret": Secrets[0], "client_id": "Iv1.standin", "client_secret": Secrets[1],
		})
	})
	mux.HandleFunc("GET /app", func(w http.ResponseWriter, r *http.Request) {
		if !g.appAuth(r) {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": g.appID, "slug": f.Slug})
	})
	mux.HandleFunc("GET /apps/{slug}/installations/new", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "Install the App")
	})
	return f
}

// AppID is the stand-in App's id.
func (g *Host) AppID() string { return g.appID }

// KeyPEM is the stand-in App's private key.
func (g *Host) KeyPEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(g.key)})
}
