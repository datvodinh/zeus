// Package artifact holds the rules an artifact follows wherever it is checked: on the worker that publishes it, at
// the broker and on the project's computer (docs/product/artifacts.md). Nothing one of them says is trusted by the
// next, so each runs the same checks.
package artifact

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime"
	"path"
	"strings"
)

const (
	// MaxBytes is all of one version's files.
	MaxBytes = 16 << 20
	// MaxFiles is one version's files.
	MaxFiles = 200
	// MaxBundle is a version as a tar stream: its files and each one's headers.
	MaxBundle = MaxBytes + MaxFiles*2048 + 4096
	// MaxTitle and MaxNote are in characters.
	MaxTitle = 120
	MaxNote  = 200
	maxName  = 48
	maxPath  = 256
)

// BlobName is where the project keeps a file's bytes: one sealed blob a project and content, so a file several
// versions hold is kept once and no two projects share a name.
func BlobName(project, sha string) string {
	sum := sha256.Sum256([]byte(project + ":" + sha))
	return "art-" + hex.EncodeToString(sum[:])
}

// ValidName says whether s can name an artifact: lowercase letters, digits and dashes, at most 48, starting with a
// letter or digit.
func ValidName(s string) bool {
	if s == "" || len(s) > maxName || s[0] == '-' {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}

// NameFrom is a new artifact's name: its folder's, else its title's, in lowercase words and dashes; "" when neither
// has a letter or a digit.
func NameFrom(folder, title string) string {
	if n := slug(path.Base(strings.TrimSuffix(folder, "/"))); n != "" && folder != "" && folder != "." {
		return n
	}
	return slug(title)
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > maxName {
		out = strings.Trim(out[:maxName], "-")
	}
	return out
}

// CleanPath checks a file's path in a version: relative, with forward slashes, no . or .. part and no hidden file.
func CleanPath(p string) (string, error) {
	if p == "" || len(p) > maxPath || strings.ContainsAny(p, "\x00\\:") || strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("%q is not a path inside the artifact's folder", p)
	}
	if path.Clean(p) != p {
		return "", fmt.Errorf("%q has . or .. parts", p)
	}
	for part := range strings.SplitSeq(p, "/") {
		if part == ".." || strings.HasPrefix(part, ".") {
			return "", fmt.Errorf("%q is hidden or leaves the folder", p)
		}
	}
	return p, nil
}

// Mime is the type a file is served as, from its extension; text types are UTF-8.
func Mime(p string) string {
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".md", ".markdown":
		return "text/markdown; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".csv":
		return "text/csv; charset=utf-8"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		if strings.HasPrefix(t, "text/") && !strings.Contains(t, "charset") {
			return t + "; charset=utf-8"
		}
		return t
	}
	return "application/octet-stream"
}

// Excerpt is a doc's first lines for its card: at most n bytes, cut at a line.
func Excerpt(b []byte, n int) string {
	s := strings.TrimSpace(strings.ToValidUTF8(string(b), ""))
	if len(s) <= n {
		return s
	}
	cut := strings.LastIndexByte(s[:n], '\n')
	if cut < n/2 {
		cut = n
		for cut > 0 && !utf8Start(s[cut]) {
			cut--
		}
	}
	return strings.TrimSpace(s[:cut])
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }
