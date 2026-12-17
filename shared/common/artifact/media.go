package artifact

import (
	"path"
	"strings"
)

const maxItems = 50

// checkMedia checks media.json: pictures, videos and sounds of the folder, each with an id comments pin to.
func checkMedia(c *checker, m map[string]any, have map[string]bool) {
	c.object("", m, "title", "items")
	c.text("", m, "title", MaxTitle, false)
	ids := map[string]bool{}
	for i, v := range c.list("", m, "items", 1, maxItems, true) {
		at := item("items", i)
		it := c.object(at, v, "id", "file", "caption")
		if it == nil {
			continue
		}
		file := c.path(at, it, "file", true, have, IsMedia, "a picture (PNG, JPEG, GIF, WebP), a video (MP4) or a sound (MP3, M4A, WAV)")
		id := c.id(at, it, "id", false)
		if id == "" {
			id = ItemID(file)
		}
		if id != "" {
			if ids[id] {
				c.bad(at, "%q is already an earlier item's id: give each its own id", id)
			}
			ids[id] = true
		}
		c.text(at, it, "caption", 300, false)
	}
}

// ItemID is a media item's id when it has none: its file's name without the extension, as an id.
func ItemID(file string) string {
	base := strings.TrimSuffix(path.Base(file), path.Ext(file))
	var b strings.Builder
	for _, r := range base {
		if b.Len() >= maxName {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}
