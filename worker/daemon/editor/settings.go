package editor

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

// settings are what every editor here starts with: VS Code's AI features off (the agents have their own place), no
// welcome page, and the Restricted Mode banner hidden with Restricted Mode itself kept, so a cloned repository's
// tasks do not run unasked.
var settings = map[string]any{
	"chat.disableAIFeatures":                           true,
	"github.copilot.enable":                            map[string]bool{"*": false},
	"workbench.startupEditor":                          "none",
	"workbench.welcomePage.walkthroughs.openOnInstall": false,
	"workbench.tips.enabled":                           false,
	"security.workspace.trust.enabled":                 true,
	"security.workspace.trust.banner":                  "never",
	"security.workspace.trust.startupPrompt":           "never",
	"security.workspace.trust.emptyWindow":             false,
}

// codeServer: the command is code-server, which keeps its settings and takes its flags its own way.
func codeServer(cmd []string) bool {
	return strings.TrimSuffix(filepath.Base(cmd[0]), ".exe") == "code-server"
}

// machineSettingsFile is where the server reads settings of the computer it runs on, under its data folder.
func machineSettingsFile(cmd []string, dataDir string) string {
	if codeServer(cmd) {
		return filepath.Join(dataDir, "User", "settings.json")
	}
	return filepath.Join(dataDir, "data", "Machine", "settings.json")
}

// writeMachineSettings writes the settings into the server's data folder, which is the daemon's, never the person's
// own VS Code settings. What the person set there before is kept; ours win.
func writeMachineSettings(cmd []string, dataDir string) error {
	p := machineSettingsFile(cmd, dataDir)
	cur := map[string]any{}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &cur)
	}
	maps.Copy(cur, settings)
	b, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}
