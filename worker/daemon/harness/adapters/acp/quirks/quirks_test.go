package quirks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsKeyVarKnowsEveryAgentsKeyVariables(t *testing.T) {
	t.Parallel()
	for _, a := range All {
		for k := range a.KeyVars {
			if !IsKeyVar(k) {
				t.Errorf("%s of %s is not a key variable", k, a.Name)
			}
		}
	}
	for _, k := range []string{"CLAUDE_CODE_OAUTH_TOKEN", "OPENAI_API_KEY", "XAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY"} {
		if !IsKeyVar(k) {
			t.Errorf("%s is not a key variable", k)
		}
	}
	for _, k := range []string{"", "PATH", "HOME", "openai_api_key", "OPENAI_API_KEY ", "GITHUB_TOKEN"} {
		if IsKeyVar(k) {
			t.Errorf("%q counts as a key variable", k)
		}
	}
}

func TestAllListsEachAgentOnceWithWhatItNeedsToStart(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, a := range All {
		if a.Name == "" || a.Binary == "" || len(a.Args) == 0 || a.Setup == nil {
			t.Errorf("agent %+v is missing its name, binary, arguments or setup", a.Name)
		}
		if seen[a.Name] {
			t.Errorf("agent %s is listed twice", a.Name)
		}
		seen[a.Name] = true
	}
	for _, n := range []string{"opencode", "gemini-cli", "grok-build"} {
		if !seen[n] {
			t.Errorf("agent %s is not listed", n)
		}
	}
}

func TestDataDirsKeepsEveryFolderUnderHome(t *testing.T) {
	t.Parallel()
	home := filepath.Join("some", "home")
	d := DataDirs(home)
	for _, k := range []string{"XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		if !strings.HasPrefix(d[k], home+string(filepath.Separator)) {
			t.Errorf("%s = %q is not under %q", k, d[k], home)
		}
	}
	if len(d) != 4 {
		t.Errorf("DataDirs has %d entries, want 4", len(d))
	}
}

func openCodeConfig(t *testing.T, env map[string]string) map[string]any {
	t.Helper()
	var cfg map[string]any
	if err := json.Unmarshal([]byte(env["OPENCODE_CONFIG_CONTENT"]), &cfg); err != nil {
		t.Fatalf("OPENCODE_CONFIG_CONTENT %q: %v", env["OPENCODE_CONFIG_CONTENT"], err)
	}
	return cfg
}

func TestOpenCodeSetupAsksBeforeEveryCommandEditAndFetch(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	env, err := OpenCode.Setup(home, filepath.Join(home, "keys"), false, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range DataDirs(home) {
		if env[k] != v {
			t.Errorf("%s = %q, want %q", k, env[k], v)
		}
	}
	cfg := openCodeConfig(t, env)
	perm, _ := cfg["permission"].(map[string]any)
	for _, k := range []string{"bash", "edit", "webfetch"} {
		if perm[k] != "ask" {
			t.Errorf("permission.%s = %v, want ask", k, perm[k])
		}
	}
	if cfg["share"] != "disabled" || cfg["autoupdate"] != false {
		t.Errorf("share and autoupdate must be off: %v", cfg)
	}
	if _, has := cfg["provider"]; has {
		t.Errorf("a provider is configured without a key: %v", cfg["provider"])
	}
	if _, has := cfg["tools"]; has {
		t.Errorf("tools are switched off for a run that has them: %v", cfg["tools"])
	}
	if _, err := os.Stat(filepath.Join(home, "keys")); !os.IsNotExist(err) {
		t.Errorf("a key folder was made without a key: %v", err)
	}
}

func TestOpenCodeSetupWithoutToolsDeniesAndSwitchesThemOff(t *testing.T) {
	t.Parallel()
	env, err := OpenCode.Setup("", t.TempDir(), true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, has := env["XDG_DATA_HOME"]; has {
		t.Error("data folders are set without a home")
	}
	cfg := openCodeConfig(t, env)
	perm, _ := cfg["permission"].(map[string]any)
	tools, _ := cfg["tools"].(map[string]any)
	for _, k := range []string{"bash", "edit", "webfetch"} {
		if perm[k] != "deny" {
			t.Errorf("permission.%s = %v, want deny", k, perm[k])
		}
	}
	for _, k := range []string{"bash", "edit", "write", "patch", "webfetch"} {
		if tools[k] != false {
			t.Errorf("tools.%s = %v, want false", k, tools[k])
		}
	}
}

func TestOpenCodeSetupPutsKeysInFilesNotInTheEnvironment(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	keyDir := filepath.Join(home, "keys")
	keys := map[string]string{"openai": "sk-openai-secret", "anthropic": "sk-ant-secret"}
	env, err := OpenCode.Setup(home, keyDir, false, keys)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range env {
		for _, secret := range keys {
			if strings.Contains(v, secret) {
				t.Errorf("%s holds a key in the clear", k)
			}
		}
	}
	providers, _ := openCodeConfig(t, env)["provider"].(map[string]any)
	for p, secret := range keys {
		f := filepath.Join(keyDir, p)
		b, err := os.ReadFile(f)
		if err != nil || string(b) != secret {
			t.Errorf("key file of %s = %q, %v", p, b, err)
		}
		if runtime.GOOS != "windows" {
			if st, err := os.Stat(f); err != nil || st.Mode().Perm() != 0o600 {
				t.Errorf("key file of %s is readable by others: %v %v", p, st.Mode(), err)
			}
		}
		opts, _ := providers[p].(map[string]any)["options"].(map[string]any)
		if opts["apiKey"] != "{file:"+f+"}" {
			t.Errorf("provider %s apiKey = %v, want a reference to %s", p, opts["apiKey"], f)
		}
	}
}

func TestOpenCodeSetupFailsWhenTheKeyFolderCannotBeMade(t *testing.T) {
	t.Parallel()
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenCode.Setup("", filepath.Join(blocker, "keys"), false, map[string]string{"openai": "k"}); err == nil {
		t.Fatal("Setup wrote keys under a file")
	}
}

func geminiSettings(t *testing.T, home string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, ".gemini", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatalf("settings.json: %v", err)
	}
	return cfg
}

func excluded(cfg map[string]any) map[string]bool {
	out := map[string]bool{}
	tools, _ := cfg["tools"].(map[string]any)
	list, _ := tools["exclude"].([]any)
	for _, v := range list {
		if s, ok := v.(string); ok {
			out[s] = true
		}
	}
	return out
}

func TestGeminiSetupWritesSettingsUnderTheRunsHome(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	env, err := Gemini.Setup(home, "", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if env["GEMINI_CLI_HOME"] != home {
		t.Errorf("GEMINI_CLI_HOME = %q, want %q", env["GEMINI_CLI_HOME"], home)
	}
	if _, has := env["GEMINI_API_KEY"]; has {
		t.Error("a key is set without one given")
	}
	cfg := geminiSettings(t, home)
	ex := excluded(cfg)
	if !ex["save_memory"] || len(ex) != 1 {
		t.Errorf("excluded tools = %v, want save_memory only", ex)
	}
	if _, has := cfg["security"]; has {
		t.Errorf("a sign-in type is forced without a key: %v", cfg["security"])
	}
	if cfg["privacy"].(map[string]any)["usageStatisticsEnabled"] != false || cfg["telemetry"].(map[string]any)["enabled"] != false {
		t.Errorf("usage statistics and telemetry must be off: %v", cfg)
	}
	if cfg["general"].(map[string]any)["enableAutoUpdate"] != false {
		t.Errorf("updates must be off: %v", cfg["general"])
	}
}

func TestGeminiSetupWithoutToolsExcludesItsOwnTools(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	if _, err := Gemini.Setup(home, "", true, nil); err != nil {
		t.Fatal(err)
	}
	ex := excluded(geminiSettings(t, home))
	for _, tool := range []string{"save_memory", "run_shell_command", "write_file", "replace", "web_fetch", "read_file", "grep_search"} {
		if !ex[tool] {
			t.Errorf("%s is not excluded", tool)
		}
	}
}

func TestGeminiSetupWithAKeySetsItForTheAgentAndPicksKeySignIn(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	keys := map[string]string{"google": "g-secret"}
	env, err := Gemini.Setup(home, "", false, keys)
	if err != nil {
		t.Fatal(err)
	}
	if env["GEMINI_API_KEY"] != "g-secret" {
		t.Errorf("GEMINI_API_KEY = %q", env["GEMINI_API_KEY"])
	}
	auth, _ := geminiSettings(t, home)["security"].(map[string]any)["auth"].(map[string]any)
	if auth["selectedType"] != "gemini-api-key" {
		t.Errorf("selected sign-in = %v", auth["selectedType"])
	}
	b, _ := os.ReadFile(filepath.Join(home, ".gemini", "settings.json"))
	if strings.Contains(string(b), "g-secret") {
		t.Error("the key is written into settings.json")
	}
	if Gemini.Auth(keys) != "gemini-api-key" || Gemini.Auth(nil) != "" || Gemini.Auth(map[string]string{"xai": "k"}) != "" {
		t.Error("Auth must name the key sign-in only when a Google key is given")
	}
}

func TestGeminiSetupWithoutAHomeWritesNoFile(t *testing.T) {
	t.Parallel()
	env, err := Gemini.Setup("", "", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 0 {
		t.Errorf("env = %v, want none", env)
	}
}

func TestGeminiSetupFailsWhenItsHomeIsNotAFolder(t *testing.T) {
	t.Parallel()
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Gemini.Setup(blocker, "", false, nil); err == nil {
		t.Fatal("Setup wrote settings under a file")
	}
}

func TestGrokSetupSetsItsHomeAndKeyOnlyWhenGiven(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		home string
		keys map[string]string
		want map[string]string
		auth string
	}{
		{"nothing", "", nil, map[string]string{}, ""},
		{"home only", "/h", nil, map[string]string{"GROK_HOME": "/h"}, ""},
		{"key only", "", map[string]string{"xai": "x-secret"}, map[string]string{"XAI_API_KEY": "x-secret"}, "xai.api_key"},
		{"both", "/h", map[string]string{"xai": "x-secret"}, map[string]string{"GROK_HOME": "/h", "XAI_API_KEY": "x-secret"}, "xai.api_key"},
		{"another provider's key", "", map[string]string{"google": "g"}, map[string]string{}, ""},
	}
	for _, c := range cases {
		env, err := Grok.Setup(c.home, "", true, c.keys)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if len(env) != len(c.want) {
			t.Errorf("%s: env = %v, want %v", c.name, env, c.want)
		}
		for k, v := range c.want {
			if env[k] != v {
				t.Errorf("%s: %s = %q, want %q", c.name, k, env[k], v)
			}
		}
		if got := Grok.Auth(c.keys); got != c.auth {
			t.Errorf("%s: Auth = %q, want %q", c.name, got, c.auth)
		}
	}
}

func TestOpenCodeHasNoSignInMethodOfItsOwn(t *testing.T) {
	t.Parallel()
	if OpenCode.Auth != nil {
		t.Error("OpenCode reads its key from the config; it must not authenticate over ACP")
	}
}
