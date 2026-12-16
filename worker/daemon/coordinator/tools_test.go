package coordinator

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestEveryToolHasAUniqueNameADescriptionAndAnObjectSchema(t *testing.T) {
	t.Parallel()
	name := regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
	seen := map[string]bool{}
	for _, tool := range Tools() {
		if !name.MatchString(tool.Name) {
			t.Errorf("%q is not a tool name a host accepts", tool.Name)
		}
		if seen[tool.Name] {
			t.Errorf("%s is listed twice", tool.Name)
		}
		seen[tool.Name] = true
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("%s has no description", tool.Name)
		}
		if tool.Schema["type"] != "object" {
			t.Errorf("%s: schema type %v", tool.Name, tool.Schema["type"])
		}
		props, ok := tool.Schema["properties"].(map[string]any)
		if !ok {
			t.Errorf("%s: no properties", tool.Name)
			continue
		}
		required, _ := tool.Schema["required"].([]string)
		for _, r := range required {
			if _, ok := props[r]; !ok {
				t.Errorf("%s requires %q, which it does not declare", tool.Name, r)
			}
		}
		for p, def := range props {
			d, ok := def.(map[string]any)
			if !ok || d["type"] == nil {
				t.Errorf("%s.%s has no type", tool.Name, p)
			}
		}
		// A host drops a server whose tool list does not encode.
		if _, err := json.Marshal(tool.Schema); err != nil {
			t.Errorf("%s: schema does not encode: %v", tool.Name, err)
		}
	}
}

func TestTheCoordinatorCanStartSteerAndCloseThreadsButNotApprove(t *testing.T) {
	t.Parallel()
	var names []string
	for _, tool := range Tools() {
		names = append(names, tool.Name)
	}
	for _, want := range []string{"start_thread", "message_thread", "resolve_thread", "post_message", "request_decision", "memory_write", "files_write", "files_review", "pull_request_files", "schedule_create"} {
		if !slices.Contains(names, want) {
			t.Errorf("the coordinator lost %s", want)
		}
	}
	for _, n := range names {
		if strings.Contains(n, "approv") || strings.Contains(n, "secret") || strings.Contains(n, "credential") {
			t.Errorf("%s: the coordinator holds no secrets and approves nothing", n)
		}
	}
}

// Only worker threads make artifacts: the coordinator shows one a thread published under its message, decides a
// thread's proposal and retracts one on the person's word, and has no tool that writes one.
func TestTheCoordinatorShowsArtifactsButNeverMakesThem(t *testing.T) {
	t.Parallel()
	shows := false
	var decides []string
	for _, tool := range Tools() {
		if strings.Contains(tool.Name, "artifact") {
			decides = append(decides, tool.Name)
		}
		if tool.Name == "post_message" {
			_, shows = tool.Schema["properties"].(map[string]any)["artifacts"]
		}
	}
	if !shows {
		t.Fatal("post_message cannot show an artifact a thread published")
	}
	if !slices.Equal(decides, []string{"artifact_review", "artifact_retract"}) {
		t.Fatalf("the coordinator's artifact tools are %v, want only artifact_review and artifact_retract", decides)
	}
}

func TestToolsThatActOnAThreadRequireIt(t *testing.T) {
	t.Parallel()
	for _, tool := range Tools() {
		props := tool.Schema["properties"].(map[string]any)
		if _, has := props["thread"]; !has || tool.Name == "list_threads" {
			continue
		}
		required, _ := tool.Schema["required"].([]string)
		if !slices.Contains(required, "thread") {
			t.Errorf("%s takes a thread but does not require it", tool.Name)
		}
	}
}

func TestToolNamesAreTheToolsUnderTheCoordinatorServer(t *testing.T) {
	t.Parallel()
	tools, names := Tools(), ToolNames()
	if len(names) != len(tools) {
		t.Fatalf("%d names for %d tools", len(names), len(tools))
	}
	for i, tool := range tools {
		if names[i] != "mcp__coordinator__"+tool.Name {
			t.Fatalf("name %d is %q, want the tool %q under the coordinator server", i, names[i], tool.Name)
		}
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

func TestNoToolSpeaksOfEnvironments(t *testing.T) {
	t.Parallel()
	for _, tool := range Tools() {
		if offersEnv(tool.Schema) {
			t.Errorf("%s offers env, but there is one environment (contract v1.56)", tool.Name)
		}
		if strings.Contains(strings.ToLower(tool.Description), "environment") {
			t.Errorf("%s speaks of an environment: %q", tool.Name, tool.Description)
		}
	}
}

func TestToolTextsDescribeWhatTheBrokerDoes(t *testing.T) {
	t.Parallel()
	desc := map[string]string{}
	for _, tool := range Tools() {
		desc[tool.Name] = tool.Description
	}
	// Memory is the project's only: there are no workspace entries to search.
	if strings.Contains(desc["memory_search"], "workspace") {
		t.Errorf("memory_search promises workspace entries: %q", desc["memory_search"])
	}
	// single-writer: .zeus/ changes only through proposals, so the coordinator never merges a pull request that carries it.
	if !strings.Contains(desc["merge_pull_request"], ".zeus/ is refused") {
		t.Errorf("merge_pull_request does not say a pull request changing .zeus/ is refused: %q", desc["merge_pull_request"])
	}
	for _, fact := range []string{"role", "online", "OS", "apps", "activity", "hardware"} {
		if !strings.Contains(desc["fleet"], fact) {
			t.Errorf("fleet does not say it returns %s: %q", fact, desc["fleet"])
		}
	}
}
