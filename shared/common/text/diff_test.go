package text

import (
	"strings"
	"testing"
)

func TestLineDiffShowsChangesWithTwoLinesAround(t *testing.T) {
	a := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	b := "1\n2\n3\nfour\n5\n6\n7\n8\n9\nten\n"
	d, ok := LineDiff(a, b)
	if !ok {
		t.Fatal("not compared")
	}
	want := " 2\n 3\n-4\n+four\n 5\n 6\n@@\n 8\n 9\n-10\n+ten\n \n"
	if d != want {
		t.Errorf("diff\n%s\nwant\n%s", d, want)
	}
	if d, _ := LineDiff("", "new\n"); d != "+new\n+\n" {
		t.Errorf("a new file: %q", d)
	}
	if d, _ := LineDiff("same\n", "same\n"); d != "" {
		t.Errorf("no change: %q", d)
	}
	big := strings.Repeat("x\n", 1100)
	if _, ok := LineDiff(big, big+"y\n"); ok {
		t.Error("compared texts past the table's size")
	}
}
