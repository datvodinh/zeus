package state

import (
	"crypto/sha1" //nolint:gosec // git names a blob by its SHA-1; this is that name, not a security check
	"encoding/hex"
	"fmt"
	"strings"
)

// BlobSHA is the name git gives a file with this body: what ListFiles answers for it.
func BlobSHA(body []byte) string {
	h := sha1.New() //nolint:gosec // see the import
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(body))
	_, _ = h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// Slug is a file name from a title: lower case words and dashes, at most 48 characters; empty when it has no letter
// or digit.
func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-")
	}
	return s
}
