package files

import (
	"strings"
	"testing"
)

func TestLineDiffShowsChangesWithTwoLinesAround(t *testing.T) {
	a := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	b := "1\n2\n3\nfour\n5\n6\n7\n8\n9\nten\n"
	d, ok := lineDiff(a, b)
	if !ok {
		t.Fatal("not compared")
	}
	want := " 2\n 3\n-4\n+four\n 5\n 6\n@@\n 8\n 9\n-10\n+ten\n \n"
	if d != want {
		t.Errorf("diff\n%s\nwant\n%s", d, want)
	}
	if d, _ := lineDiff("", "new\n"); d != "+new\n+\n" {
		t.Errorf("a new file: %q", d)
	}
	if d, _ := lineDiff("same\n", "same\n"); d != "" {
		t.Errorf("no change: %q", d)
	}
	big := strings.Repeat("x\n", 1100)
	if _, ok := lineDiff(big, big+"y\n"); ok {
		t.Error("compared texts past the table's size")
	}
}

func TestProposalIDsReadEveryWayTheyAreGiven(t *testing.T) {
	got := proposalIDs(map[string]any{"ids": "fp_1, fp_2\nfp_3", "id": "fp_4"})
	if strings.Join(got, " ") != "fp_1 fp_2 fp_3 fp_4" {
		t.Errorf("string ids: %v", got)
	}
	got = proposalIDs(map[string]any{"ids": []any{"fp_1", "", 3, "fp_2"}})
	if strings.Join(got, " ") != "fp_1 fp_2" {
		t.Errorf("list ids: %v", got)
	}
}
