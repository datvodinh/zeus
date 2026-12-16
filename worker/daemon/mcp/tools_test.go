package mcp

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	m "example.com/app/shared/common/mcpstdio"
)

func names(ts []m.Tool) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.Name)
	}
	return out
}

func TestAgentToolsHaveTheComputerToolsOnlyOnAComputerThread(t *testing.T) {
	t.Parallel()
	plain, computer := names(AgentTools(false)), names(AgentTools(true))
	for _, n := range plain {
		if strings.HasPrefix(n, "computer_") {
			t.Errorf("a thread without a computer has %s", n)
		}
	}
	if !slices.Equal(computer[:len(plain)], plain) {
		t.Fatalf("a computer thread's tools do not start with every other thread's tools: %v", computer)
	}
	want := []string{"computer_screenshot", "computer_click", "computer_type", "computer_key", "computer_scroll"}
	if got := computer[len(plain):]; !slices.Equal(got, want) {
		t.Fatalf("computer tools = %v, want %v", got, want)
	}
}

func TestAgentToolsIncludeWhatTheHarnessesAndTheBrokerNameDirectly(t *testing.T) {
	t.Parallel()
	have := names(AgentTools(false))
	for _, n := range []string{
		"message_coordinator", "react", "ask_user", "post_progress", "open_pull_request", "report_output",
		"artifact_publish", "artifact_get", "artifact_list",
		"memory_search", "memory_get", "memory_propose", "file_propose", "state_get",
		"sessions_list", "sessions_describe", "sessions_history", "sessions_send", "sessions_spawn", "sessions_wait", "capability_call",
	} {
		if !slices.Contains(have, n) {
			t.Errorf("the agent tools have no %s", n)
		}
	}
}

func TestEveryAgentToolHasAUniqueNameADescriptionAndAnObjectSchema(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, tool := range AgentTools(true) {
		if tool.Name == "" || seen[tool.Name] {
			t.Errorf("tool name %q is empty or used twice", tool.Name)
		}
		seen[tool.Name] = true
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("%s has no description", tool.Name)
		}
		if tool.Schema["type"] != "object" {
			t.Errorf("%s: schema type %v, want object", tool.Name, tool.Schema["type"])
		}
		if _, err := json.Marshal(tool.Schema); err != nil {
			t.Errorf("%s: the schema is not JSON: %v", tool.Name, err)
		}
		checkSchema(t, tool.Name, tool.Schema)
	}
}

// checkSchema walks a schema: every required name is a property, every property says its type.
func checkSchema(t *testing.T, at string, s map[string]any) {
	t.Helper()
	if s["type"] == nil {
		t.Errorf("%s has no type", at)
	}
	props, _ := s["properties"].(map[string]any)
	if req, ok := s["required"].([]string); ok {
		for _, r := range req {
			if _, ok := props[r]; !ok {
				t.Errorf("%s requires %q, which is not one of its properties", at, r)
			}
		}
	}
	for name, p := range props {
		sub, ok := p.(map[string]any)
		if !ok {
			t.Errorf("%s.%s is not a schema", at, name)
			continue
		}
		checkSchema(t, at+"."+name, sub)
	}
	if items, ok := s["items"].(map[string]any); ok {
		checkSchema(t, at+"[]", items)
	} else if s["type"] == "array" {
		t.Errorf("%s is an array without items", at)
	}
}

// offersEnv says whether a schema, at any depth, has a property named env.
func offersEnv(schema any) bool {
	switch v := schema.(type) {
	case map[string]any:
		if props, ok := v["properties"].(map[string]any); ok {
			if _, ok := props["env"]; ok {
				return true
			}
		}
		for _, child := range v {
			if offersEnv(child) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, offersEnv)
	}
	return false
}

func TestNoAgentToolOffersAnEnvironment(t *testing.T) {
	t.Parallel()
	for _, computer := range []bool{false, true} {
		for _, tool := range AgentTools(computer) {
			if offersEnv(tool.Schema) {
				t.Errorf("%s offers env, but there is one environment (contract v1.56)", tool.Name)
			}
		}
	}
}

func TestOpenPullRequestNamesTheIntegrationBranchAsItsBase(t *testing.T) {
	t.Parallel()
	for _, tool := range AgentTools(false) {
		if tool.Name == "open_pull_request" && !strings.Contains(tool.Description, "integration branch") {
			t.Fatalf("open_pull_request does not say a pull request on the project's repository merges into its integration branch: %q", tool.Description)
		}
	}
}

// A click and a key press say what they do; typing, scrolling and looking commit nothing and take no intent.
func TestClickAndKeyRequireAnIntent(t *testing.T) {
	t.Parallel()
	for _, tool := range AgentTools(true) {
		if !strings.HasPrefix(tool.Name, "computer_") {
			continue
		}
		b, _ := json.Marshal(tool.Schema)
		var s struct {
			Properties map[string]struct {
				Enum []string `json:"enum"`
			} `json:"properties"`
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatal(err)
		}
		want := tool.Name == "computer_click" || tool.Name == "computer_key"
		if got := slices.Contains(s.Required, "intent"); got != want {
			t.Errorf("%s requires intent = %v, want %v", tool.Name, got, want)
		}
		if want && !slices.Equal(s.Properties["intent"].Enum, []string{"look", "navigate", "fill", "send", "buy", "delete"}) {
			t.Errorf("%s intent enum = %v", tool.Name, s.Properties["intent"].Enum)
		}
	}
}
