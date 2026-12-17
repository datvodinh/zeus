package files

import (
	"strings"
	"testing"
)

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
