package runenv

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/iotest"

	"pgregory.net/rapid"
)

// Bug: a value was not hidden any more once it was renewed. Property: whatever values were ever given, and however a
// command's output is cut into reads, none reaches what the model reads, and output that holds none passes unchanged.
func TestNoValueSurvivesTheStream(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		alpha := rapid.StringMatching(`[a-c\n]{4,12}`)
		var vals []string
		r := NewRedactor(nil)
		for range rapid.IntRange(1, 3).Draw(t, "leases") {
			lease := map[string]string{}
			for i, v := range rapid.SliceOfN(alpha, 1, 4).Draw(t, "values") {
				lease[string(rune('A'+i))] = v
				vals = append(vals, v)
			}
			r = r.And(lease)
		}
		var in strings.Builder
		for range rapid.IntRange(0, 12).Draw(t, "parts") {
			if rapid.Bool().Draw(t, "value") {
				in.WriteString(rapid.SampledFrom(vals).Draw(t, "v"))
			} else {
				in.WriteString(rapid.StringMatching(`[a-dx \n]{0,8}`).Draw(t, "text"))
			}
		}
		var out bytes.Buffer
		src := strings.NewReader(in.String())
		if err := r.Stream(&out, iotest.OneByteReader(src)); err != nil {
			t.Fatal(err)
		}
		for _, v := range vals {
			if strings.Contains(out.String(), v) {
				t.Fatalf("%q survives in %q", v, out.String())
			}
		}
		if !strings.Contains(out.String(), "[redacted") && out.String() != in.String() {
			t.Fatalf("output with no value changed: %q to %q", in.String(), out.String())
		}
	})
}

// Bug: a value with a quote or a line break in it was not hidden where it was written in JSON.
// Property: whatever a value is, and whichever way JSON writes it, a text with JSON in it holds none of it afterwards; the
// JSON is still one, and what is around the value stays.
func TestAValueInJSONIsHidden(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		value := rapid.StringMatching(`[a-c"\\\n\t<&/é🐈]{4,12}`).Draw(t, "value")
		way := rapid.SampledFrom([]string{"plain", "safe in a page", "in ASCII", "in ASCII with slashes"}).Draw(t, "way")
		type said struct{ Before, Value, After string }
		in := said{"before: ", " " + value + " ", "after"}
		var b strings.Builder
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(way == "safe in a page")
		if err := e.Encode(in); err != nil {
			t.Fatal(err)
		}
		r := NewRedactor(map[string]string{"KEY": value})
		text := "the command said " + b.String()
		if strings.HasPrefix(way, "in ASCII") {
			text = strings.NewReplacer("é", `\u00e9`, "🐈", `\ud83d\udc08`).Replace(text)
		}
		if way == "in ASCII with slashes" {
			text = strings.ReplaceAll(text, "/", `\/`)
		}
		var streamed strings.Builder
		if err := r.Stream(&streamed, iotest.OneByteReader(strings.NewReader(text))); err != nil {
			t.Fatal(err)
		}
		for _, got := range []string{r.String(text), streamed.String()} {
			var out said
			if err := json.Unmarshal([]byte(strings.TrimPrefix(got, "the command said ")), &out); err != nil {
				t.Fatalf("%v: %s", err, got)
			}
			if want := (said{in.Before, " [redacted KEY] ", in.After}); out != want {
				t.Fatalf("%q becomes %q", text, got)
			}
		}
	})
}
