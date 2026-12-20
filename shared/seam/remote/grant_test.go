package remote

import (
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
	err = s.client.LeaseSecrets(ctx, computers.NewMachine("m1", "mac", nil), store.Run{ID: "r_1"}, "", []string{"DB"}, l)
	forbidden(t, err, "only against a grant")
	if len(l.Env) != 0 || len(l.Connectors) != 0 || s.got() != "" {
		t.Fatalf("a lease with no grant got %v and reached %q", l, s.got())
	}
	_, err = s.server.Answer(From(ctx, "host1"), []byte(`{"method":"credentials.lease_secrets","args":["m1",{},["DB"],{}]}`))
	forbidden(t, err, "only against a grant")
}

func TestALeaseForAComputerThatIsOfflineIsEmpty(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	l := &pb.Lease{}
	if err := s.client.LeaseSecrets(ctx, computers.NewMachine("m_offline", "x", nil), store.Run{ID: "r_1"}, "", []string{"DB"}, l); err != nil {
		t.Fatalf("a lease for a computer that is offline: %v", err)
	}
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

// A connection the control side cannot read fails the lease on the project's computer too: its run does not start
// without the values, and nothing of the lease crosses.
func TestALeaseTheControlSideCannotReadFailsOnTheProjectsComputer(t *testing.T) {
	t.Parallel()
	s := newSide(t)
	s.control.leaseErr = wire.Errf("unavailable", "the connection DB could not be read from OpenBao")
	l := &pb.Lease{Env: map[string]string{}}
	err := s.client.LeaseSecrets(ctx, computers.NewMachine("m1", "mac", nil), store.Run{ID: "r_1"}, "a thread", []string{"DB"}, l)
	if we, ok := errors.AsType[*wire.Error](err); !ok || we.Code != "unavailable" || !strings.Contains(we.Message, "DB") {
		t.Fatalf("err = %v, want unavailable naming DB", err)
	}
	if len(l.Env) != 0 || len(l.Connectors) != 0 {
		t.Fatalf("lease = %v after the control side failed it", l)
	}
}
