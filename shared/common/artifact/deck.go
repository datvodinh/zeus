package artifact

// A deck's limits: slides, and on one slide its points and columns.
const (
	maxSlides  = 60
	maxPoints  = 8
	minColumns = 2
	maxColumns = 4
)

var slideFields = []string{"id", "eyebrow", "title", "subtitle", "text", "points", "columns", "chart", "image"}

// checkDeck checks deck.json: slides, each with an id comments pin to and something to show.
func checkDeck(c *checker, m map[string]any, have map[string]bool) {
	c.object("", m, "slides")
	ids := map[string]bool{}
	for i, v := range c.list("", m, "slides", 1, maxSlides, true) {
		at := item("slides", i)
		s := c.object(at, v, slideFields...)
		if s == nil {
			continue
		}
		if id := c.id(at, s, "id", true); id != "" {
			if ids[id] {
				c.bad(join(at, "id"), "%q is already an earlier slide's id", id)
			}
			ids[id] = true
		}
		c.text(at, s, "eyebrow", 60, false)
		c.text(at, s, "title", MaxTitle, false)
		c.text(at, s, "subtitle", 200, false)
		c.text(at, s, "text", 600, false)
		for j, p := range c.list(at, s, "points", 1, maxPoints, false) {
			c.line(item(join(at, "points"), j), p, 200)
		}
		for j, col := range c.list(at, s, "columns", minColumns, maxColumns, false) {
			cat := item(join(at, "columns"), j)
			cm := c.object(cat, col, "title", "value", "text")
			if cm == nil {
				continue
			}
			if c.text(cat, cm, "title", 60, false)+c.text(cat, cm, "value", 24, false)+c.text(cat, cm, "text", 200, false) == "" {
				c.bad(cat, "a column shows at least one of title, value or text")
			}
		}
		if ch, ok := s["chart"]; ok {
			checkChart(c, join(at, "chart"), ch)
		}
		c.path(at, s, "image", false, have, IsPicture, "a PNG, JPEG, GIF or WebP picture")
		if !shows(s, "title", "text", "points", "columns", "chart", "image") {
			c.bad(at, "a slide shows at least one of title, text, points, columns, chart or image")
		}
	}
}

func shows(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			if v != "" {
				return true
			}
		case nil:
		default:
			return true
		}
	}
	return false
}
