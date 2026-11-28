package kit

import (
	"encoding/json"
	"fmt"
	"testing"
)

func McpResults(t *testing.T, raw, tool string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, c := range Calls(raw, "mcp") {
		if c["tool"] != tool {
			continue
		}
		var v map[string]any
		_ = json.Unmarshal([]byte(fmt.Sprint(c["result"])), &v)
		if v == nil {
			v = map[string]any{}
		}
		v["is_error"] = c["is_error"]
		v["raw"] = c["result"]
		out = append(out, v)
	}
	return out
}
