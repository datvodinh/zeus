package quirks

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Agent is how one ACP agent starts and is set up apart from the person's own config.
type Agent struct {
	Name   string
	Binary string
	Args   []string
	// KeyVars are the provider key variables the agent would read; the adapter takes them out of the process
	// environment and hands them to Setup instead.
	KeyVars map[string]string
	// Setup isolates the agent's state under home, asks it to raise every command, edit and fetch as a permission
	// request (noTools turns its own tools off for a coordinator host) and gives it the provider keys through files
	// in keyDir. It returns the environment to add.
	Setup func(home, keyDir string, noTools bool, keys map[string]string) (map[string]string, error)
}

// OpenCode keeps its data, config and cache under the run's home and takes its settings inline; a key is read from
// a file named in the config ({file:…}), never from the environment.
var OpenCode = Agent{Name: "opencode", Binary: "opencode", Args: []string{"acp"},
	KeyVars: map[string]string{"ANTHROPIC_API_KEY": "anthropic", "OPENAI_API_KEY": "openai", "OPENROUTER_API_KEY": "openrouter",
		"GOOGLE_GENERATIVE_AI_API_KEY": "google", "XAI_API_KEY": "xai", "GROQ_API_KEY": "groq", "DEEPSEEK_API_KEY": "deepseek",
		"MISTRAL_API_KEY": "mistral", "OPENCODE_API_KEY": "opencode"},
	Setup: func(home, keyDir string, noTools bool, keys map[string]string) (map[string]string, error) {
		env := map[string]string{}
		if home != "" {
			for k, d := range DataDirs(home) {
				env[k] = d
			}
		}
		cfg := map[string]any{"share": "disabled", "autoupdate": false,
			"permission": map[string]any{"bash": "ask", "edit": "ask", "webfetch": "ask"}}
		if noTools {
			cfg["permission"] = map[string]any{"bash": "deny", "edit": "deny", "webfetch": "deny"}
			cfg["tools"] = map[string]any{"bash": false, "edit": false, "write": false, "patch": false, "webfetch": false}
		}
		providers := map[string]any{}
		for p, k := range keys {
			if err := os.MkdirAll(keyDir, 0o700); err != nil {
				return nil, err
			}
			f := filepath.Join(keyDir, p)
			if err := os.WriteFile(f, []byte(k), 0o600); err != nil {
				return nil, err
			}
			providers[p] = map[string]any{"options": map[string]any{"apiKey": "{file:" + f + "}"}}
		}
		if len(providers) > 0 {
			cfg["provider"] = providers
		}
		b, _ := json.Marshal(cfg)
		env["OPENCODE_CONFIG_CONTENT"] = string(b)
		return env, nil
	}}

// DataDirs are OpenCode's folders under home: its sessions and its own sign-ins (auth.json in data/opencode).
func DataDirs(home string) map[string]string {
	return map[string]string{"XDG_DATA_HOME": filepath.Join(home, "data"), "XDG_CONFIG_HOME": filepath.Join(home, "config"),
		"XDG_CACHE_HOME": filepath.Join(home, "cache"), "XDG_STATE_HOME": filepath.Join(home, "state")}
}

// All are the ACP agents with an adapter.
var All = []Agent{OpenCode}
