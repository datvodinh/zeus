package forge

import (
	"context"
	"reflect"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestFoundListsThePullRequestsATextNames(t *testing.T) {
	t.Parallel()
	gh := newGitHub(true)
	gh.host = "git.example.com"
	s, _ := bare(gh, fakeLeases{})
	k := func(repo string, n int) key { return key{"p1", repo, n} }
	cases := []struct {
		name, text string
		want       []key
	}{
		{"nothing", "all done, see the branch", nil},
		{"empty", "", nil},
		{"a chip", "opened [#142](pr:acme/app#142)", []key{k("acme/app", 142)}},
		{"a chip with any label", "[the fix](pr:acme/app#7) is up", []key{k("acme/app", 7)}},
		{"a chip in upper case names the same repository", "[#1](pr:Acme/App#1)", []key{k("acme/app", 1)}},
		{"an address on the code host", "see https://git.example.com/acme/app/pull/9 please", []key{k("acme/app", 9)}},
		{"an address with www", "http://www.git.example.com/acme/app/pull/9", []key{k("acme/app", 9)}},
		{"an address with a longer path", "https://git.example.com/acme/app/pull/9/files#diff", []key{k("acme/app", 9)}},
		{"an address on another host is not followed", "https://github.com/acme/app/pull/9", nil},
		{"a host that only ends the same", "https://evilgit.example.com/acme/app/pull/9", nil},
		{"both forms of one pull request count once", "[#9](pr:acme/app#9) https://git.example.com/acme/app/pull/9", []key{k("acme/app", 9)}},
		{"several, in order", "[#2](pr:acme/app#2) and [#1](pr:acme/lib#1)", []key{k("acme/app", 2), k("acme/lib", 1)}},
		{"number zero", "[#0](pr:acme/app#0)", nil},
		{"a number too long to be one", "[#1](pr:acme/app#1234567890)", nil},
		{"no repository owner", "[#1](pr:app#1)", nil},
		{"a label over two lines", "[a\nb](pr:acme/app#1)", nil},
		{"an issue address", "https://git.example.com/acme/app/issues/9", nil},
		{"pull without a number", "https://git.example.com/acme/app/pull/new", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := s.found("p1", c.text); !reflect.DeepEqual(got, c.want) {
				t.Errorf("found(%q) = %v, want %v", c.text, got, c.want)
			}
		})
	}
}

func TestFoundReadsGitHubAddressesWithoutAnApp(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(false), fakeLeases{})
	got := s.found("p1", "https://github.com/acme/app/pull/3 and https://git.example.com/acme/app/pull/4")
	if want := []key{{"p1", "acme/app", 3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("found = %v, want %v", got, want)
	}
}

func TestNamedLowersTheRepositoryAndReadsTheNumber(t *testing.T) {
	t.Parallel()
	if got := named("p1", "Acme/App", "42"); got != (key{"p1", "acme/app", 42}) {
		t.Errorf("named = %v", got)
	}
	if got := named("p1", "acme/app", "x"); got.number != 0 {
		t.Errorf("a number that is not one reads as %d", got.number)
	}
}

func TestLinksLeavesATextWithoutChipsAlone(t *testing.T) {
	t.Parallel()
	s, _ := bare(newGitHub(true), fakeLeases{})
	for _, text := range []string{"", "plain", "https://github.com/acme/app/pull/3", "[a](https://example.com)"} {
		if got := s.Links(context.Background(), "p1", text); got != text {
			t.Errorf("Links(%q) = %q", text, got)
		}
	}
}

func TestNoticeAndSeenIgnoreTextThatNamesNoPullRequest(t *testing.T) {
	t.Parallel()
	s, h := bare(newGitHub(true), fakeLeases{})
	ctx := context.Background()
	s.Notice(ctx, "p1", "chat:p1", "nothing to see")
	s.Seen(ctx, "chat:p1", &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Text: "hello"}}})
	s.Seen(ctx, "thread:t1", &pb.StreamEvent{Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "hello"}}})
	s.Seen(ctx, "thread:t1", &pb.StreamEvent{Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: &pb.Output{Kind: "file", Url: "https://github.com/acme/app/pull/3"}}}})
	s.Seen(ctx, "thread:t1", &pb.StreamEvent{Body: &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "[#1](pr:acme/app#1)"}}})
	s.Seen(ctx, "thread:t1", &pb.StreamEvent{})
	s.seen(ctx, "fleet", "[#1](pr:acme/app#1)", false)
	if len(h.events) != 0 {
		t.Errorf("emitted %v", h.events)
	}
}
