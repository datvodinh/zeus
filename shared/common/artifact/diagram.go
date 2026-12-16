package artifact

// A diagram's limits: the core lays it out in layers on every app, so it stays small enough to read on a phone.
const (
	maxNodes = 60
	maxEdges = 120
)

// checkDiagram checks diagram.json: boxes with ids comments pin to, and arrows between them.
func checkDiagram(c *checker, m map[string]any) {
	c.object("", m, "title", "direction", "nodes", "edges")
	c.text("", m, "title", MaxTitle, false)
	c.oneOf("", m, "direction", "down", "down", "right")
	ids := map[string]bool{}
	for i, v := range c.list("", m, "nodes", 1, maxNodes, true) {
		at := item("nodes", i)
		n := c.object(at, v, "id", "label", "shape")
		if n == nil {
			continue
		}
		if id := c.id(at, n, "id", true); id != "" {
			if ids[id] {
				c.bad(join(at, "id"), "%q is already an earlier box's id", id)
			}
			ids[id] = true
		}
		c.text(at, n, "label", 80, true)
		c.oneOf(at, n, "shape", "box", "box", "round", "diamond")
	}
	for i, v := range c.list("", m, "edges", 0, maxEdges, false) {
		at := item("edges", i)
		e := c.object(at, v, "from", "to", "label")
		if e == nil {
			continue
		}
		from, to := c.text(at, e, "from", maxName, true), c.text(at, e, "to", maxName, true)
		for _, end := range []struct{ key, id string }{{"from", from}, {"to", to}} {
			if end.id != "" && !ids[end.id] {
				c.bad(join(at, end.key), "%q is not the id of a box", end.id)
			}
		}
		if from != "" && from == to {
			c.bad(at, "an arrow joins two boxes, not one to itself")
		}
		c.text(at, e, "label", 40, false)
	}
}
