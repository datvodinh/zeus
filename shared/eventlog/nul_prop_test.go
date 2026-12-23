//go:build integration

package eventlog

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: Postgres takes no NUL, so a run whose command printed one sent the same events again for ever. Property: an event
// is stored whatever characters its texts have, and only a NUL reads as another one.
func TestAnEventIsStoredWhateverItsCharactersAre(t *testing.T) {
	l := New(dbtest.Pool(t))
	rapid.Check(t, func(rt *rapid.T) {
		texts := rapid.StringOf(rapid.OneOf(rapid.SampledFrom([]rune{0, 0, 1, '\\', 'u', '0', '"', 0x7f, 0xfffd}), rapid.Rune()))
		id, title, out := texts.Draw(rt, "id"), texts.Draw(rt, "title"), texts.Draw(rt, "output")
		ev, err := l.Append(bg, "s", &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Title: title}, Output: out}}})
		if err != nil {
			rt.Fatal(err)
		}
		was, err := l.Since(bg, "s", ev.Seq-1, 1)
		if err != nil || len(was) != 1 {
			rt.Fatalf("stored %v, %v", was, err)
		}
		shown := func(s string) string { return strings.ReplaceAll(s, "\x00", "\uFFFD") }
		tc := was[0].GetToolCall()
		if id != "" && was[0].Id != shown(id) || tc.Tool.Title != shown(title) || tc.Output != shown(out) {
			rt.Fatalf("%q, %q and %q read as %q, %q and %q", id, title, out, was[0].Id, tc.Tool.Title, tc.Output)
		}
		if ev.GetToolCall().Output != tc.Output {
			rt.Fatalf("who follows live reads %q, and who reads it later %q", ev.GetToolCall().Output, tc.Output)
		}
	})
}
