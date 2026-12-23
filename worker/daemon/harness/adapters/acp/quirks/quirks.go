package quirks

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"

	"example.com/app/worker/daemon/harness"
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
	// Auth names the ACP sign-in method to use with these keys; empty uses the agent's own stored sign-in.
	Auth func(keys map[string]string) string
}

// OpenCode keeps its data, config and cache under the run's home and takes its settings inline; a key is read from
// a file named in the config ({file:…}), never from the environment. Without a limit of ours it gives a tool a minute.
var OpenCode = Agent{
	Name: "opencode", Binary: "opencode", Args: []string{"acp"},
	KeyVars: map[string]string{
		"ANTHROPIC_API_KEY": "anthropic", "OPENAI_API_KEY": "openai", "OPENROUTER_API_KEY": "openrouter",
		"GOOGLE_GENERATIVE_AI_API_KEY": "google", "XAI_API_KEY": "xai", "GROQ_API_KEY": "groq", "DEEPSEEK_API_KEY": "deepseek",
		"MISTRAL_API_KEY": "mistral", "OPENCODE_API_KEY": "opencode",
	},
	Setup: func(home, keyDir string, noTools bool, keys map[string]string) (map[string]string, error) {
		env := map[string]string{}
		if home != "" {
			maps.Copy(env, DataDirs(home))
		}
		cfg := map[string]any{
			"share": "disabled", "autoupdate": false,
			"permission":   map[string]any{"bash": "ask", "edit": "ask", "webfetch": "ask"},
			"experimental": map[string]any{"mcp_timeout": harness.ToolWait.Milliseconds()},
		}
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
	},
}

// Gemini keeps its settings and sessions under the run's home (GEMINI_CLI_HOME). It reads its key only from the
// environment, so the key is set for the agent alone; usage statistics, updates and its own memory tool are off.
var Gemini = Agent{
	Name: "gemini-cli", Binary: "gemini", Args: []string{"--acp"},
	KeyVars: map[string]string{"GEMINI_API_KEY": "google", "GOOGLE_API_KEY": "google"},
	Setup: func(home, _ string, noTools bool, keys map[string]string) (map[string]string, error) {
		env := map[string]string{}
		if home != "" {
			env["GEMINI_CLI_HOME"] = home
		}
		cfg := map[string]any{
			"privacy": map[string]any{"usageStatisticsEnabled": false}, "telemetry": map[string]any{"enabled": false},
			"general": map[string]any{"enableAutoUpdate": false, "enableAutoUpdateNotification": false},
		}
		// save_memory is always off: project memory lives on the broker, not in each machine's GEMINI.md.
		exclude := []string{"save_memory"}
		if noTools {
			exclude = append(exclude, "run_shell_command", "write_file", "replace", "web_fetch", "google_web_search",
				"read_file", "read_many_files", "list_directory", "glob", "grep_search", "invoke_agent", "activate_skill")
		}
		cfg["tools"] = map[string]any{"exclude": exclude}
		if k := keys["google"]; k != "" {
			env["GEMINI_API_KEY"] = k
			cfg["security"] = map[string]any{"auth": map[string]any{"selectedType": "gemini-api-key"}}
		}
		if home != "" {
			dir := filepath.Join(home, ".gemini")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return nil, err
			}
			b, _ := json.MarshalIndent(cfg, "", "  ")
			if err := os.WriteFile(filepath.Join(dir, "settings.json"), b, 0o600); err != nil {
				return nil, err
			}
		}
		return env, nil
	},
	Auth: func(keys map[string]string) string {
		if keys["google"] != "" {
			return "gemini-api-key"
		}
		return ""
	},
}

// Grok keeps its sign-in, sessions and config under the run's home (GROK_HOME) and starts its own agent, not a
// shared leader. A key is set for the agent alone; without one it uses the machine's Grok sign-in kept there.
var Grok = Agent{
	Name: "grok-build", Binary: "grok", Args: []string{"agent", "--no-leader", "stdio"},
	KeyVars: map[string]string{"XAI_API_KEY": "xai"},
	Setup: func(home, _ string, _ bool, keys map[string]string) (map[string]string, error) {
		env := map[string]string{}
		if home != "" {
			env["GROK_HOME"] = home
		}
		if k := keys["xai"]; k != "" {
			env["XAI_API_KEY"] = k
		}
		return env, nil
	},
	Auth: func(keys map[string]string) string {
		if keys["xai"] != "" {
			return "xai.api_key"
		}
		return ""
	},
}

// DataDirs are OpenCode's folders under home: its sessions and its own sign-ins (auth.json in data/opencode).
func DataDirs(home string) map[string]string {
	return map[string]string{
		"XDG_DATA_HOME": filepath.Join(home, "data"), "XDG_CONFIG_HOME": filepath.Join(home, "config"),
		"XDG_CACHE_HOME": filepath.Join(home, "cache"), "XDG_STATE_HOME": filepath.Join(home, "state"),
	}
}

// IsKeyVar says whether an environment variable holds a provider key or token of any agent; none of them reaches
// an agent from the person's own environment.
func IsKeyVar(k string) bool {
	if k == "CLAUDE_CODE_OAUTH_TOKEN" {
		return true
	}
	for _, a := range All {
		if _, ok := a.KeyVars[k]; ok {
			return true
		}
	}
	return false
}

// All are the ACP agents with an adapter.
var All = []Agent{OpenCode, Gemini, Grok}
