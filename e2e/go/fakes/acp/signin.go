package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (f *fake) authFile() string {
	if f.flavor == "grok" {
		return filepath.Join(f.data, "auth.json")
	}
	return filepath.Join(f.data, "opencode", "auth.json")
}

// chatgpt says whether the agent's own subscription sign-in is there: ChatGPT for OpenCode, Grok for Grok.
func (f *fake) chatgpt() bool {
	b, err := os.ReadFile(f.authFile())
	if f.flavor == "grok" {
		return err == nil && strings.Contains(string(b), `"refresh_token"`)
	}
	return err == nil && strings.Contains(string(b), `"oauth"`)
}

func (f *fake) deviceLogin() {
	f.record("acp_device_login", map[string]any{"flavor": f.flavor, "args": os.Args[1:], "data": f.data})
	if _, err := os.Stat(filepath.Join(f.stateDir, f.flavor+"-device-broken")); err == nil {
		fmt.Println("Error: the headless sign-in was refused")
		os.Exit(1)
	}
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	code := strings.ToUpper(hex.EncodeToString(b))
	if f.flavor == "grok" {
		fmt.Printf("\nTo sign in, open this URL in your browser:\n\n  https://accounts.x.ai/oauth2/device?user_code=GRFK-%s\n\nConfirm this code in your browser:\n\n  GRFK-%s\n\nWaiting for authorization...\n", code, code)
	} else {
		fmt.Printf("\x1b[0m┌  Add credential\n│\n●  Go to: https://auth.openai.com/codex/device\n│\n●  Enter code: OCFK-%s\n│\n", code)
	}
	for range 1200 {
		if f.flavor != "grok" {
			fmt.Print("◒  Waiting for authorization")
		}
		if _, err := os.Stat(filepath.Join(f.stateDir, f.flavor+"-device-ok")); err == nil {
			_ = os.MkdirAll(filepath.Dir(f.authFile()), 0o700)
			auth := `{"openai":{"type":"oauth","access":"fake","refresh":"fake","expires":0}}`
			if f.flavor == "grok" {
				auth = `{"https://auth.x.ai::b1a00492-073a-47ea-816f-4c329264a828":{"key":"fake","refresh_token":"fake","expires_at":4102444800}}`
			}
			_ = os.WriteFile(f.authFile(), []byte(auth), 0o600)
			f.record("acp_device_done", map[string]any{"flavor": f.flavor, "ok": true})
			fmt.Println("\nSigned in")
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	os.Exit(1)
}

// recordLaunch notes how logins reached the process: key variables in the environment (there should be none) and
// keys given through config files (their hashes, never values).
func (f *fake) recordLaunch() {
	keyEnv := []string{}
	for k := range keyVars {
		if os.Getenv(k) != "" {
			keyEnv = append(keyEnv, k)
		}
	}
	var cfg map[string]any
	raw := os.Getenv("OPENCODE_CONFIG_CONTENT")
	_ = json.Unmarshal([]byte(raw), &cfg)
	keys := map[string]any{}
	files := []string{}
	if ps, ok := cfg["provider"].(map[string]any); ok {
		for p, v := range ps {
			o, _ := v.(map[string]any)["options"].(map[string]any)
			ref, _ := o["apiKey"].(string)
			if path, ok := strings.CutPrefix(ref, "{file:"); ok {
				path = strings.TrimSuffix(path, "}")
				files = append(files, path)
				if b, err := os.ReadFile(path); err == nil {
					keys[p] = hashOf(string(b))
				}
			}
		}
	}
	rec := map[string]any{
		"flavor": f.flavor, "data": f.data, "key_env": keyEnv, "keys": keys, "key_files": files, "permission": cfg["permission"],
		"tools": cfg["tools"], "chatgpt": f.chatgpt(), "config_has_key": strings.Contains(raw, "sk-"),
	}
	if f.flavor == "gemini" {
		var settings map[string]any
		if b, err := os.ReadFile(filepath.Join(f.data, ".gemini", "settings.json")); err == nil {
			_ = json.Unmarshal(b, &settings)
		}
		rec["settings"] = settings
	}
	if f.flavor != "opencode" {
		for _, k := range keyEnv {
			keys[keyVars[k]] = hashOf(os.Getenv(k))
		}
	}
	f.record("acp_launch", rec)
}
