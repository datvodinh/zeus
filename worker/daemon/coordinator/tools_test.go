package coordinator

import (
	"slices"
	"strings"
	"testing"
)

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
