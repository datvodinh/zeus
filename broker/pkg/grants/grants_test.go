package grants

import (
	"strings"
	"sync"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// expire ends a stand-in's life without waiting for it.
func expire(b *Book, name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	h := b.held[name]
	h.until = time.Now().Add(-time.Second)
	b.held[name] = h
}

func TestStandOfAnEmptyValueHasNoStandIn(t *testing.T) {
	t.Parallel()
	b := New()
	if got := b.Stand("m_host", "m_run", ""); got != "" {
		t.Fatalf("an empty value got the stand-in %q", got)
	}
	if len(b.held) != 0 {
		t.Fatalf("an empty value is held: %v", b.held)
	}
}

func TestStandInIsMarkedRandomAndNeverTheValue(t *testing.T) {
	t.Parallel()
	b := New()
	seen := map[string]bool{}
	for range 50 {
		name := b.Stand("m_host", "m_run", "s3cret-value")
		if !strings.HasPrefix(name, mark) {
			t.Fatalf("stand-in %q does not start with %q", name, mark)
		}
		if strings.Contains(name, "s3cret-value") {
			t.Fatalf("stand-in %q carries the value", name)
		}
		if len(name) != len(mark)+48 {
			t.Fatalf("stand-in %q is not 24 random bytes in hex", name)
		}
		if seen[name] {
			t.Fatalf("stand-in %q was given twice", name)
		}
		seen[name] = true
	}
}

func TestTokenGivesTheValueOnlyToTheHostThatAsked(t *testing.T) {
	t.Parallel()
	b := New()
	granted := b.Stand("m_host", "m_run", "tok-1")
	kept := b.Stand("m_host", "", "tok-2")
	cases := []struct {
		name, host, in, want string
	}{
		{"a plain token passes as it is", "m_host", "ghp_plain", "ghp_plain"},
		{"an empty token stays empty", "m_host", "", ""},
		{"the host's own stand-in", "m_host", granted, "tok-1"},
		{"a stand-in granted to no computer still serves its host", "m_host", kept, "tok-2"},
		{"another host's stand-in", "m_other", granted, ""},
		{"the granted computer is not the host", "m_run", granted, ""},
		{"an unknown stand-in", "m_host", mark + "00", ""},
	}
	for _, c := range cases {
		if got := b.Token(c.host, c.in); got != c.want {
			t.Errorf("%s: Token(%q, %q) = %q, want %q", c.name, c.host, c.in, got, c.want)
		}
	}
}

func TestAnExpiredStandInIsWorthNothing(t *testing.T) {
	t.Parallel()
	b := New()
	name := b.Stand("m_host", "m_run", "tok")
	expire(b, name)
	if got := b.Token("m_host", name); got != "" {
		t.Fatalf("Token gave %q for an expired stand-in", got)
	}
	res := &pb.Response{Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{Username: "x", Password: name}}}
	b.Fill("m_host", "m_run", res)
	if c := res.GetGitCredential(); c.Username != "" || c.Password != "" {
		t.Fatalf("Fill passed an expired stand-in on: %v", c)
	}
}

func TestStandForgetsExpiredStandIns(t *testing.T) {
	t.Parallel()
	b := New()
	old := b.Stand("m_host", "m_run", "old")
	expire(b, old)
	fresh := b.Stand("m_host", "m_run", "new")
	if _, ok := b.held[old]; ok {
		t.Fatal("the expired stand-in is still held")
	}
	if got := b.Token("m_host", fresh); got != "new" {
		t.Fatalf("the fresh stand-in is worth %q", got)
	}
}

func TestFillPutsValuesOnlyForTheGrantedComputer(t *testing.T) {
	t.Parallel()
	b := New()
	env := b.Stand("m_host", "m_run", "env-value")
	conn := b.Stand("m_host", "m_run", "conn-value")
	notGranted := b.Stand("m_host", "", "broker-only")
	lease := func() *pb.Response {
		return &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{
			Env: map[string]string{"KEY": env, "PLAIN": "as-is", "KEPT": notGranted, "GONE": mark + "ff"},
			Connectors: []*pb.LeasedConnector{
				{Name: "api", Values: map[string]string{"TOKEN": conn, "URL": "https://api.example.com"}},
			},
		}}}
	}

	mine := lease()
	b.Fill("m_host", "m_run", mine)
	gotEnv := mine.GetLease().Env
	if gotEnv["KEY"] != "env-value" || gotEnv["PLAIN"] != "as-is" {
		t.Fatalf("the run's computer got env %v", gotEnv)
	}
	if _, ok := gotEnv["KEPT"]; ok {
		t.Fatal("a stand-in granted to no computer was passed on")
	}
	if _, ok := gotEnv["GONE"]; ok {
		t.Fatal("an unknown stand-in was passed on")
	}
	vals := mine.GetLease().Connectors[0].Values
	if vals["TOKEN"] != "conn-value" || vals["URL"] != "https://api.example.com" {
		t.Fatalf("the run's computer got connector values %v", vals)
	}

	for _, to := range [][2]string{{"m_host", "m_other"}, {"m_other", "m_run"}, {"m_host", ""}} {
		res := lease()
		b.Fill(to[0], to[1], res)
		e := res.GetLease().Env
		if len(e) != 1 || e["PLAIN"] != "as-is" {
			t.Errorf("from %q to %q the env is %v, want only the plain value", to[0], to[1], e)
		}
		v := res.GetLease().Connectors[0].Values
		if len(v) != 1 || v["URL"] != "https://api.example.com" {
			t.Errorf("from %q to %q the connector values are %v, want only the plain one", to[0], to[1], v)
		}
	}
}

func TestFillGitCredential(t *testing.T) {
	t.Parallel()
	b := New()
	name := b.Stand("m_host", "m_run", "ghs_real")
	cases := []struct {
		name, host, machine, password string
		wantUser, wantPass            string
	}{
		{"the granted computer gets the password", "m_host", "m_run", name, "x-access-token", "ghs_real"},
		{"a plain password passes", "m_host", "m_other", "plain", "x-access-token", "plain"},
		{"another computer gets no credential at all", "m_host", "m_other", name, "", ""},
		{"another host cannot spend it", "m_evil", "m_run", name, "", ""},
	}
	for _, c := range cases {
		res := &pb.Response{Result: &pb.Response_GitCredential{GitCredential: &pb.GitCredential{Username: "x-access-token", Password: c.password}}}
		b.Fill(c.host, c.machine, res)
		got := res.GetGitCredential()
		if got.Username != c.wantUser || got.Password != c.wantPass {
			t.Errorf("%s: got %q/%q, want %q/%q", c.name, got.Username, got.Password, c.wantUser, c.wantPass)
		}
	}
}

func TestFillLeavesOtherResponsesAlone(t *testing.T) {
	t.Parallel()
	b := New()
	b.Fill("m_host", "m_run", &pb.Response{})
	b.Fill("m_host", "m_run", nil)
	res := &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{}}}
	b.Fill("m_host", "m_run", res)
	if len(res.GetLease().Env) != 0 {
		t.Fatalf("an empty lease grew an env: %v", res.GetLease().Env)
	}
}

func TestBookIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()
	b := New()
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 100 {
				name := b.Stand("m_host", "m_run", "v")
				if b.Token("m_host", name) != "v" {
					t.Error("a stand-in just made is worth nothing")
				}
				res := &pb.Response{Result: &pb.Response_Lease{Lease: &pb.Lease{Env: map[string]string{"K": name}}}}
				b.Fill("m_host", "m_run", res)
				if res.GetLease().Env["K"] != "v" {
					t.Error("Fill lost a value")
				}
			}
		})
	}
	wg.Wait()
}
