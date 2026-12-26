package logins

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// computer is a connected machine's link: it answers a sign-in it is asked for with the reports it is given.
type computer struct {
	pushed  []*pb.Event
	refuses error
	answers func(*pb.SignInStart)
}

func (c *computer) Push(_ context.Context, ev *pb.Event) error {
	if c.refuses != nil {
		return c.refuses
	}
	c.pushed = append(c.pushed, ev)
	if c.answers != nil {
		c.answers(ev.GetSignInStart())
	}
	return nil
}

func (c *computer) Close(string) {}

func asked(c *computer) (*Service, *fakeHost, *computers.Machine) {
	h := newHost()
	d := computers.NewMachine("m_1", "laptop", c)
	h.online = map[string]*computers.Machine{"m_1": d}
	return New(h), h, d
}

func code(err error) string {
	if e, ok := errors.AsType[*wire.Error](err); ok {
		return e.Code
	}
	return ""
}

func TestStartIsAnsweredByWhatTheMachineSays(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		reports []*pb.LoginReport
		code    string
		says    string
	}{
		{"its code", []*pb.LoginReport{{Harness: "codex", Code: "ABCD", Url: "https://example.com"}}, "", ""},
		{"it was signed in already", []*pb.LoginReport{{Harness: "codex", Done: true, Ok: true}}, "", ""},
		{"why there is none", []*pb.LoginReport{{Harness: "codex", Done: true, Error: "no device flow"}}, "failed_precondition", "no device flow"},
		{"nothing of why", []*pb.LoginReport{{Harness: "codex", Done: true}}, "failed_precondition", "the sign-in did not start"},
		{"another agent's end before its own code", []*pb.LoginReport{{Harness: "grok-build", Done: true}, {Harness: "codex", Code: "ABCD"}}, "", ""},
	} {
		link := &computer{}
		s, h, d := asked(link)
		link.answers = func(*pb.SignInStart) {
			for _, l := range c.reports {
				if err := s.Report(t.Context(), d, l); err != nil {
					t.Error(err)
				}
			}
		}
		err := s.Start(t.Context(), "u_1", &pb.SignInStart{Machine: "m_1", Harness: "codex"})
		if code(err) != c.code || (err != nil && !strings.Contains(err.Error(), c.says)) {
			t.Errorf("%s: %v, want %q %q", c.name, err, c.code, c.says)
		}
		if len(link.pushed) != 1 || link.pushed[0].GetSignInStart().GetHarness() != "codex" {
			t.Errorf("%s: the machine was sent %v", c.name, link.pushed)
		}
		if !slices.ContainsFunc(h.calls, func(call string) bool { return strings.HasPrefix(call, "audit u_1 login.asked") }) {
			t.Errorf("%s: no audit line in %v", c.name, h.calls)
		}
		if len(s.asking) != 0 {
			t.Errorf("%s: still waiting for %v", c.name, s.asking)
		}
	}
}

func TestStartOnAMachineThatCannotBeAsked(t *testing.T) {
	t.Parallel()
	s, _, _ := asked(&computer{refuses: errors.New("closed")})
	for machine, says := range map[string]string{"m_1": "name of m_1 did not answer", "m_2": "name of m_2 is offline"} {
		err := s.Start(t.Context(), "u_1", &pb.SignInStart{Machine: machine, Harness: "codex"})
		if code(err) != "unavailable" || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v, want unavailable: %s", machine, err, says)
		}
	}
	if len(s.asking) != 0 {
		t.Errorf("still waiting for %v", s.asking)
	}
}

func TestStartIsAnsweredBeforeAnAppGivesUp(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s, _, _ := asked(&computer{})
		from := time.Now()
		if err := s.Start(t.Context(), "u_1", &pb.SignInStart{Machine: "m_1", Harness: "codex"}); err != nil {
			t.Fatal(err)
		}
		if waited := time.Since(from); waited != answerWithin || waited >= 30*time.Second {
			t.Fatalf("answered after %s", waited)
		}
	})
}
