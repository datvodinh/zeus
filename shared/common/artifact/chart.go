package artifact

import "slices"

// A chart's limits: its labels (a pie's slices) and its series, each drawn in one of the app's six grays.
const (
	maxLabels    = 200
	maxPieLabels = 12
	maxSeries    = 6
)

var chartTypes = []string{"bar", "line", "area", "pie"}

// checkChart checks a chart: chart.json, or a slide's chart at at.
func checkChart(c *checker, at string, v any) {
	m := c.object(at, v, "type", "title", "caption", "labels", "series", "prefix", "suffix", "stacked")
	if m == nil {
		return
	}
	kind := c.text(at, m, "type", 10, true)
	if kind != "" && !slices.Contains(chartTypes, kind) {
		c.bad(join(at, "type"), "is one of bar, line, area, pie, not %q", kind)
	}
	c.text(at, m, "title", MaxTitle, false)
	c.text(at, m, "caption", 300, false)
	c.text(at, m, "prefix", 8, false)
	c.text(at, m, "suffix", 8, false)
	if c.flag(at, m, "stacked") && kind != "bar" && kind != "area" {
		c.bad(join(at, "stacked"), "is for a bar or an area chart")
	}
	most := maxLabels
	if kind == "pie" {
		most = maxPieLabels
	}
	labels := c.list(at, m, "labels", 1, most, true)
	for i, l := range labels {
		c.line(item(join(at, "labels"), i), l, 40)
	}
	series := c.list(at, m, "series", 1, maxSeries, true)
	if kind == "pie" && len(series) > 1 {
		c.bad(join(at, "series"), "a pie has one series")
	}
	for i, s := range series {
		sat := item(join(at, "series"), i)
		sm := c.object(sat, s, "name", "values")
		if sm == nil {
			continue
		}
		c.text(sat, sm, "name", 40, len(series) > 1)
		values := c.list(sat, sm, "values", 0, maxLabels, true)
		if values != nil && len(values) != len(labels) {
			c.bad(join(sat, "values"), "has one value a label: %d, not %d", len(labels), len(values))
		}
		some := false
		for j, x := range values {
			if x == nil {
				continue
			}
			f, ok := c.number(item(join(sat, "values"), j), x)
			if ok && kind == "pie" && f < 0 {
				c.bad(item(join(sat, "values"), j), "a pie's values are 0 or more")
			}
			some = some || (ok && f != 0)
		}
		if kind == "pie" && values != nil && !some {
			c.bad(join(sat, "values"), "a pie needs a value above 0")
		}
	}
}
