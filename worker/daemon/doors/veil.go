package doors

import (
	"encoding/json"
	"strings"

	"example.com/app/worker/daemon/runenv"
)

// Veil is the arguments of a call without the values of its connections: each is a mark, which Unveil takes for the
// value again. Only a mark of this very call counts, and what looks like one already is changed.
func (d *Doors) Veil(args json.RawMessage, call string) string {
	red := d.redactor()
	if red.Empty() {
		return string(args)
	}
	red = red.In(call)
	return Texts(string(args), func(s string) string {
		return red.String(strings.ReplaceAll(s, " in "+call+"]", " in "+call+" ]"))
	})
}

// Unveil is the arguments as the program gave them, for whoever carries out the call. A value that is not given any
// more stays a mark.
func (g Given) Unveil(args, call string) json.RawMessage {
	values, _ := g.split()
	pairs := make([]string, 0, 2*len(values))
	for name, v := range values {
		for as, form := range runenv.Forms(v) {
			pairs = append(pairs, "[redacted "+name+as+" in "+call+"]", form)
		}
	}
	return json.RawMessage(Texts(args, strings.NewReplacer(pairs...).Replace))
}

// Texts replaces every text in a JSON value, the names of its fields too, by what do makes of it. Where that changes
// nothing the JSON stays as it is. What is no JSON is one text.
func Texts(raw string, do func(string) string) string {
	if !json.Valid([]byte(raw)) {
		return do(raw)
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var v any
	_ = dec.Decode(&v)
	changed := false
	v = each(v, func(s string) string {
		out := do(s)
		changed = changed || out != s
		return out
	})
	if !changed {
		return raw
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func each(v any, do func(string) string) any {
	switch v := v.(type) {
	case string:
		return do(v)
	case []any:
		for i := range v {
			v[i] = each(v[i], do)
		}
	case map[string]any:
		out := make(map[string]any, len(v))
		for name, x := range v {
			out[do(name)] = each(x, do)
		}
		return out
	}
	return v
}
