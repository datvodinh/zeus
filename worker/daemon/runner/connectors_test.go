package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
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

// A connection allowed during a run whose values the broker cannot give tells the agent so, rather than leaving it
// to find its variables missing; the run goes on.
func TestAConnectionAllowedButNotLeasedTellsTheAgent(t *testing.T) {
	t.Parallel()
	b := &broker{answer: func(req *pb.Request) (*pb.Response, error) {
		if req.GetApprovalAsk() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
		}
		if req.GetLeaseGet() != nil {
			return nil, wire.Errf("unavailable", "the connection deploy could not be read from OpenBao (sealed)")
		}
		return nil, nil
	}}
	d := newRunner(t, b, Config{})
	r := newRun(d, assigned("r1", "claude-code"))
	r.envFile = filepath.Join(t.TempDir(), "av-r1.env")
	r.askConnectors(t.Context(), []string{"deploy"})
	deadline := time.Now().Add(5 * time.Second)
	for {
		r.mu.Lock()
		early := slices.Clone(r.early)
		r.mu.Unlock()
		if len(early) == 1 {
			if !strings.Contains(early[0], "deploy") || !strings.Contains(early[0], "could not be read from OpenBao") {
				t.Fatalf("the agent was told %q", early[0])
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the agent was told %q, want one update", early)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(r.envFile); !os.IsNotExist(err) {
		t.Fatalf("a file was written for a lease that failed: %v", err)
	}
}
