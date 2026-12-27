package common

import "testing"

func TestParseVersionTakesThreeNonNegativeNumbersAndALeadingV(t *testing.T) {
	t.Parallel()
	good := map[string][3]int{"1.2.3": {1, 2, 3}, "v1.2.3": {1, 2, 3}, "0.0.0": {0, 0, 0}, "10.20.30": {10, 20, 30}, "01.2.3": {1, 2, 3}}
	for in, want := range good {
		if got, ok := ParseVersion(in); !ok || got != want {
			t.Errorf("ParseVersion(%q) = %v, %v, want %v", in, got, ok, want)
		}
	}
	bad := []string{"", "dev", "1", "1.2", "1.2.3.4", "1.2.x", "1.2.-3", "1.2.3-rc1", "1.2.3+build", "a.b.c", "1..3", " 1.2.3", "1.2.3 ", "vv1.2.3", "1.2.99999999999999999999"}
	for _, in := range bad {
		if _, ok := ParseVersion(in); ok {
			t.Errorf("ParseVersion(%q) is accepted", in)
		}
	}
}

func TestNewerVersionComparesMajorThenMinorThenPatch(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.2.3", "1.2.3", false},
		{"1.2.4", "1.2.3", true},
		{"1.2.3", "1.2.4", false},
		{"1.3.0", "1.2.9", true},
		{"2.0.0", "1.9.9", true},
		{"1.9.9", "2.0.0", false},
		{"v1.10.0", "1.9.0", true},
		{"1.2.3", "dev", false},
		{"dev", "1.2.3", false},
		{"", "", false},
	} {
		if got := NewerVersion(c.a, c.b); got != c.want {
			t.Errorf("NewerVersion(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
