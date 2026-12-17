package artifact

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Kinds are the kinds the apps draw: an html page in a sandbox, every other kind natively from its entry.
var Kinds = []string{"doc", "html", "deck", "table", "chart", "diagram", "media"}

// MaxEntry is a typed kind's entry file, which every app reads whole.
const MaxEntry = 4 << 20

// KnownKind says whether the apps draw kind.
func KnownKind(kind string) bool { return slices.Contains(Kinds, kind) }

var (
	pictures = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}
	movies   = []string{".mp4"}
	sounds   = []string{".mp3", ".m4a", ".wav"}
)

// IsPicture says whether p is a picture the apps draw: PNG, JPEG, GIF or WebP.
func IsPicture(p string) bool { return slices.Contains(pictures, strings.ToLower(path.Ext(p))) }

// IsMedia says whether p is a picture, a video (MP4) or a sound (MP3, M4A, WAV).
func IsMedia(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return IsPicture(p) || slices.Contains(movies, ext) || slices.Contains(sounds, ext)
}

// Entry is the file a kind opens with: a doc's index.md or its only Markdown file, an html page's index.html, a
// typed kind's <kind>.json, a table's CSV, or a media artifact's only picture, video or sound.
func Entry(kind string, paths []string) (string, error) {
	switch kind {
	case "doc":
		if slices.Contains(paths, "index.md") {
			return "index.md", nil
		}
		md := only(paths, func(p string) bool { return strings.HasSuffix(strings.ToLower(p), ".md") })
		if len(md) == 1 {
			return md[0], nil
		}
		return "", fmt.Errorf("a doc is Markdown: index.md, or a folder with one .md file (found %d)", len(md))
	case "html":
		if slices.Contains(paths, "index.html") {
			return "index.html", nil
		}
		return "", errors.New("an html page opens at index.html, which the folder does not have")
	case "deck", "chart", "diagram":
		if slices.Contains(paths, kind+".json") {
			return kind + ".json", nil
		}
		return "", fmt.Errorf("a %s is %s.json, which the folder does not have", kind, kind)
	case "table":
		for _, p := range []string{"table.json", "table.csv"} {
			if slices.Contains(paths, p) {
				return p, nil
			}
		}
		csv := only(paths, func(p string) bool { return strings.HasSuffix(strings.ToLower(p), ".csv") })
		if len(csv) == 1 {
			return csv[0], nil
		}
		return "", fmt.Errorf("a table is table.json, table.csv, or a folder with one .csv file (found %d)", len(csv))
	case "media":
		if slices.Contains(paths, "media.json") {
			return "media.json", nil
		}
		media := only(paths, IsMedia)
		if len(media) == 1 {
			return media[0], nil
		}
		return "", fmt.Errorf("media is media.json, or a folder with one picture, video or sound (found %d)", len(media))
	}
	return "", fmt.Errorf("kind is one of %s, not %q", strings.Join(Kinds, ", "), kind)
}

func only(paths []string, keep func(string) bool) []string {
	var out []string
	for _, p := range paths {
		if keep(p) {
			out = append(out, p)
		}
	}
	return out
}

// CheckKind checks a version's entry against its kind's schema, and that every file it names is in the version. A
// doc, an html page and a lone media file have no schema.
func CheckKind(kind, entry string, files []File) error {
	var body []byte
	have := map[string]bool{}
	for _, f := range files {
		have[f.Path] = true
		if f.Path == entry {
			body = f.Data
		}
	}
	if kind == "doc" || kind == "html" || (kind == "media" && entry != "media.json") {
		return nil
	}
	if len(body) > MaxEntry {
		return fmt.Errorf("%s is at most %d MB", entry, MaxEntry>>20)
	}
	c := &checker{file: entry}
	if kind == "table" && strings.HasSuffix(strings.ToLower(entry), ".csv") {
		checkCSV(c, body)
		return c.err()
	}
	m, err := decode(entry, body)
	if err != nil {
		return err
	}
	switch kind {
	case "deck":
		checkDeck(c, m, have)
	case "table":
		checkTable(c, m)
	case "chart":
		checkChart(c, "", m)
	case "diagram":
		checkDiagram(c, m)
	case "media":
		checkMedia(c, m, have)
	}
	return c.err()
}

// path is a field naming a file of the version that keep accepts.
func (c *checker) path(at string, m map[string]any, key string, required bool, have map[string]bool, keep func(string) bool, what string) string {
	p := c.text(at, m, key, maxPath, required)
	if p == "" {
		return ""
	}
	switch {
	case !have[p]:
		c.bad(join(at, key), "%q is not a file in the artifact's folder", p)
	case !keep(p):
		c.bad(join(at, key), "%q is not %s", p, what)
	}
	return p
}
