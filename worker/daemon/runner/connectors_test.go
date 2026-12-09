package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/egress"
)

func TestStandInsReplaceEveryConnectorValueTheRunSees(t *testing.T) {
	t.Parallel()
	lease := &pb.Lease{Connectors: []*pb.LeasedConnector{
		{Name: "stripe", Hosts: []string{"api.stripe.com"}, Values: map[string]string{"STRIPE_KEY": "sk_live_0123456789abcdefghij", "EMPTY": ""}},
		{Name: "model", Hosts: []string{"api.openai.com"}, Values: map[string]string{"OPENAI_API_KEY": "sk-openai-0123456789"}},
		{Name: "none", Hosts: []string{"x.example"}, Values: map[string]string{"BLANK": ""}},
	}}
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "codex"))
	env := map[string]string{"PLAIN": "kept"}
	conns := r.standIns(lease, env)
	if len(conns) != 1 || !slices.Equal(conns[0].Hosts, []string{"api.stripe.com"}) {
		t.Fatalf("connectors for the proxy = %+v: a model key and an empty connector must not be among them", conns)
	}
	stand := env["STRIPE_KEY"]
	if stand == "" || stand == "sk_live_0123456789abcdefghij" || strings.Contains(stand, "0123456789abcdefghij") {
		t.Fatalf("the run's STRIPE_KEY is %q, want a stand-in", stand)
	}
	if conns[0].Values[stand] != "sk_live_0123456789abcdefghij" || len(conns[0].Values) != 1 {
		t.Fatalf("the proxy maps %v", conns[0].Values)
	}
	if _, has := env["OPENAI_API_KEY"]; has {
		t.Error("an agent was given a model key from a connector")
	}
	if _, has := env["EMPTY"]; has || env["PLAIN"] != "kept" {
		t.Errorf("env = %v", env)
	}
	if !r.scanner().Text([]byte("x sk_live_0123456789abcdefghij y")) {
		t.Error("a file holding the connector's value would go into a checkpoint")
	}
}

func TestAScriptGetsAStandInForAModelKeyItsScheduleNamed(t *testing.T) {
	t.Parallel()
	lease := &pb.Lease{Connectors: []*pb.LeasedConnector{{Hosts: []string{"api.openai.com"}, Values: map[string]string{"OPENAI_API_KEY": "sk-openai-0123456789"}}}}
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "script"))
	env := map[string]string{}
	conns := r.standIns(lease, env)
	if len(conns) != 1 || env["OPENAI_API_KEY"] == "" || env["OPENAI_API_KEY"] == "sk-openai-0123456789" {
		t.Fatalf("conns %+v, env %v", conns, env)
	}
	if r.standIns(nil, env) != nil || r.standIns(&pb.Lease{}, env) != nil {
		t.Error("a lease with no connectors gave the proxy some")
	}
}

func TestStandInBriefNamesEachHostOnce(t *testing.T) {
	t.Parallel()
	brief := standInBrief([]egress.Connector{{Hosts: []string{"api.stripe.com", "*.github.com"}}, {Hosts: []string{"api.stripe.com", "api.linear.app"}}})
	if !strings.Contains(brief, "HTTPS to api.stripe.com, *.github.com, api.linear.app, and") {
		t.Errorf("brief = %q", brief)
	}
	if strings.Count(brief, "api.stripe.com") != 1 {
		t.Error("a host bound by two connections is named twice")
	}
}

func TestTheTrustFolderIsTheRunsOwn(t *testing.T) {
	t.Parallel()
	a := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "codex"))
	b := newRun(&Runner{runs: map[string]*run{}}, assigned("r2", "codex"))
	if a.trustDir() == b.trustDir() || filepath.Base(a.trustDir()) != "ae-r1-ca" {
		t.Errorf("trust folders %q and %q", a.trustDir(), b.trustDir())
	}
}

func TestSwapFailsOnRootsItCannotRead(t *testing.T) {
	t.Parallel()
	d := newRunner(t, &broker{}, Config{EgressRoots: filepath.Join(t.TempDir(), "missing.pem")})
	r := newRun(d, assigned("r1", "codex"))
	if err := r.swap(map[string]string{}, []egress.Connector{{Hosts: []string{"x.example"}, Values: map[string]string{"s": "v"}}}); err == nil {
		t.Fatal("swap went on with a roots file that is not there")
	}
	if r.trusted {
		t.Fatal("the run counts as trusting a CA that was never made")
	}
}
