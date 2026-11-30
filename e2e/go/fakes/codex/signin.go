package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func (f *fake) authFile() string { return filepath.Join(f.home, "auth.json") }

// jwt is an unsigned token with these claims, shaped like OpenAI's.
func jwt(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(`{"alg":"none"}`)) + "." + enc.EncodeToString(b) + ".sig"
}

// chatgptFile is the auth.json a ChatGPT sign-in writes; generation n numbers the tokens a renewal replaces.
func chatgptFile(n int) []byte {
	now := time.Now()
	auth := map[string]any{"chatgpt_account_id": "acct-fake", "chatgpt_plan_type": "plus"}
	b, _ := json.Marshal(map[string]any{
		"auth_mode": "chatgpt", "OPENAI_API_KEY": nil, "last_refresh": now.UTC().Format(time.RFC3339),
		"tokens": map[string]any{
			"id_token":      jwt(map[string]any{"email": "dev@example.com", "https://api.openai.com/auth": auth, "exp": now.Add(time.Hour).Unix()}),
			"access_token":  jwt(map[string]any{"gen": n, "exp": now.Add(240 * time.Hour).Unix(), "https://api.openai.com/auth": auth}),
			"refresh_token": fmt.Sprintf("rt-fake-%d", n), "account_id": "acct-fake",
		},
	})
	return b
}

func (f *fake) account() any {
	if f.tokens != "" {
		return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
	}
	b, err := os.ReadFile(f.authFile())
	if err != nil {
		if os.Getenv("FAKE_CODEX_SIGNED_OUT") != "" {
			return nil
		}
		return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
	}
	var a struct {
		Mode string `json:"mode"`
	}
	_ = json.Unmarshal(b, &a)
	if a.Mode == "apikey" {
		return map[string]any{"type": "apiKey"}
	}
	return map[string]any{"type": "chatgpt", "email": "dev@example.com", "planType": "plus"}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// renew is account/read {refreshToken: true}: the stored refresh token is traded for a new file, as Codex does. A
// test makes the vendor refuse it with codex-renew-refused in FAKE_STATE.
func (f *fake) renew(m msg) {
	b, err := os.ReadFile(f.authFile())
	var a struct {
		Tokens struct {
			Refresh string `json:"refresh_token"`
		} `json:"tokens"`
	}
	if err != nil || json.Unmarshal(b, &a) != nil || a.Tokens.Refresh == "" {
		f.record("cx_renew", map[string]any{"ok": false, "why": "no file"})
		f.fail(m.ID, "not signed in")
		return
	}
	if fileExists(filepath.Join(f.stateDir, "codex-renew-refused")) {
		f.record("cx_renew", map[string]any{"ok": false, "why": "refused", "refresh": a.Tokens.Refresh})
		f.fail(m.ID, "refresh_token_reused: Your refresh token has already been used to generate a new access token")
		return
	}
	n := 1
	_, _ = fmt.Sscanf(a.Tokens.Refresh, "rt-fake-%d", &n)
	_ = os.WriteFile(f.authFile(), chatgptFile(n+1), 0o600)
	f.record("cx_renew", map[string]any{"ok": true, "from": a.Tokens.Refresh, "to": fmt.Sprintf("rt-fake-%d", n+1)})
	f.reply(m.ID, map[string]any{"account": f.account(), "requiresOpenaiAuth": true})
}

// deviceWait finishes a device sign-in when the test approves (or denies) it through a file.
func (f *fake) deviceWait(id string) {
	for range 1200 {
		if _, err := os.Stat(filepath.Join(f.stateDir, "codex-device-ok")); err == nil {
			_ = os.MkdirAll(f.home, 0o700)
			_ = os.WriteFile(f.authFile(), chatgptFile(1), 0o600)
			f.record("cx_device_done", map[string]any{"ok": true})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": true, "error": nil})
			f.note("account/updated", map[string]any{"authMode": "chatgpt"})
			return
		}
		if exp := filepath.Join(f.stateDir, "codex-device-expire"); os.Remove(exp) == nil {
			f.record("cx_device_done", map[string]any{"ok": false, "expired": true})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": false, "error": "The device code expired"})
			return
		}
		if _, err := os.Stat(filepath.Join(f.stateDir, "codex-device-deny")); err == nil {
			f.record("cx_device_done", map[string]any{"ok": false})
			f.note("account/login/completed", map[string]any{"loginId": id, "success": false, "error": "The code was denied"})
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
