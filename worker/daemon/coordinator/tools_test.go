package coordinator

import (
	"strings"
	"testing"
)

// Only worker threads make artifacts; the coordinator shows one a thread published under its message.
func TestTheCoordinatorShowsArtifactsButNeverMakesThem(t *testing.T) {
	t.Parallel()
	shows := false
	for _, tool := range Tools() {
		if strings.Contains(tool.Name, "artifact") {
			t.Errorf("the coordinator has %s", tool.Name)
		}
		if tool.Name == "post_message" {
			_, shows = tool.Schema["properties"].(map[string]any)["artifacts"]
		}
	}
	if !shows {
		t.Fatal("post_message cannot show an artifact a thread published")
	}
}
