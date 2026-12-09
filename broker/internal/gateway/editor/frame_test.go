package editor

import (
	"slices"
	"testing"
)

func TestFramedByKeepsOnlyTheAppsFrameRule(t *testing.T) {
	t.Parallel()
	const app = "https://app.example"
	cases := []struct {
		name     string
		policies []string
		want     []string
	}{
		{"no policy gets the broker's", nil, []string{"frame-ancestors " + app}},
		{"an empty policy is dropped", []string{"", " ; ;"}, []string{"frame-ancestors " + app}},
		{"the server's frame rule is replaced", []string{"frame-ancestors 'self'"}, []string{"frame-ancestors " + app}},
		{
			"other directives stay in order",
			[]string{"default-src 'none'; frame-ancestors 'self'; img-src *"},
			[]string{"default-src 'none'; img-src *", "frame-ancestors " + app},
		},
		{
			"the name is matched whatever its case",
			[]string{"FRAME-ANCESTORS *;script-src 'self'"},
			[]string{"script-src 'self'", "frame-ancestors " + app},
		},
		{
			"each policy stays its own header",
			[]string{"default-src 'self'", "frame-ancestors 'none'", "img-src data:"},
			[]string{"default-src 'self'", "img-src data:", "frame-ancestors " + app},
		},
		{
			"a directive that only starts with the name is kept",
			[]string{"frame-ancestors-x 'self'; frame-src 'self'"},
			[]string{"frame-ancestors-x 'self'; frame-src 'self'", "frame-ancestors " + app},
		},
		{"a frame rule with no value is dropped", []string{"frame-ancestors"}, []string{"frame-ancestors " + app}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := framedBy(c.policies, app); !slices.Equal(got, c.want) {
				t.Fatalf("framedBy(%q) = %q, want %q", c.policies, got, c.want)
			}
		})
	}
}
