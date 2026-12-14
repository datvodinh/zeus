package runner

import (
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// No stand-ins (D20): the brief names each connection's hosts, and says nothing of one with none.
func TestConnectionBriefNamesEachConnectionsHosts(t *testing.T) {
	t.Parallel()
	brief := connectionBrief(&pb.Lease{Connectors: []*pb.LeasedConnector{
		{Name: "stripe", Hosts: []string{"api.stripe.com"}},
		{Name: "supabase", Hosts: []string{"*.supabase.co", "api.supabase.com"}},
		{Name: "bare"},
	}})
	for _, want := range []string{"- stripe: api.stripe.com", "- supabase: *.supabase.co, api.supabase.com", "without asking"} {
		if !strings.Contains(brief, want) {
			t.Errorf("brief %q lacks %q", brief, want)
		}
	}
	if strings.Contains(brief, "bare") || strings.Contains(brief, "stand-in") {
		t.Errorf("brief = %q", brief)
	}
	if connectionBrief(nil) != "" || connectionBrief(&pb.Lease{Connectors: []*pb.LeasedConnector{{Name: "bare"}}}) != "" {
		t.Error("a lease with no hosts gave a brief")
	}
}
