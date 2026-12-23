package runner

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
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
}

// A lease lasts an hour, and an agent can work for days.
func TestARunKeepsItsConnectionsForAsLongAsTheBrokerGivesThem(t *testing.T) {
	t.Parallel()
	var given atomic.Int64
	var refuse atomic.Bool
	b := &broker{answer: func(*pb.Request) (*pb.Response, error) {
		if refuse.Load() {
			return nil, wire.Errf("unavailable", "the vault is sealed")
		}
		l := &pb.Lease{Env: map[string]string{"TOKEN": "lease-" + strconv.FormatInt(given.Add(1), 10)}, ExpiresMs: time.Now().Add(400 * time.Millisecond).UnixMilli()}
		return &pb.Response{Ok: true, Result: &pb.Response_Lease{Lease: l}}, nil
	}}
	r := newRun(newRunner(t, b, Config{}), assigned("r1", "claude-code"))
	_, first, err := r.lease(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.open(t.Context(), first, true); err != nil {
		t.Fatal(err)
	}
	over := make(chan struct{})
	go func() { r.renew(t.Context(), first.Until); close(over) }()
	eventually := func(what string, is func(token string) bool) {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			file, err := runenv.ReadFile(r.doors.File())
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
	r.finish(t.Context(), "finished", "")
	<-over
	if _, err := os.Stat(r.doors.File()); !os.IsNotExist(err) {
		t.Errorf("the file of a run that is over is still there: %v", err)
	}
}
