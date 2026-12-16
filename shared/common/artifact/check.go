package artifact

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// maxProblems is how many problems one refusal names, so an agent fixes them in one go.
const maxProblems = 8

// checker walks one entry file and keeps what is wrong with it, each problem with the path of the field.
type checker struct {
	file     string
	problems []string
}

func (c *checker) bad(at, format string, args ...any) {
	if len(c.problems) < maxProblems {
		c.problems = append(c.problems, strings.TrimPrefix(at+": ", ": ")+fmt.Sprintf(format, args...))
	}
}

func (c *checker) err() error {
	if len(c.problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s: %s", c.file, strings.Join(c.problems, "; "))
}

func join(at, key string) string {
	if at == "" {
		return key
	}
	return at + "." + key
}

func item(at string, i int) string { return fmt.Sprintf("%s[%d]", at, i) }

// decode reads a JSON entry with its numbers kept exact; only one value, an object.
func decode(file string, b []byte) (map[string]any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, fmt.Errorf("%s is not JSON: %w", file, err)
	}
	if d.More() {
		return nil, fmt.Errorf("%s holds more than one JSON value", file)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New(file + " is a JSON object, {...}")
	}
	return m, nil
}

// object is v as an object whose fields are all named in allowed; a field it does not name is a problem, so
// nothing an agent writes is dropped unseen.
func (c *checker) object(at string, v any, allowed ...string) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		c.bad(at, "is an object, {...}")
		return nil
	}
	var unknown []string
	for k := range m {
		if !slices.Contains(allowed, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		c.bad(at, "%s is not a field here (the fields are %s)", strings.Join(quoteAll(unknown), ", "), strings.Join(allowed, ", "))
	}
	return m
}

func quoteAll(s []string) []string {
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = fmt.Sprintf("%q", x)
	}
	return out
}

// text is a one-line string field of at most max characters; "" when it is missing.
func (c *checker) text(at string, m map[string]any, key string, max int, required bool) string {
	v, ok := m[key]
	if !ok || v == nil {
		if required {
			c.bad(join(at, key), "is missing")
		}
		return ""
	}
	return c.line(join(at, key), v, max)
}

func (c *checker) line(at string, v any, max int) string {
	s, ok := v.(string)
	if !ok {
		c.bad(at, "is text, in quotes")
		return ""
	}
	if utf8.RuneCountInString(s) > max {
		c.bad(at, "is at most %d characters (it has %d)", max, utf8.RuneCountInString(s))
	}
	if strings.ContainsAny(s, "\n\r") {
		c.bad(at, "is one line")
	}
	return s
}

// list is an array field of min to max items; nil when it is missing.
func (c *checker) list(at string, m map[string]any, key string, lo, hi int, required bool) []any {
	v, ok := m[key]
	if !ok || v == nil {
		if required {
			c.bad(join(at, key), "is missing")
		}
		return nil
	}
	a, ok := v.([]any)
	if !ok {
		c.bad(join(at, key), "is a list, [...]")
		return nil
	}
	if len(a) < lo || len(a) > hi {
		c.bad(join(at, key), "has %d to %d items (it has %d)", lo, hi, len(a))
	}
	return a
}

// number is v as a number; ok is false (and a problem kept) when it is not one.
func (c *checker) number(at string, v any) (float64, bool) {
	n, isNum := v.(json.Number)
	if !isNum {
		c.bad(at, "is a number")
		return 0, false
	}
	f, err := n.Float64()
	if err != nil {
		c.bad(at, "is a number a computer can hold")
		return 0, false
	}
	return f, true
}

// oneOf is a string field that is one of the choices, or def when it is missing.
func (c *checker) oneOf(at string, m map[string]any, key, def string, choices ...string) string {
	if v, ok := m[key]; !ok || v == nil {
		return def
	}
	s := c.text(at, m, key, 40, false)
	if !slices.Contains(choices, s) {
		c.bad(join(at, key), "is one of %s, not %q", strings.Join(choices, ", "), s)
	}
	return s
}

// id is a field that names a part of the artifact that comments pin to: letters, digits, dashes and underscores.
func (c *checker) id(at string, m map[string]any, key string, required bool) string {
	s := c.text(at, m, key, maxName, required)
	if s != "" && !ValidID(s) {
		c.bad(join(at, key), "%q is letters, digits, - and _ only", s)
	}
	return s
}

// ValidID says whether s can name a slide, a box or an item: 1 to 48 letters, digits, dashes and underscores.
func ValidID(s string) bool {
	if s == "" || len(s) > maxName {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func (c *checker) flag(at string, m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, isBool := v.(bool)
	if !isBool {
		c.bad(join(at, key), "is true or false")
	}
	return b
}

// whole is an integer field from lo to hi; def when it is missing.
func (c *checker) whole(at string, m map[string]any, key string, lo, hi, def int) int {
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	f, isNum := c.number(join(at, key), v)
	if !isNum {
		return def
	}
	if f != float64(int(f)) || int(f) < lo || int(f) > hi {
		c.bad(join(at, key), "is a whole number from %d to %d", lo, hi)
		return def
	}
	return int(f)
}
