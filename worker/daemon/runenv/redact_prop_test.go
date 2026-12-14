package runenv

import (
	"bytes"
	"strings"
	"testing"
	"testing/iotest"

	"pgregory.net/rapid"
)

// Property: whatever the values and however a command's output is cut into reads, no value of the run's file
// reaches what the model reads, and output that holds none passes unchanged.
func TestNoValueSurvivesTheStream(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		alpha := rapid.StringMatching(`[a-c\n]{4,12}`)
		vals := map[string]string{}
		for i, v := range rapid.SliceOfN(alpha, 1, 4).Draw(t, "values") {
			vals[string(rune('A'+i))] = v
		}
		var in strings.Builder
		for range rapid.IntRange(0, 12).Draw(t, "parts") {
			if rapid.Bool().Draw(t, "value") {
				in.WriteString(rapid.SampledFrom(sortedVals(vals)).Draw(t, "v"))
			} else {
				in.WriteString(rapid.StringMatching(`[a-dx \n]{0,8}`).Draw(t, "text"))
			}
		}
		r := NewRedactor(vals)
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

func sortedVals(m map[string]string) []string {
	var out []string
	for _, k := range []string{"A", "B", "C", "D"} {
		if v, ok := m[k]; ok {
			out = append(out, v)
		}
	}
	return out
}
