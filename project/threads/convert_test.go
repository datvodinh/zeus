package threads

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestNeedsFromJSONReadsStoredNeeds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want *pb.Needs
	}{
		{
			"all fields", `{"kind":"computer","os":"macos","apps":["xcode"],"env":"prod","repo":"a/b","secrets":["k"],"prefer":["mini"],"runtime":"sandbox"}`,
			&pb.Needs{Kind: "computer", Os: "macos", Apps: []string{"xcode"}, Repo: "a/b", Secrets: []string{"k"}, Prefer: []string{"mini"}, Runtime: "sandbox"},
		},
		{"unknown fields are dropped", `{"kind":"code","later":true}`, &pb.Needs{Kind: "code"}},
		{"empty object", `{}`, &pb.Needs{}},
		{"no bytes", ``, &pb.Needs{}},
		{"not json", `needs`, &pb.Needs{}},
		// What a cut-off record keeps is the decoder's business; it must read as needs all the same.
		{"truncated", `{"kind":"code","env":"pr`, nil},
		{"wrong type", `{"kind":7}`, &pb.Needs{}},
		{"an array", `[1,2]`, &pb.Needs{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := NeedsFromJSON([]byte(c.in))
			if got == nil {
				t.Fatal("NeedsFromJSON returned nil")
			}
			if c.want != nil && !proto.Equal(got, c.want) {
				t.Fatalf("NeedsFromJSON(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestPauseReasonSaysWhoPausedTheThread(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name          string
		state, reason string
		want          string
	}{
		{"paused by you", "paused", PausedByYou, "user"},
		{"paused with no computer", "paused", "No computer is online", "no_computer"},
		{"paused with no reason", "paused", "", "no_computer"},
		{"working keeps no pause reason", "working", PausedByYou, ""},
		{"done", "done", "", ""},
		{"failed", "failed", "boom", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := pauseReason(store.Thread{State: c.state, Reason: c.reason}); got != c.want {
				t.Fatalf("pauseReason(%s, %q) = %q, want %q", c.state, c.reason, got, c.want)
			}
		})
	}
}

func TestChangesOfIsNilUnlessFilesChanged(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want *pb.Changes
	}{
		{"nothing stored", ``, nil},
		{"empty object", `{}`, nil},
		{"no files", `{"files":0,"additions":5}`, nil},
		{"not json", `{{`, nil},
		{"truncated", `{"files":2,"addit`, nil},
		{"wrong type", `{"files":"many"}`, nil},
		{"files changed", `{"files":2,"additions":7,"deletions":1,"asOfMs":"99"}`, &pb.Changes{Files: 2, Additions: 7, Deletions: 1, AsOfMs: 99}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := changesOf(store.Thread{Changes: []byte(c.in)})
			if (got == nil) != (c.want == nil) || (got != nil && !proto.Equal(got, c.want)) {
				t.Fatalf("changesOf(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestProviderOfMapsAHarnessToItsProvider(t *testing.T) {
	t.Parallel()
	cases := []struct{ harness, model, want string }{
		{"claude-code", "", "anthropic"},
		{"computer-use", "claude", "anthropic"},
		{"codex", "gpt", "openai"},
		{"gemini-cli", "", "google"},
		{"grok-build", "", "xai"},
		{"opencode", "moonshot/kimi", "moonshot"},
		{"opencode", "a/b/c", "a"},
		{"opencode", "kimi", "opencode"},
		{"opencode", "/kimi", "opencode"},
		{"opencode", "", "opencode"},
		{"script", "", "script"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := ProviderOf(c.harness, c.model); got != c.want {
			t.Errorf("ProviderOf(%q, %q) = %q, want %q", c.harness, c.model, got, c.want)
		}
	}
}
