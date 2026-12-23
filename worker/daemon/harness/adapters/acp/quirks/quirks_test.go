package quirks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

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

func TestOpenCodeWaitsForOurToolsAsLongAsTheyTake(t *testing.T) {
	t.Parallel()
	env, err := OpenCode.Setup("", "", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Experimental struct {
			Timeout int64 `json:"mcp_timeout"`
		} `json:"experimental"`
	}
	if err := json.Unmarshal([]byte(env["OPENCODE_CONFIG_CONTENT"]), &cfg); err != nil || cfg.Experimental.Timeout != 36*60*1000 {
		t.Errorf("OpenCode waits %d ms for a tool (%v)", cfg.Experimental.Timeout, err)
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

func TestOpenCodeHasNoSignInMethodOfItsOwn(t *testing.T) {
	t.Parallel()
	if OpenCode.Auth != nil {
		t.Error("OpenCode reads its key from the config; it must not authenticate over ACP")
	}
}
