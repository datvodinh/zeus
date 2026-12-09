package chat

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestThreadLinkMatchesOnlyAWellFormedTag(t *testing.T) {
	t.Parallel()
	cases := []struct {
		text string
		want []string
	}{
		{"see [Fix login](thread:th_1a-B)", []string{"[Fix login](thread:th_1a-B)", "Fix login", "th_1a-B"}},
		{"[](thread:t1)", []string{"[](thread:t1)", "", "t1"}},
		{"[a](thread:)", nil},
		{"[a](thread:t 1)", nil},
		{"[a](thread:t/1)", nil},
		{"[a\nb](thread:t1)", nil},
		{"[a](https://example.com/thread:t1)", nil},
		{"[a] (thread:t1)", nil},
		{"[a](thread:t1", nil},
		{"[a [b](thread:t1)", []string{"[a [b](thread:t1)", "a [b", "t1"}},
	}
	for _, c := range cases {
		got := threadLink.FindStringSubmatch(c.text)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

func TestThreadTagsLeavesTextWithNoTagAlone(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{}).Messages
	for _, text := range []string{"", "plain", "[a](https://example.com)", "thread:t1", "[a](thread"} {
		out, refs := s.ThreadTags(context.Background(), "p1", text)
		if out != text || refs != nil {
			t.Errorf("%q: got %q, %v", text, out, refs)
		}
	}
}

func TestThreadTagsTurnsALinkToAnUnknownThreadIntoPlainText(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{}).Messages
	out, refs := s.ThreadTags(context.Background(), "p1", "see [Fix login](thread:t1) and [Other](thread:t2), not [bad](thread:)")
	if want := "see Fix login and Other, not [bad](thread:)"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
	if len(refs) != 0 {
		t.Errorf("refs to threads that do not exist: %v", refs)
	}
}

func TestThreadTagsSurvivesAVeryLongMessage(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{}).Messages
	text := strings.Repeat("[x](thread:t1) ", 20000)
	out, refs := s.ThreadTags(context.Background(), "p1", text)
	if want := strings.Repeat("x ", 20000); out != want || len(refs) != 0 {
		t.Fatalf("got %d bytes and %d refs, want %d bytes of plain titles", len(out), len(refs), len(want))
	}
}
