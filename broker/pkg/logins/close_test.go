package logins

import (
	"testing"
	"testing/synctest"
	"time"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

const cardOf = "login:codex:m_1"

func TestAClosedCardComesBackOnlyWhenItIsAskedFor(t *testing.T) {
	t.Parallel()
	link := &computer{}
	s, h, d := asked(link)
	h.runs = map[string]store.Run{
		"m_1/r_1": {ID: "r_1", ThreadID: "t_1", CreatedAt: pgval.Tsz(time.Now().Add(-time.Hour))},
		"m_1/r_2": {ID: "r_2", ThreadID: "t_2", CreatedAt: pgval.Tsz(time.Now().Add(time.Hour))},
	}
	h.threads = map[string]store.Thread{"t_1": {ID: "t_1", State: "working"}, "t_2": {ID: "t_2", State: "working"}}
	report := func(l *pb.LoginReport) func() {
		return func() {
			l.Harness = "codex"
			if err := s.Report(t.Context(), d, l); err != nil {
				t.Fatal(err)
			}
		}
	}
	shuts := func() {
		if err := s.Close(t.Context(), "u_1", &pb.SignInClose{Machine: "m_1", Harness: "codex"}); err != nil {
			t.Fatal(err)
		}
	}
	link.answers = func(*pb.SignInStart) { report(&pb.LoginReport{Code: "C-3"})() }
	presses := func() {
		if err := s.Start(t.Context(), "u_1", &pb.SignInStart{Machine: "m_1", Harness: "codex"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		name   string
		does   func()
		code   string
		closed bool
	}{
		{"a code", report(&pb.LoginReport{Code: "C-1", ExpiresMs: 9}), "C-1", false},
		{"closed", shuts, "", true},
		{"a fresh code", report(&pb.LoginReport{Code: "C-2"}), "", true},
		{"a run that was there when you closed it", report(&pb.LoginReport{Code: "C-2", Run: "r_1"}), "", true},
		{"its end with nobody signed in", report(&pb.LoginReport{Done: true, Error: "expired"}), "", true},
		{"Sign In", presses, "C-3", false},
		{"closed again", shuts, "", true},
		{"a run that started later", report(&pb.LoginReport{Code: "C-4", Run: "r_2"}), "C-4", false},
		{"closed a third time", shuts, "", true},
		{"signed in elsewhere", report(&pb.LoginReport{Done: true, Ok: true}), "", false},
		{"closing what is over", shuts, "", false},
		{"the next code", report(&pb.LoginReport{Code: "C-5"}), "C-5", false},
	} {
		step.does()
		l := h.Card(t.Context(), cardOf).GetLoginRequired()
		if l.Code != step.code || l.Closed != step.closed || (l.ExpiresMs == over) != (step.code == "") {
			t.Fatalf("%s: the card is %v, want code %q, closed %v", step.name, l, step.code, step.closed)
		}
	}
	err := s.Close(t.Context(), "u_1", &pb.SignInClose{Machine: "m_1", Harness: "grok-build"})
	if code(err) != "not_found" {
		t.Fatalf("closing a card that never was: %v", err)
	}
}

func TestTheCoordinatorsClosedCardRestsForADay(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		h := newHost()
		s := New(h)
		shown := func() string { return h.Card(t.Context(), "login:opencode:coordinator").GetLoginRequired().GetCode() }
		s.CoordinatorReport(t.Context(), &pb.LoginReport{Harness: "opencode", Code: "C-1"})
		if err := s.Close(t.Context(), "u_1", &pb.SignInClose{Machine: "coordinator", Harness: "opencode"}); err != nil {
			t.Fatal(err)
		}
		s.CoordinatorReport(t.Context(), &pb.LoginReport{Harness: "opencode", Done: true})
		time.Sleep(restsFor - time.Second)
		s.CoordinatorReport(t.Context(), &pb.LoginReport{Harness: "opencode", Code: "C-2"})
		if got := shown(); got != "" {
			t.Fatalf("%s came back within a day", got)
		}
		time.Sleep(time.Second)
		s.CoordinatorReport(t.Context(), &pb.LoginReport{Harness: "opencode", Code: "C-3"})
		if got := shown(); got != "C-3" {
			t.Fatalf("a day later the card shows %q", got)
		}
	})
}
