package files

import (
	"context"
	"strings"
	"testing"
)

func TestToolRefusesAnUnknownTool(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, tool := range []string{"", "files_", "files_rm", "FILES_LIST", "memory_write"} {
		out, err := s.Tool(context.Background(), "p1", tool, map[string]any{"path": "a"})
		wantCode(t, err, "not_found")
		if out != nil {
			t.Errorf("tool %q answered %v", tool, out)
		}
	}
}

func TestToolWriteRefusesWhatLooksLikeASecret(t *testing.T) {
	t.Parallel()
	s, h := bare()
	secrets := map[string]string{
		"github token": "token: ghp_" + strings.Repeat("a", 24),
		"private key":  "-----BEGIN RSA " + "PRIVATE KEY-----\nabc",
		"aws key":      "AKIA" + strings.Repeat("A", 16),
	}
	for name, body := range secrets {
		t.Run(name, func(t *testing.T) {
			_, err := s.Tool(context.Background(), "p1", "files_write", map[string]any{"path": "notes/keys.md", "text": body})
			wantCode(t, err, "bad_request")
			if !strings.Contains(err.Error(), "secret") {
				t.Errorf("the refusal does not say why: %v", err)
			}
		})
	}
	if got := h.changes(); len(got) != 0 {
		t.Errorf("a refused write told the apps: %v", got)
	}
}

func TestToolRefusesBadPathsBeforeTheStore(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	cases := []struct {
		tool string
		args map[string]any
	}{
		{"files_read", map[string]any{}},
		{"files_read", map[string]any{"path": "../x"}},
		{"files_read", map[string]any{"path": 7}},
		{"files_read", nil},
		{"files_write", map[string]any{"text": "hello"}},
		{"files_write", map[string]any{"path": "/abs", "text": "hello"}},
		{"files_write", map[string]any{"path": "README.md", "text": "hello"}},
		{"files_write", map[string]any{"path": "memory/rules.md", "text": "hello"}},
		{"files_write", map[string]any{"path": ".trash/a", "text": "hello"}},
		{"files_write", map[string]any{"path": []any{"a"}, "text": map[string]any{}}},
		{"files_write", map[string]any{"path": strings.Repeat("a", 1<<20), "text": "x"}},
		{"files_delete", map[string]any{}},
		{"files_delete", map[string]any{"path": "a/../../b"}},
		{"files_delete", map[string]any{"path": "README.md"}},
		{"files_search", map[string]any{}},
		{"files_search", map[string]any{"query": "   "}},
		{"files_search", map[string]any{"query": 12.5}},
	}
	for _, c := range cases {
		out, err := s.Tool(context.Background(), "p1", c.tool, c.args)
		if err == nil {
			t.Fatalf("%s(%v) answered %v, want a refusal", c.tool, c.args, out)
		}
		wantCode(t, err, "bad_request")
	}
}
