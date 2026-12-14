package files

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"pgregory.net/rapid"

	"example.com/app/shared/common/secrets"
)

// Bug: agents' Markdown went to the bucket, with no history or review, though the project had a repository; fixed by
// keeping text in git. Property: bytes go to git exactly when they are UTF-8 text with no NUL, under gitMax and with
// no secret, so a document is never left in the bucket and a binary, big file or secret never reaches git.
func TestOnlyTextWithNoSecretGoesToGit(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		var b []byte
		switch rapid.SampledFrom([]string{"text", "bytes", "secret", "big"}).Draw(rt, "kind") {
		case "text":
			b = []byte(rapid.StringMatching(`[\p{L}\p{N}\p{P} \n#*_-]{0,400}`).Draw(rt, "text"))
		case "bytes":
			b = rapid.SliceOf(rapid.Byte()).Draw(rt, "bytes")
		case "secret":
			b = []byte(rapid.String().Draw(rt, "before") + " AKIAIOSFODNN7EXAMPLE " + rapid.String().Draw(rt, "after"))
		case "big":
			b = []byte(strings.Repeat("x", gitMax+rapid.IntRange(-2, 2).Draw(rt, "around")))
		}
		want := utf8.Valid(b) && !bytes.ContainsRune(b, 0) && len(b) < gitMax && !secrets.Match(b)
		if got := ForGit(b); got != want {
			rt.Fatalf("ForGit(%d bytes) = %v, want %v", len(b), got, want)
		}
	})
}
