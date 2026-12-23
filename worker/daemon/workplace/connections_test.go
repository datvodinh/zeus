package workplace

import (
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
	"example.com/app/worker/daemon/runenv"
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
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		if req.GetApprovalAsk() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
		}
		if req.GetLeaseGet() != nil {
			return nil, wire.Errf("unavailable", "the connection deploy could not be read from OpenBao (sealed)")
		}
		return nil, nil
	}}
	a := assigned("r1", "claude-code")
	a.Thread.Needs = &pb.Needs{Secrets: []string{"deploy"}}
	told := make(chan string, 1)
	newPlaces(t, b, Config{}).Open(a, Stream{}).Keep(t.Context(), make(chan struct{}), nil, func(text string) { told <- text })
	select {
	case text := <-told:
		if !strings.Contains(text, "deploy") || !strings.Contains(text, "could not be read from OpenBao") {
			t.Fatalf("the agent was told %q", text)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the agent was told nothing")
	}
}

// A lease lasts an hour, and an agent can work for days.
func TestAnAgentKeepsItsConnectionsForAsLongAsTheBrokerGivesThem(t *testing.T) {
	t.Parallel()
	var given atomic.Int64
	var refuse atomic.Bool
	b := &linktest.Broker{Answer: func(*pb.Request) (*pb.Response, error) {
		if refuse.Load() {
			return nil, wire.Errf("unavailable", "the vault is sealed")
		}
		l := &pb.Lease{Env: map[string]string{"TOKEN": "lease-" + strconv.FormatInt(given.Add(1), 10)}, ExpiresMs: time.Now().Add(400 * time.Millisecond).UnixMilli()}
		return &pb.Response{Ok: true, Result: &pb.Response_Lease{Lease: l}}, nil
	}}
	p := newPlaces(t, b, Config{}).Open(assigned("r1", "claude-code"), Stream{})
	if err := p.Lease(t.Context()); err != nil {
		t.Fatal(err)
	}
	d, over, kept := opened(t, p), make(chan struct{}), make(chan struct{})
	go func() { p.Keep(t.Context(), over, d.Let, nil); close(kept) }()
	eventually := func(what string, is func(token string) bool) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			file, err := runenv.ReadFile(d.File())
			if err == nil && is(file["TOKEN"]) {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("%s: the file has %v (%v)", what, file, err)
			}
		}
	}
	eventually("after the first lease", func(token string) bool {
		n, _ := strconv.Atoi(strings.TrimPrefix(token, "lease-"))
		return n > 3
	})
	refuse.Store(true)
	eventually("without the broker's word", func(token string) bool { return token == "" })
	refuse.Store(false)
	eventually("with the broker's word again", func(token string) bool { return token != "" })
	close(over)
	<-kept
}
