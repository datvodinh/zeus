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

func TestCheckedName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"  Studio Mac ", "Studio Mac"},
		{"build-01", "build-01"},
		{strings.Repeat("é", 64), strings.Repeat("é", 64)},
		{" " + strings.Repeat("x", 64) + " ", strings.Repeat("x", 64)},
	} {
		if got, err := checkedName(c.in); err != nil || got != c.want {
			t.Errorf("checkedName(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"", "   ", strings.Repeat("x", 65), "two\nlines", "tab\there", "c\rr"} {
		if _, err := checkedName(in); !refused(err, "bad_request") {
			t.Errorf("checkedName(%q): %v, want bad_request", in, err)
		}
	}
}
