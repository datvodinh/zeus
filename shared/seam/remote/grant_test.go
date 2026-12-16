package remote

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func forbidden(t *testing.T, err error, want string) {
	t.Helper()
	we, ok := errors.AsType[*wire.Error](err)
	if !ok || we.Code != "forbidden" || !strings.Contains(we.Message, want) {
		t.Fatalf("err = %v, want forbidden with %q", err, want)
	}
}

func TestASecretCrossesOnlyAsAStandInForTheComputerTheGrantNames(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	v, err := s.client.Named(For(ctx, "m1"), "secret", "db")
	if err != nil {
		t.Fatal(err)
	}
	if v != "stand(host1,m1,value-of-db)" {
		t.Fatalf("Named = %q", v)
	}
	if len(s.audit) != 1 || !strings.Contains(s.audit[0], "machine:host1 secret.grant") || !strings.Contains(s.audit[0], "secret db") || !strings.Contains(s.audit[0], "m1") {
		t.Fatalf("audit = %v", s.audit)
	}
	if strings.Contains(s.audit[0], "value-of-db") {
		t.Fatal("the audit note holds the secret")
	}
	if s.got() != "named secret db" {
		t.Fatalf("the control side got %q", s.got())
	}
}

func TestASecretThatIsNotSetIsAnsweredEmptyAndNotNoted(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	v, err := s.client.Named(ctx, "secret", "unset")
	if err != nil || v != "" || len(s.audit) != 0 {
		t.Fatalf("Named = %q, %v; audit %v", v, err, s.audit)
	}
}

func TestEveryQuestionForASecretIsRefusedWithoutAGoodGrant(t *testing.T) {
	t.Parallel()
	_, otherKey, _ := ed25519.GenerateKey(nil)
	edit := func(f func(q *question)) func([]byte) []byte {
		return func(body []byte) []byte {
			var q question
			_ = json.Unmarshal(body, &q)
			f(&q)
			out, _ := json.Marshal(q)
			return out
		}
	}
	cases := []struct {
		name  string
		setup func(s *side)
		want  string
	}{
		{"the client cannot sign", func(s *side) { s.client.Sign = nil }, "only against a grant"},
		{"the broker read no certificate", func(s *side) { s.from = "" }, "only against a grant"},
		{"the control side keeps no stand-ins", func(s *side) { s.server.Stands = nil }, "only against a grant"},
		{"the control side knows no keys", func(s *side) { s.server.Key = nil }, "only against a grant"},
		{"the grant was taken off", func(s *side) { s.tamper = edit(func(q *question) { q.Grant = nil }) }, "only against a grant"},
		{"signed by another computer's key", func(s *side) {
			s.client.Sign = func(msg []byte) []byte { return ed25519.Sign(otherKey, msg) }
		}, "not signed by the computer that asks"},
		{"asked by a computer with another key", func(s *side) { s.from = "host2" }, "not signed by the computer that asks"},
		{"an empty signature", func(s *side) { s.client.Sign = func([]byte) []byte { return nil } }, "not signed"},
		{"the computer changed after signing", func(s *side) {
			s.tamper = edit(func(q *question) { q.Grant.Machine = "m2" })
		}, "not signed"},
		{"an argument changed after signing", func(s *side) {
			s.tamper = edit(func(q *question) { q.Args[1] = json.RawMessage(`"root-password"`) })
		}, "not signed"},
		{"an argument added after signing", func(s *side) {
			s.tamper = edit(func(q *question) { q.Args = append(q.Args, json.RawMessage(`"x"`)) })
		}, "not signed"},
		{"the grant used for another question", func(s *side) {
			s.tamper = edit(func(q *question) { q.Method = "github.checks_token" })
		}, "not signed"},
		{"the grant ran out", func(s *side) {
			s.tamper = edit(func(q *question) { q.Grant.ExpiresMs = time.Now().Add(-time.Second).UnixMilli() })
		}, "out of date"},
		{"the grant lasts an hour", func(s *side) {
			s.tamper = edit(func(q *question) { q.Grant.ExpiresMs = time.Now().Add(time.Hour).UnixMilli() })
		}, "out of date"},
		{"a longer life after signing", func(s *side) {
			s.tamper = edit(func(q *question) { q.Grant.ExpiresMs += 1000 })
		}, "not signed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newSide(t)
			tc.setup(s)
			v, err := s.client.Named(For(ctx, "m1"), "secret", "db")
			forbidden(t, err, tc.want)
			if v != "" || s.got() != "" || len(s.audit) != 0 {
				t.Fatalf("a refused question got %q, reached %q, audit %v", v, s.got(), s.audit)
			}
		})
	}
}

func TestTheOtherSecretQuestionsAreRefusedWithoutAGrantToo(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.client.Sign = nil
	_, _, err := s.client.AppToken(ctx, []string{"o/r"})
	forbidden(t, err, "only against a grant")
	_, err = s.client.ChecksToken(ctx, []string{"o/r"})
	forbidden(t, err, "only against a grant")
	l := &pb.Lease{}
	s.client.LeaseSecrets(ctx, computers.NewMachine("m1", "mac", nil), store.Run{ID: "r_1"}, "", []string{"DB"}, l)
	if len(l.Env) != 0 || len(l.Connectors) != 0 || s.got() != "" {
		t.Fatalf("a lease with no grant got %v and reached %q", l, s.got())
	}
	_, err = s.server.Answer(From(ctx, "host1"), []byte(`{"method":"credentials.lease_secrets","args":["m1",{},["DB"],{}]}`))
	forbidden(t, err, "only against a grant")
}

func TestAGrantsSignatureCoversWhereEachArgumentEnds(t *testing.T) {
	t.Parallel()
	a := signed("leases.named", "m1", 5, []json.RawMessage{json.RawMessage(`"ab"`), json.RawMessage(`"c"`)})
	b := signed("leases.named", "m1", 5, []json.RawMessage{json.RawMessage(`"a`), json.RawMessage(`b""c"`)})
	if bytes.Equal(a, b) {
		t.Fatal("two questions whose arguments join to the same bytes are signed the same")
	}
	if bytes.Equal(signed("m", "m1", 5, nil), signed("m", "m1", 6, nil)) || bytes.Equal(signed("m", "m1", 5, nil), signed("m", "m2", 5, nil)) {
		t.Fatal("the computer or the time is not signed")
	}
}

// A write token never leaves the broker: the computer it is for gets one that only reads, and the broker keeps the
// write one for the asking computer's own calls through it.
func TestAnAppTokenCrossesAsAStandInThatOnlyReadsWhereItGoes(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	tok, exp, err := s.client.AppToken(For(ctx, "m1"), []string{"o/a", "o/b"})
	if err != nil || tok != "stand(host1,m1,ghs_app_o/a+o/b) out(ghs_read_o/a+o/b)" || exp.UnixMilli() != 1_800_000_000_000 {
		t.Fatalf("AppToken = %q, %v, %v", tok, exp, err)
	}
	if got := s.stands.Token("host1", tok); got != "ghs_app_o/a+o/b" {
		t.Fatalf("the broker uses %q for the asking computer, want the write token", got)
	}
	if len(s.audit) != 1 || !strings.Contains(s.audit[0], "github token o/a o/b (reads)") {
		t.Fatalf("audit = %v", s.audit)
	}
	own, _, err := s.client.AppToken(ctx, []string{"o/a"})
	if err != nil || own != "stand(host1,,ghs_app_o/a)" {
		t.Fatalf("a token for no computer = %q, %v", own, err)
	}
}

// A read token goes to the computer the question is for as it is: it cannot push.
func TestAReadTokenGoesToTheComputerItIsFor(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	tok, exp, err := s.client.ReadToken(For(ctx, "m1"), []string{"o/a"})
	if err != nil || tok != "stand(host1,m1,ghs_read_o/a)" || exp.UnixMilli() != 1_800_000_000_000 {
		t.Fatalf("ReadToken = %q, %v, %v", tok, exp, err)
	}
	if len(s.audit) != 1 || !strings.Contains(s.audit[0], "github read token o/a") {
		t.Fatalf("audit = %v", s.audit)
	}
}

func TestAChecksTokenIsGivenToNoComputer(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	tok, err := s.client.ChecksToken(For(ctx, "m1"), []string{"o/r"})
	if err != nil || tok != "stand(host1,,ghs_checks_o/r)" {
		t.Fatalf("ChecksToken = %q, %v", tok, err)
	}
}

func TestALeaseCarriesStandInsForTheRunsComputerOnly(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	l := &pb.Lease{Env: map[string]string{"KEPT": "1"}, Connectors: []*pb.LeasedConnector{{Name: "before"}}}
	s.client.LeaseSecrets(ctx, computers.NewMachine("m1", "mac", nil), store.Run{ID: "r_1"}, "", []string{"DB", "API"}, l)
	if l.Env["KEPT"] != "1" || l.Env["DB"] != "stand(host1,m1,value-of-DB)" || l.Env["API"] != "stand(host1,m1,value-of-API)" || len(l.Env) != 3 {
		t.Fatalf("env = %v", l.Env)
	}
	if len(l.Connectors) != 2 || l.Connectors[1].Name != "stripe" || l.Connectors[1].Hosts[0] != "api.stripe.com" {
		t.Fatalf("connectors = %v", l.Connectors)
	}
	if s.got() != "lease m1 r_1 [DB API]" {
		t.Fatalf("the control side got %q", s.got())
	}
	if len(s.audit) != 2 {
		t.Fatalf("%d grants noted, want 2: %v", len(s.audit), s.audit)
	}
	for _, note := range s.audit {
		if strings.Contains(note, "value-of") {
			t.Fatalf("an audit note holds a secret: %s", note)
		}
	}
}

func TestALeaseForAComputerThatIsOfflineIsEmpty(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	l := &pb.Lease{}
	s.client.LeaseSecrets(ctx, computers.NewMachine("m_offline", "x", nil), store.Run{ID: "r_1"}, "", []string{"DB"}, l)
	if len(l.Env) != 0 || len(l.Connectors) != 0 || s.got() != "" || len(s.audit) != 0 {
		t.Fatalf("lease = %v, reached %q", l, s.got())
	}
}

func TestALeaseForAnotherComputerThanTheGrantNamesIsEmpty(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.server.Online.Add(computers.NewMachine("m2", "other", nil))
	// The question names m2 and the grant, signed for it, names m1.
	for method, last := range map[string]string{"credentials.lease": `"a thread"`, "credentials.lease_secrets": `{}`} {
		q := question{Method: method, Args: []json.RawMessage{json.RawMessage(`"m2"`), json.RawMessage(`{}`), json.RawMessage(`["DB"]`), json.RawMessage(last)}}
		s.client.grantFor(For(ctx, "m1"), &q)
		body, _ := json.Marshal(q)
		res, err := s.server.Answer(From(ctx, "host1"), body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(res), "value-of") || strings.Contains(string(res), "stand(") || s.got() != "" {
			t.Fatalf("%s answered %s and reached %q", method, res, s.got())
		}
	}
}

func TestTheOlderLeaseQuestionAnswersPlainValuesAsStandIns(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	q := question{Method: "credentials.lease_secrets", Args: []json.RawMessage{json.RawMessage(`"m1"`), json.RawMessage(`{"ID":"r_1"}`), json.RawMessage(`["DB"]`), json.RawMessage(`{}`)}}
	s.client.grantFor(For(ctx, "m1"), &q)
	body, _ := json.Marshal(q)
	res, err := s.server.Answer(From(ctx, "host1"), body)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(res, &got); err != nil || len(got) != 1 || got["DB"] != "stand(host1,m1,value-of-DB)" {
		t.Fatalf("answer = %s, %v", res, err)
	}
}

func TestFillHandsTheResponseToTheStandIns(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.server.Fill("host1", "m1", &pb.Response{})
	if len(s.stands.filled) != 1 || s.stands.filled[0] != "host1>m1" {
		t.Fatalf("filled = %v", s.stands.filled)
	}
}
