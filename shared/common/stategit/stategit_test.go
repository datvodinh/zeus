package stategit

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// productFile is read through a variable so a break run can point it at an edited copy.
var productFile = "../../../product.json"

func TestTheStateFolderAndBranchFollowTheProductName(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(productFile)
	if err != nil {
		t.Fatal(err)
	}
	var product struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &product); err != nil {
		t.Fatal(err)
	}
	if product.Name == "" {
		t.Fatalf("%s has no name", productFile)
	}
	name := strings.ToLower(product.Name)
	if Folder != "."+name {
		t.Errorf("Folder = %q, want %q: run mise run rename", Folder, "."+name)
	}
	if IntegrationBranch != name+"/integration" {
		t.Errorf("IntegrationBranch = %q, want %q: run mise run rename", IntegrationBranch, name+"/integration")
	}
}
