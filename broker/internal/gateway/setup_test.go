package gateway

import (
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestASetupListIsBoundedAndKeyed(t *testing.T) {
	t.Parallel()
	var many []*pb.SetupItem
	for range 20 {
		many = append(many, &pb.SetupItem{Key: "service", Title: strings.Repeat("x", 5000), Command: "run"})
	}
	got := checkedSetup(append([]*pb.SetupItem{{Title: "no key"}, nil}, many...))
	if len(got) != maxSetupItems || len(got[0].Title) != maxSetupText || got[0].Key != "service" || got[0].Command != "run" {
		t.Fatalf("%d items, first %q", len(got), got[0])
	}
	if checkedSetup(nil) != nil {
		t.Fatal("no list became one")
	}
}
