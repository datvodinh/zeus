package fleet

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/shared/common/wire"
)

// refused is whether err is a wire refusal with this code.
func refused(err error, code string) bool {
	var we *wire.Error
	return errors.As(err, &we) && we.Code == code
}

func TestCheckedDescription(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, in, want string
		bad            bool
	}{
		{"empty", "", "", false},
		{"trimmed", "  \t the build box\n ", "the build box", false},
		{"only spaces", " \n\t ", "", false},
		{"exactly the limit", strings.Repeat("a", maxDescription), strings.Repeat("a", maxDescription), false},
		{"the limit counts characters, not bytes", strings.Repeat("é", maxDescription), strings.Repeat("é", maxDescription), false},
		{"the limit is taken after trimming", " " + strings.Repeat("a", maxDescription) + " ", strings.Repeat("a", maxDescription), false},
		{"one over", strings.Repeat("a", maxDescription+1), "", true},
		{"far over", strings.Repeat("é", 100_000), "", true},
	}
	for _, c := range cases {
		got, err := checkedDescription(c.in)
		if c.bad {
			if !refused(err, "bad_request") || got != "" {
				t.Errorf("%s: got %q, %v; want a bad_request", c.name, got, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v", c.name, got, err)
		}
	}
}

func TestCheckedLabelsKeepsEachOnceTrimmedInOrder(t *testing.T) {
	t.Parallel()
	got, err := checkedLabels([]string{" team=infra ", "", "gpu=a100", "team=infra", "   ", "note=has = signs", "empty="})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"team=infra", "gpu=a100", "note=has = signs", "empty="}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCheckedLabelsOfNoneIsEmptyNotNil(t *testing.T) {
	t.Parallel()
	for _, in := range [][]string{nil, {}, {"", "  "}} {
		got, err := checkedLabels(in)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("checkedLabels(%q) = %#v, %v", in, got, err)
		}
	}
}

func TestCheckedLabelsRefusals(t *testing.T) {
	t.Parallel()
	many := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("k%d=v", i)
		}
		return out
	}
	bad := map[string][]string{
		"no equals sign":          {"team"},
		"no key":                  {"=infra"},
		"a blank key":             {"  =infra"},
		"a newline inside":        {"team=in\nfra"},
		"a carriage return":       {"team=in\rfra"},
		"a tab inside":            {"team=in\tfra"},
		"one character too long":  {"k=" + strings.Repeat("v", maxLabel-1)},
		"a good one before a bad": {"team=infra", "oops"},
		"one too many":            many(maxLabels + 1),
	}
	for name, in := range bad {
		got, err := checkedLabels(in)
		if !refused(err, "bad_request") || got != nil {
			t.Errorf("%s: got %q, %v; want a bad_request", name, got, err)
		}
	}
	ok := map[string][]string{
		"exactly the longest label":             {"k=" + strings.Repeat("v", maxLabel-2)},
		"the longest label counts characters":   {"k=" + strings.Repeat("é", maxLabel-2)},
		"exactly the most labels":               many(maxLabels),
		"repeats do not count toward the limit": append(many(maxLabels), many(maxLabels)...),
	}
	for name, in := range ok {
		if _, err := checkedLabels(in); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
