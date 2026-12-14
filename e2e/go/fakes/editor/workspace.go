package main

import (
	"encoding/json"
	"html"
	"os"
	"strings"
)

// workspaceOf reads the workspace file the editor was opened on, as VS Code would: the names of its folders, and
// the folders it keeps read-only.
func workspaceOf(path string) (trees, readonly string) {
	if path == "" {
		return "", ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "unreadable: " + html.EscapeString(err.Error()), ""
	}
	var ws struct {
		Folders []struct {
			Name string `json:"name"`
		} `json:"folders"`
		Settings map[string]any `json:"settings"`
	}
	if err := json.Unmarshal(b, &ws); err != nil {
		return "invalid: " + html.EscapeString(err.Error()), ""
	}
	names := make([]string, 0, len(ws.Folders))
	for _, f := range ws.Folders {
		names = append(names, f.Name)
	}
	ro, _ := ws.Settings["files.readonlyInclude"].(map[string]any)
	locked := make([]string, 0, len(ro))
	for k, v := range ro {
		if v == true {
			locked = append(locked, k)
		}
	}
	return html.EscapeString(strings.Join(names, " | ")), html.EscapeString(strings.Join(locked, " | "))
}
