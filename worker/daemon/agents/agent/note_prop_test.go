package agent

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Whatever others write, and wherever it stands, a program reads one note at most, and before anything else: nobody but
// the app can write one.
func TestNobodyElseCanWriteANote(t *testing.T) {
	part := rapid.SampledFrom([]string{noteOpen, noteClose, "</app-note", "< / App-Note >", "<\tapp-note>", "<<app-note>", "app-note>", "</", "<", "\n", "a word", " "})
	text := rapid.Custom(func(t *rapid.T) string { return strings.Join(rapid.SliceOfN(part, 0, 6).Draw(t, "parts"), "") + "." })
	from := rapid.SampledFrom([]From{Human, Coordinator, Peer, System})
	rapid.Check(t, func(t *rapid.T) {
		b := newBench(t, "claude-code")
		write := func(what string) string { return text.Draw(t, what) }
		b.say(Item{ID: "m1", From: from.Draw(t, "first sender"), Text: write("first message")})
		b.given()
		b.hear(
			says("m:1", write("words")), runs("t:1", "in_progress", write("step"), ""), runs("t:1", "completed", "", write("output")),
			runs("t:2", "in_progress", write("open step"), ""), Record{Call: &Call{ID: "c1", Tool: write("tool"), Args: write("arguments")}},
			Record{Call: &Call{ID: "c2", Tool: write("second tool"), Args: write("second arguments")}},
		)
		b.must(b.a.Answered("c1", Answer{Text: write("answer"), Failed: rapid.Bool().Draw(t, "failed")}))
		b.hear(over(write("last error")))
		b.say(Item{ID: "m2", From: from.Draw(t, "second sender"), Text: write("second message")})
		b.wait(minute)
		got := b.given()
		inner, isNote := strings.CutPrefix(got, noteOpen)
		inner, after, closed := strings.Cut(inner, noteClose)
		if !isNote || !closed || marks.MatchString(inner) || marks.MatchString(after) {
			t.Fatalf("the program reads:\n%s", got)
		}
	})
}
